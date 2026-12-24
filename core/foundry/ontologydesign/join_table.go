package ontologydesign

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"dintal.io/harvest/foundry/datasupply/domain"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type datasetWriter interface {
	Save(context.Context, *domain.Dataset) error
}

type JoinTableRequest struct {
	Base     string `json:"base"`
	Revision *int   `json:"revision"`
	Source   string `json:"source"`
	Target   string `json:"target"`
}

// GenerateJoinTable creates an empty typed dataset in the local catalog. This
// explicit operation does not save, publish or mutate any ontology definition.
func (s *Service) GenerateJoinTable(ctx context.Context, tenant string, req JoinTableRequest) (*schema.RelationMappingDef, error) {
	writer, ok := s.catalog.(datasetWriter)
	if !ok {
		return nil, invalid("当前数据目录不支持生成关联表")
	}
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if req.Base != d.base || req.Revision == nil || *req.Revision != d.revision {
		return nil, ErrConflict
	}
	fields := make([]domain.DatasetField, 0, 2)
	for i, name := range []string{req.Source, req.Target} {
		e, ok := d.model.EntityTypes[name]
		if !ok || len(e.IdentityFields) != 1 {
			return nil, invalid("请选择具有单字段主键的两个对象类型")
		}
		k := e.IdentityFields[0]
		p := e.Properties[k]
		if !scalarType(p.Type) || p.Cardinality == schema.CardinalityMany {
			return nil, invalid("对象 %s 的主键类型不支持自动生成", name)
		}
		// Prefix the two roles even when both ends reference the same object.
		col := []string{"from_", "to_"}[i] + k
		if !sourceColumn.MatchString(col) {
			return nil, invalid("主键无法生成合法列名，请选择已有数据集")
		}
		fields = append(fields, domain.DatasetField{Name: col, Type: p.Type, MappedTo: name + "." + k})
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	ds, err := domain.NewDataset("join-"+rand.Text(), "ds_ontology_joins", req.Source+" ↔ "+req.Target, domain.KindTable)
	if err != nil {
		return nil, err
	}
	ds.MarkParsed(domain.Schema{Fields: fields}, 0)
	ds.CreatedAt, ds.UpdatedAt = now, now
	ds.Provenance = domain.Provenance{DataSourceID: ds.DataSourceID, Kind: ds.Kind, AcquiredAt: now}
	ds.Revision = ds.ID
	content, err := json.Marshal(ds.Schema)
	if err != nil {
		return nil, err
	}
	ds.Digest = fmt.Sprintf("sha256:%x", sha256.Sum256(content))
	if s.snap.CurrentModel() != d.published {
		return nil, ErrConflict
	}
	if err := writer.Save(ctx, ds); err != nil {
		return nil, err
	}
	return &schema.RelationMappingDef{Mode: "join_table", Dataset: ds.ID, SourceField: fields[0].Name, TargetField: fields[1].Name}, nil
}

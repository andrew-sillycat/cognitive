package sceneview

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"

	"dintal.io/ontology/schema"
)

type Field struct {
	Path     string `json:"path"`
	Label    string `json:"label"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Group    string `json:"group,omitempty"`
}

type Entity struct {
	Key    string  `json:"key"`
	Label  string  `json:"label"`
	Fields []Field `json:"fields"`
}

type Record struct {
	ID       string            `json:"id"`
	Label    string            `json:"label"`
	Values   map[string]any    `json:"values"`
	Evidence map[string]string `json:"evidence"`
}

type Projection struct {
	Records []Record `json:"records"`
	Sample  bool     `json:"sample"`
}

func initialViews() []View {
	views := []View{
		{ID: "collateral-lease", Name: "押品租赁核查", Entity: "CollateralAsset", Fields: []string{
			"asset_cert_no", "appraised_value_fen", "lien_rank", "lease_info.is_leased", "lease_info.lessee_name", "lease_info.lease_end_date", "lease_info.has_waiver_letter",
		}},
		{ID: "collateral-value", Name: "押品估值复核", Entity: "CollateralAsset", Fields: []string{
			"asset_cert_no", "book_value_fen", "appraised_value_fen", "discount_cap_bps", "prior_lien_fen",
		}},
	}
	for i := range views {
		v := &views[i]
		v.Revision, v.PublishedRevision = 1, 1
		v.PublishedName, v.PublishedFields = v.Name, v.Fields
	}
	return views
}

// The reference pack supplies field identifiers without display labels for
// these structs. Their labels are only used with that specific sample domain.
var sampleLabels = map[string]string{
	"is_leased": "是否出租", "lessee_name": "承租人", "lessee_org_id": "承租主体标识",
	"lease_start_date": "租赁起始日", "lease_end_date": "租赁到期日", "annual_rent_fen": "年租金（分）",
	"has_waiver_letter": "是否有破租承诺函", "delivered_fen": "交货金额（分）", "invoiced_fen": "开票金额（分）",
	"settled_fen": "结算金额（分）", "document_id": "文档编号", "file_hash": "文件摘要", "file_name": "文件名",
	"issue_date": "签发日期", "issuing_authority": "签发机构", "material_code": "材料编码", "page": "原件页码",
	"raw_text": "原文摘录", "readback_matched": "回读一致", "copy_version": "副本版本",
}

func entities(m *schema.OntologyModel) []Entity {
	out := []Entity{}
	for _, key := range slices.Sorted(maps.Keys(m.EntityTypes)) {
		def := m.EntityTypes[key]
		e := Entity{Key: key, Label: cmp.Or(def.Alias, key), Fields: []Field{}}
		for _, name := range slices.Sorted(maps.Keys(def.Properties)) {
			p := def.Properties[name]
			if strings.Contains(name, ".") || name == "" {
				continue
			}
			label := p.DisplayLabel
			if p.Semantic != nil {
				label = cmp.Or(p.Semantic.Alias, label)
			}
			e.expand(m, Field{Path: name, Label: cmp.Or(label, name), Type: p.Type, Required: p.Required}, p.StructRef, nil)
		}
		out = append(out, e)
	}
	return out
}

// Only scalar leaves may be projected. A path must never address a containing
// struct, an untyped object, an array or a recursively reachable field.
func (e *Entity) expand(m *schema.OntologyModel, field Field, ref string, ancestors []string) {
	if len(ancestors) > 8 || len(e.Fields) >= 4096 {
		return
	}
	switch field.Type {
	case schema.ValueTypeStruct:
		if ref == "" || slices.Contains(ancestors, ref) {
			return
		}
		st, ok := schema.ResolveStructType(m.StructTypes, ref)
		if !ok {
			return
		}
		for _, name := range slices.Sorted(maps.Keys(st.Fields)) {
			f := st.Fields[name]
			if name == "" || strings.Contains(name, ".") {
				continue
			}
			label := f.Description
			if isSampleModel(m) {
				label = cmp.Or(sampleLabels[name], label)
			}
			e.expand(m, Field{Path: field.Path + "." + name, Label: cmp.Or(label, name), Type: f.Type, Required: f.Required, Group: ref}, f.StructRef, append(ancestors, ref))
		}
	case "string", "text", "integer", "int", "int64", "long", "float", "double", "number", "decimal", "money_fen", "rate_bps", "boolean", "bool", "date", "datetime", "timestamp", "enum":
		e.Fields = append(e.Fields, field)
	}
}

func project(r Record, fields []string) Record {
	out := Record{ID: r.ID, Label: r.Label, Values: map[string]any{}, Evidence: map[string]string{}}
	for _, path := range fields {
		if val, ok := r.Values[path]; ok {
			switch val.(type) {
			case bool, string, int, int32, int64, float32, float64, nil:
				out.Values[path] = val
			}
		}
		if source, ok := r.Evidence[path]; ok {
			out.Evidence[path] = source
		}
	}
	return out
}

func (s *Service) records(ctx context.Context, scope Scope, base, id string, revision int) (View, Projection, error) {
	if base == "" || revision <= 0 || !validID.MatchString(id) {
		return View{}, Projection{}, ErrInvalid
	}
	c, err := s.Read(ctx, scope, false)
	if err != nil {
		return View{}, Projection{}, err
	}
	if c.Base != base {
		return View{}, Projection{}, ErrConflict
	}
	v, ok := c.find(id)
	if !ok {
		return View{}, Projection{}, ErrNotFound
	}
	if v.Revision != revision || c.validate(v) != nil {
		return View{}, Projection{}, ErrConflict
	}
	out := Projection{Records: []Record{}, Sample: c.sample}
	if out.Sample {
		for _, record := range sampleRecords(v.Entity) {
			out.Records = append(out.Records, project(record, v.Fields))
		}
	}
	return v, out, nil
}

// Resolve accepts only a pinned, published reference. All values and evidence
// are reconstructed on the server using the same projection as the UI.
func (s *Service) Resolve(ctx context.Context, scope Scope, base, viewID string, revision int, recordID string) (View, Record, error) {
	v, p, err := s.records(ctx, scope, base, viewID, revision)
	if err != nil {
		return View{}, Record{}, err
	}
	for _, r := range p.Records {
		if r.ID == recordID {
			return v, r, nil
		}
	}
	return View{}, Record{}, ErrNotFound
}

func (s *Service) Records(ctx context.Context, scope Scope, base, id string, revision int) (Projection, error) {
	_, p, err := s.records(ctx, scope, base, id, revision)
	return p, err
}

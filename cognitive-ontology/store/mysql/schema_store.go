package mysql

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// SchemaStore L0 定义表 CRUD
type SchemaStore struct {
	db *sql.DB
}

func NewSchemaStore(db *sql.DB) *SchemaStore {
	return &SchemaStore{db: db}
}

// === EntityTypeDef ===

type EntityTypeDefRow struct {
	Name             string
	Alias            string
	Description      string
	NLDefinition     string
	Domain           string
	IdentityFields   []string
	ConflictStrategy string
	StoragePrimary   string
	SchemaVersion    string
	EmbeddingVec     []byte
}

func (s *SchemaStore) ListEntityTypes(ctx context.Context) ([]*EntityTypeDefRow, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT name,COALESCE(alias,''),COALESCE(description,''),COALESCE(nl_definition,''),domain,identity_fields,COALESCE(conflict_strategy,''),COALESCE(storage_primary,''),schema_version,embedding_vec FROM entity_type_def")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*EntityTypeDefRow
	for rows.Next() {
		var r EntityTypeDefRow
		var idf []byte
		var embVec []byte
		rows.Scan(&r.Name, &r.Alias, &r.Description, &r.NLDefinition, &r.Domain, &idf, &r.ConflictStrategy, &r.StoragePrimary, &r.SchemaVersion, &embVec)
		json.Unmarshal(idf, &r.IdentityFields)
		r.EmbeddingVec = embVec
		result = append(result, &r)
	}
	return result, nil
}

// === PropertyDef ===

type PropertyDefRow struct {
	EntityType      string
	Name            string
	Type            string
	SemanticKind    string
	Required        bool
	Description     string
	DisplayLabel    string
	RelatesTo       string
	SourceID        string
	Pipeline        string
	Freshness       string
	Storage         string
	Validation      json.RawMessage
	ProvenanceLevel string
	EmbeddingVec    []byte
}

func (s *SchemaStore) ListProperties(ctx context.Context, entityType string) ([]*PropertyDefRow, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT entity_type,name,type,COALESCE(semantic_kind,''),required,COALESCE(description,''),COALESCE(display_label,''),COALESCE(relates_to,''),COALESCE(source_id,''),COALESCE(pipeline,''),COALESCE(freshness,''),COALESCE(storage,''),validation,COALESCE(provenance_level,''),embedding_vec FROM property_def WHERE entity_type=?", entityType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*PropertyDefRow
	for rows.Next() {
		var r PropertyDefRow
		var embVec []byte
		rows.Scan(&r.EntityType, &r.Name, &r.Type, &r.SemanticKind, &r.Required, &r.Description, &r.DisplayLabel, &r.RelatesTo, &r.SourceID, &r.Pipeline, &r.Freshness, &r.Storage, &r.Validation, &r.ProvenanceLevel, &embVec)
		r.EmbeddingVec = embVec
		result = append(result, &r)
	}
	return result, nil
}

// === RelationTypeDef ===

type RelationTypeDefRow struct {
	Type          string
	Alias         string
	Description   string
	SourceEntity  string
	TargetEntity  string
	Cardinality   string
	DiscoveryMode string
	DiscoveryRule string
	EmbeddingVec  []byte
}

func (s *SchemaStore) ListRelationTypes(ctx context.Context) ([]*RelationTypeDefRow, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT type,COALESCE(alias,''),COALESCE(description,''),source_entity,target_entity,cardinality,discovery_mode,COALESCE(discovery_rule,''),embedding_vec FROM relation_type_def")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*RelationTypeDefRow
	for rows.Next() {
		var r RelationTypeDefRow
		var embVec []byte
		rows.Scan(&r.Type, &r.Alias, &r.Description, &r.SourceEntity, &r.TargetEntity, &r.Cardinality, &r.DiscoveryMode, &r.DiscoveryRule, &embVec)
		r.EmbeddingVec = embVec
		result = append(result, &r)
	}
	return result, nil
}

// === RuleDef ===

type RuleDefRow struct {
	ID            string
	Name          string
	RuleType      string
	ExecutionMode string
	AppliesTo     string
	ConditionExpr string
}

func (s *SchemaStore) ListRules(ctx context.Context) ([]*RuleDefRow, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,name,rule_type,execution_mode,applies_to,COALESCE(condition_expression,'') FROM rule_def")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*RuleDefRow
	for rows.Next() {
		var r RuleDefRow
		rows.Scan(&r.ID, &r.Name, &r.RuleType, &r.ExecutionMode, &r.AppliesTo, &r.ConditionExpr)
		result = append(result, &r)
	}
	return result, nil
}

// === ActionDef ===

type ActionDefRow struct {
	ID           string
	Name         string
	Alias        string
	SkillRef     json.RawMessage
	TargetEntity string
}

func (s *SchemaStore) ListActions(ctx context.Context) ([]*ActionDefRow, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,name,COALESCE(alias,''),skill_ref,target_entity FROM action_def")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*ActionDefRow
	for rows.Next() {
		var r ActionDefRow
		rows.Scan(&r.ID, &r.Name, &r.Alias, &r.SkillRef, &r.TargetEntity)
		result = append(result, &r)
	}
	return result, nil
}

// === EventTypeDef ===

type EventTypeDefRow struct {
	Name     string
	Alias    string
	Category string
}

func (s *SchemaStore) ListEventTypes(ctx context.Context) ([]*EventTypeDefRow, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT name,COALESCE(alias,''),category FROM event_type_def")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*EventTypeDefRow
	for rows.Next() {
		var r EventTypeDefRow
		rows.Scan(&r.Name, &r.Alias, &r.Category)
		result = append(result, &r)
	}
	return result, nil
}

// === InterfaceDef ===

type InterfaceDefRow struct {
	Name        string
	Alias       string
	Description string
	Properties  []InterfacePropRow
	Impls       []InterfaceImplRow
}
type InterfacePropRow struct {
	Name         string
	Type         string
	SemanticRole string
	Required     bool
}
type InterfaceImplRow struct {
	EntityType       string
	PropertyBindings map[string]string
}

func (s *SchemaStore) ListInterfaces(ctx context.Context) ([]*InterfaceDefRow, error) {
	iRows, err := s.db.QueryContext(ctx, "SELECT name,COALESCE(alias,''),COALESCE(description,'') FROM interface_def")
	if err != nil {
		return nil, err
	}
	defer iRows.Close()
	ifaceMap := map[string]*InterfaceDefRow{}
	var result []*InterfaceDefRow
	for iRows.Next() {
		var r InterfaceDefRow
		iRows.Scan(&r.Name, &r.Alias, &r.Description)
		ifaceMap[r.Name] = &r
		result = append(result, &r)
	}

	pRows, _ := s.db.QueryContext(ctx, "SELECT interface_name,name,type,COALESCE(semantic_role,''),required FROM interface_property")
	if pRows != nil {
		defer pRows.Close()
		for pRows.Next() {
			var iname string
			var p InterfacePropRow
			pRows.Scan(&iname, &p.Name, &p.Type, &p.SemanticRole, &p.Required)
			if iface, ok := ifaceMap[iname]; ok {
				iface.Properties = append(iface.Properties, p)
			}
		}
	}

	imRows, _ := s.db.QueryContext(ctx, "SELECT interface_name,entity_type,property_bindings FROM interface_implementation")
	if imRows != nil {
		defer imRows.Close()
		for imRows.Next() {
			var iname, et string
			var bindJSON []byte
			imRows.Scan(&iname, &et, &bindJSON)
			if iface, ok := ifaceMap[iname]; ok {
				impl := InterfaceImplRow{EntityType: et, PropertyBindings: map[string]string{}}
				json.Unmarshal(bindJSON, &impl.PropertyBindings)
				iface.Impls = append(iface.Impls, impl)
			}
		}
	}
	return result, nil
}

// UpdateEmbedding 更新本体定义表的 embedding_vec 列
func (s *SchemaStore) UpdateEmbedding(ctx context.Context, table, id string, vec []byte) error {
	var q string
	switch table {
	case "entity_type_def":
		q = "UPDATE entity_type_def SET embedding_vec=? WHERE name=?"
	case "property_def":
		q = "UPDATE property_def SET embedding_vec=? WHERE id=?"
	case "relation_type_def":
		q = "UPDATE relation_type_def SET embedding_vec=? WHERE type=?"
	default:
		return fmt.Errorf("unknown table: %s", table)
	}
	_, err := s.db.ExecContext(ctx, q, vec, id)
	return err
}

package supabase

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// SchemaStore L0 定义表 CRUD（PostgreSQL）。
type SchemaStore struct {
	db *sql.DB
}

func NewSchemaStore(db *sql.DB) *SchemaStore {
	return &SchemaStore{db: db}
}

type EntityTypeDefRow struct {
	Name             string
	ObjectKind       string
	Alias            string
	Description      string
	NLDefinition     string
	Domain           string
	IdentityFields   []string
	ConflictStrategy string
	StoragePrimary   string
	SchemaVersion    string
	EmbeddingVec     []byte
	ObjectViews      json.RawMessage
	Projections      json.RawMessage
	PropertyGroups   json.RawMessage
}

func (s *SchemaStore) ListEntityTypes(ctx context.Context) ([]*EntityTypeDefRow, error) {
	rows, err := pgQuery(ctx, s.db, "SELECT name,COALESCE(object_kind,'entity'),COALESCE(alias,''),COALESCE(description,''),COALESCE(nl_definition,''),domain,identity_fields,COALESCE(conflict_strategy,''),COALESCE(storage_primary,''),schema_version,embedding_vec,COALESCE(object_views,'[]'::jsonb),COALESCE(projections,'[]'::jsonb),COALESCE(property_groups,'[]'::jsonb) FROM entity_type_def")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*EntityTypeDefRow
	for rows.Next() {
		var r EntityTypeDefRow
		var idf, embVec []byte
		if err := rows.Scan(&r.Name, &r.ObjectKind, &r.Alias, &r.Description, &r.NLDefinition, &r.Domain, &idf, &r.ConflictStrategy, &r.StoragePrimary, &r.SchemaVersion, &embVec, &r.ObjectViews, &r.Projections, &r.PropertyGroups); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(idf, &r.IdentityFields)
		r.EmbeddingVec = embVec
		result = append(result, &r)
	}
	return result, rows.Err()
}

type PropertyDefRow struct {
	EntityType       string
	Name             string
	Type             string
	StructRef        string
	SupplyKind       string
	SupplyDescriptor map[string]string
	TruthPolicy      json.RawMessage
	Carrier          string
	Shape            string
	Required         bool
	Description      string
	DisplayLabel     string
	Storage          string
	Validation       json.RawMessage
	EmbeddingVec     []byte
	Modality         string
	Cardinality      string
	Temporality      json.RawMessage
	BindingRef       string
	Projections      json.RawMessage
}

func (s *SchemaStore) ListProperties(ctx context.Context, entityType string) ([]*PropertyDefRow, error) {
	rows, err := pgQuery(ctx, s.db,
		"SELECT entity_type,name,type,COALESCE(struct_ref,''),COALESCE(supply_kind,'declared'),supply_descriptor,truth_policy,COALESCE(carrier,''),COALESCE(shape,''),required,COALESCE(description,''),COALESCE(display_label,''),COALESCE(storage,''),validation,embedding_vec,COALESCE(modality,'structured'),COALESCE(cardinality,'optional'),COALESCE(temporality,'{}'::jsonb),COALESCE(binding_ref,''),COALESCE(projections,'[]'::jsonb) FROM property_def WHERE entity_type=?", entityType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*PropertyDefRow
	for rows.Next() {
		var r PropertyDefRow
		var desc, embVec []byte
		if err := rows.Scan(&r.EntityType, &r.Name, &r.Type, &r.StructRef, &r.SupplyKind, &desc, &r.TruthPolicy, &r.Carrier, &r.Shape, &r.Required, &r.Description, &r.DisplayLabel, &r.Storage, &r.Validation, &embVec, &r.Modality, &r.Cardinality, &r.Temporality, &r.BindingRef, &r.Projections); err != nil {
			return nil, err
		}
		if len(desc) > 0 {
			_ = json.Unmarshal(desc, &r.SupplyDescriptor)
		}
		r.EmbeddingVec = embVec
		result = append(result, &r)
	}
	return result, rows.Err()
}

type RelationTypeDefRow struct {
	Type          string
	Alias         string
	Description   string
	LinkKind      string
	SourceEntity  string
	SourceTypes   []string
	TargetEntity  string
	TargetTypes   []string
	Cardinality   string
	Direction     string
	ForwardLabel  string
	ReverseLabel  string
	IdentityProps []string
	TruthPolicy   json.RawMessage
	DiscoveryMode string
	DiscoveryRule string
	Derivation    json.RawMessage
	Properties    json.RawMessage
	EmbeddingVec  []byte
	Projections   json.RawMessage
}

func (s *SchemaStore) ListRelationTypes(ctx context.Context) ([]*RelationTypeDefRow, error) {
	rows, err := pgQuery(ctx, s.db, `SELECT type,COALESCE(alias,''),COALESCE(description,''),COALESCE(link_kind,'domain_fact'),
		source_entity,COALESCE(source_types,'[]'::jsonb),target_entity,COALESCE(target_types,'[]'::jsonb),
		cardinality,COALESCE(direction,''),COALESCE(forward_label,''),COALESCE(reverse_label,''),
		COALESCE(identity_props,'[]'::jsonb),COALESCE(truth_policy,'null'::jsonb),discovery_mode,COALESCE(discovery_rule,''),
		COALESCE(derivation,'{}'::jsonb),COALESCE(properties,'[]'::jsonb),embedding_vec,COALESCE(projections,'[]'::jsonb)
		FROM relation_type_def`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*RelationTypeDefRow
	for rows.Next() {
		var r RelationTypeDefRow
		var srcTypes, dstTypes, idProps, embVec []byte
		if err := rows.Scan(&r.Type, &r.Alias, &r.Description, &r.LinkKind,
			&r.SourceEntity, &srcTypes, &r.TargetEntity, &dstTypes,
			&r.Cardinality, &r.Direction, &r.ForwardLabel, &r.ReverseLabel, &idProps,
			&r.TruthPolicy, &r.DiscoveryMode, &r.DiscoveryRule, &r.Derivation, &r.Properties, &embVec, &r.Projections); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(srcTypes, &r.SourceTypes)
		_ = json.Unmarshal(dstTypes, &r.TargetTypes)
		_ = json.Unmarshal(idProps, &r.IdentityProps)
		r.EmbeddingVec = embVec
		result = append(result, &r)
	}
	return result, rows.Err()
}

type LogicDefRow struct {
	ID             string
	Name           string
	Intent         string
	LogicType      string
	ResolutionKind string
	SupplyKind     string
	Expression     string
	AppliesTo      string
	OnConflict     string
	Governs        []string
	EffectiveFrom  string
	EffectiveUntil string
	ApproverRole   string
}

func (s *SchemaStore) ListLogic(ctx context.Context) ([]*LogicDefRow, error) {
	rows, err := pgQuery(ctx, s.db, "SELECT id,name,COALESCE(intent,''),logic_type,COALESCE(resolution_kind,'reasoning'),COALESCE(supply_kind,'declared'),COALESCE(expression,''),applies_to,COALESCE(on_conflict,''),COALESCE(governs_json,'[]'::jsonb),COALESCE(effective_from,''),COALESCE(effective_until,''),COALESCE(approver_role,'') FROM logic_def")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*LogicDefRow
	for rows.Next() {
		var r LogicDefRow
		var governs []byte
		if err := rows.Scan(&r.ID, &r.Name, &r.Intent, &r.LogicType, &r.ResolutionKind, &r.SupplyKind, &r.Expression, &r.AppliesTo, &r.OnConflict, &governs, &r.EffectiveFrom, &r.EffectiveUntil, &r.ApproverRole); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(governs, &r.Governs)
		result = append(result, &r)
	}
	return result, rows.Err()
}

type SourceMappingDefRow struct {
	EntityType    string
	MappingKey    string
	BindsEntity   string
	Descriptor    map[string]string
	FieldMap      map[string]string
	FieldProofs   json.RawMessage
	IdentityMap   map[string]string
	SchemaVersion string
}

func (s *SchemaStore) ListSourceMappings(ctx context.Context, entityType string) ([]*SourceMappingDefRow, error) {
	rows, err := pgQuery(ctx, s.db, "SELECT entity_type,mapping_key,binds_entity,descriptor,field_map,COALESCE(field_proofs,'{}'::jsonb),identity_map,schema_version FROM source_mapping_def WHERE entity_type=?", entityType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*SourceMappingDefRow
	for rows.Next() {
		var r SourceMappingDefRow
		var desc, fm, im []byte
		if err := rows.Scan(&r.EntityType, &r.MappingKey, &r.BindsEntity, &desc, &fm, &r.FieldProofs, &im, &r.SchemaVersion); err != nil {
			return nil, err
		}
		if len(desc) > 0 {
			_ = json.Unmarshal(desc, &r.Descriptor)
		}
		if len(fm) > 0 {
			_ = json.Unmarshal(fm, &r.FieldMap)
		}
		if len(im) > 0 {
			_ = json.Unmarshal(im, &r.IdentityMap)
		}
		result = append(result, &r)
	}
	return result, rows.Err()
}

type ActionDefRow struct {
	ID           string
	Name         string
	Alias        string
	SkillRef     json.RawMessage
	TargetEntity string
}

func (s *SchemaStore) ListActions(ctx context.Context) ([]*ActionDefRow, error) {
	rows, err := pgQuery(ctx, s.db, "SELECT id,name,COALESCE(alias,''),skill_ref,target_entity FROM action_def")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*ActionDefRow
	for rows.Next() {
		var r ActionDefRow
		if err := rows.Scan(&r.ID, &r.Name, &r.Alias, &r.SkillRef, &r.TargetEntity); err != nil {
			return nil, err
		}
		result = append(result, &r)
	}
	return result, rows.Err()
}

type EventTypeDefRow struct {
	Name     string
	Alias    string
	Category string
}

func (s *SchemaStore) ListEventTypes(ctx context.Context) ([]*EventTypeDefRow, error) {
	rows, err := pgQuery(ctx, s.db, "SELECT name,COALESCE(alias,''),category FROM event_type_def")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*EventTypeDefRow
	for rows.Next() {
		var r EventTypeDefRow
		if err := rows.Scan(&r.Name, &r.Alias, &r.Category); err != nil {
			return nil, err
		}
		result = append(result, &r)
	}
	return result, rows.Err()
}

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
	StructRef    string
	SemanticRole string
	Required     bool
}
type InterfaceImplRow struct {
	EntityType       string
	PropertyBindings map[string]string
}

func (s *SchemaStore) ListInterfaces(ctx context.Context) ([]*InterfaceDefRow, error) {
	iRows, err := pgQuery(ctx, s.db, "SELECT name,COALESCE(alias,''),COALESCE(description,'') FROM interface_def")
	if err != nil {
		return nil, err
	}
	defer iRows.Close()
	ifaceMap := map[string]*InterfaceDefRow{}
	var result []*InterfaceDefRow
	for iRows.Next() {
		var r InterfaceDefRow
		if err := iRows.Scan(&r.Name, &r.Alias, &r.Description); err != nil {
			return nil, err
		}
		ifaceMap[r.Name] = &r
		result = append(result, &r)
	}

	if err := iRows.Err(); err != nil {
		return nil, err
	}

	pRows, err := pgQuery(ctx, s.db, "SELECT interface_name,name,type,COALESCE(struct_ref,''),COALESCE(semantic_role,''),required FROM interface_property")
	if err != nil {
		return nil, err
	}
	defer pRows.Close()
	for pRows.Next() {
		var iname string
		var p InterfacePropRow
		if err := pRows.Scan(&iname, &p.Name, &p.Type, &p.StructRef, &p.SemanticRole, &p.Required); err != nil {
			return nil, err
		}
		if iface, ok := ifaceMap[iname]; ok {
			iface.Properties = append(iface.Properties, p)
		}
	}
	if err := pRows.Err(); err != nil {
		return nil, err
	}

	imRows, err := pgQuery(ctx, s.db, "SELECT interface_name,entity_type,property_bindings FROM interface_implementation")
	if err != nil {
		return nil, err
	}
	defer imRows.Close()
	for imRows.Next() {
		var iname, et string
		var bindJSON []byte
		if err := imRows.Scan(&iname, &et, &bindJSON); err != nil {
			return nil, err
		}
		if iface, ok := ifaceMap[iname]; ok {
			impl := InterfaceImplRow{EntityType: et, PropertyBindings: map[string]string{}}
			_ = json.Unmarshal(bindJSON, &impl.PropertyBindings)
			iface.Impls = append(iface.Impls, impl)
		}
	}
	return result, imRows.Err()
}

type StructTypeDefRow struct {
	Name          string
	Alias         string
	Description   string
	Fields        json.RawMessage
	SchemaVersion string
}

func (s *SchemaStore) ListStructTypes(ctx context.Context) ([]*StructTypeDefRow, error) {
	rows, err := pgQuery(ctx, s.db, "SELECT name,alias,COALESCE(description,''),fields,schema_version FROM struct_type_def")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*StructTypeDefRow
	for rows.Next() {
		var r StructTypeDefRow
		if err := rows.Scan(&r.Name, &r.Alias, &r.Description, &r.Fields, &r.SchemaVersion); err != nil {
			return nil, err
		}
		result = append(result, &r)
	}
	return result, rows.Err()
}

type MaterialSpecDefRow struct {
	Code           string
	Name           string
	Category       string
	MaxAgeDays     int
	AuthorityLevel string
	Description    string
	SchemaVersion  string
}

func (s *SchemaStore) ListMaterialSpecs(ctx context.Context) ([]*MaterialSpecDefRow, error) {
	rows, err := pgQuery(ctx, s.db, "SELECT code,name,COALESCE(category,''),max_age_days,COALESCE(authority_level,''),COALESCE(description,''),schema_version FROM material_spec_def")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*MaterialSpecDefRow
	for rows.Next() {
		var r MaterialSpecDefRow
		if err := rows.Scan(&r.Code, &r.Name, &r.Category, &r.MaxAgeDays, &r.AuthorityLevel, &r.Description, &r.SchemaVersion); err != nil {
			return nil, err
		}
		result = append(result, &r)
	}
	return result, rows.Err()
}

type SlotProfileDefRow struct {
	ID                string
	Name              string
	Description       string
	TargetKind        string
	TargetRef         string
	RelationEndpoint  string
	RoleFilter        string
	RequiredMaterials []string
	OptionalMaterials []string
	LogicRefs         []string
	SchemaVersion     string
}

func (s *SchemaStore) ListSlotProfiles(ctx context.Context) ([]*SlotProfileDefRow, error) {
	rows, err := pgQuery(ctx, s.db, "SELECT id,name,COALESCE(description,''),target_kind,target_ref,COALESCE(relation_endpoint,''),COALESCE(role_filter,''),COALESCE(required_materials,'[]'::jsonb),COALESCE(optional_materials,'[]'::jsonb),COALESCE(logic_refs,'[]'::jsonb),schema_version FROM slot_profile_def")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*SlotProfileDefRow
	for rows.Next() {
		var r SlotProfileDefRow
		var reqM, optM, lRefs []byte
		if err := rows.Scan(&r.ID, &r.Name, &r.Description, &r.TargetKind, &r.TargetRef, &r.RelationEndpoint, &r.RoleFilter, &reqM, &optM, &lRefs, &r.SchemaVersion); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(reqM, &r.RequiredMaterials)
		_ = json.Unmarshal(optM, &r.OptionalMaterials)
		_ = json.Unmarshal(lRefs, &r.LogicRefs)
		result = append(result, &r)
	}
	return result, rows.Err()
}

type OperationalSpecDefRow struct {
	Domain        string
	Spec          schema.OperationalSpecDef
	SchemaVersion string
}

func (s *SchemaStore) GetOperationalSpec(ctx context.Context, domain string) (*OperationalSpecDefRow, error) {
	var r OperationalSpecDefRow
	var caseJ, artJ, issueJ, propJ []byte
	err := pgQueryRow(ctx, s.db,
		"SELECT domain,case_policy,artifact_policy,issue_policy,proposal_policy,schema_version FROM operational_spec_def WHERE domain=?",
		defaultStr(domain, "default"),
	).Scan(&r.Domain, &caseJ, &artJ, &issueJ, &propJ, &r.SchemaVersion)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(caseJ, &r.Spec.CasePolicy)
	_ = json.Unmarshal(artJ, &r.Spec.ArtifactPolicy)
	_ = json.Unmarshal(issueJ, &r.Spec.IssuePolicy)
	_ = json.Unmarshal(propJ, &r.Spec.ProposalPolicy)
	return &r, nil
}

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
	_, err := pgExec(ctx, s.db, q, vec, id)
	return err
}

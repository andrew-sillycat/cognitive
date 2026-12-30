// Package ontologydesign edits a tenant's draft of the active ontology. Publishing
// and replacing the runtime snapshot remain separate authorisation boundaries.
package ontologydesign

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"

	"dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"gopkg.in/yaml.v3"
)

var (
	ErrNotFound = errors.New("未找到定义")
	ErrConflict = errors.New("模型基线或草稿版本已变化，请刷新后重试")
	ErrInvalid  = errors.New("本体设计校验失败")
)

type Change struct {
	LogObjectType     *schema.LogObjectTypeDef     `json:"log_object_type,omitempty"`
	JourneyContract   *schema.JourneyDef           `json:"journey_contract,omitempty"`
	GraphTemplate     *schema.GraphReasoningPreset `json:"graph_template,omitempty"`
	Base              string                       `json:"base"`
	Revision          int                          `json:"revision"`
	Action            string                       `json:"action"`
	Kind              string                       `json:"kind"`
	Owner             string                       `json:"owner,omitempty"`
	Key               string                       `json:"key"`
	Label             string                       `json:"label,omitempty"`
	Description       string                       `json:"description,omitempty"`
	PrimaryKey        string                       `json:"primary_key,omitempty"`
	PrimaryType       string                       `json:"primary_type,omitempty"`
	PrimaryDisplay    string                       `json:"primary_display,omitempty"`
	DataSource        string                       `json:"data_source,omitempty"`
	Properties        []Property                   `json:"properties,omitempty"`
	Type              string                       `json:"type,omitempty"`
	StructRef         string                       `json:"struct_ref,omitempty"`
	TermRef           *string                      `json:"term_ref,omitempty"`
	ValueTypeRef      *string                      `json:"value_type_ref,omitempty"`     // Retired(A+): 仅用于显式拦截报错
	ValueTypeVersion  *string                      `json:"value_type_version,omitempty"` // Retired(A+): 仅用于显式拦截报错
	Fields            []StructField                `json:"fields,omitempty"`
	SharedProperties  []SharedProperty             `json:"shared_properties,omitempty"`
	PropertyBindings  map[string]string            `json:"property_bindings,omitempty"`
	TargetEntity      string                       `json:"target_entity,omitempty"`
	SkillID           string                       `json:"skill_id,omitempty"`
	RequiresApproval  *bool                        `json:"requires_approval,omitempty"`
	AllowedActorKinds []string                     `json:"allowed_actor_kinds,omitempty"`
	Parameters        []ActionParameter            `json:"parameters,omitempty"`
	Preconditions     []string                     `json:"preconditions,omitempty"`
	Effects           []ActionEffect               `json:"effects,omitempty"`
	StateTransitions  []ActionStateTransition      `json:"state_transitions,omitempty"`
	TrackedObjectType string                       `json:"tracked_object_type,omitempty"`
	SubjectType       string                       `json:"subject_type,omitempty"`
	Objective         string                       `json:"objective,omitempty"`
	Reads             []string                     `json:"reads,omitempty"`
	SuccessField      string                       `json:"success_field,omitempty"`
	SuccessValue      string                       `json:"success_value,omitempty"`
	Stages            []JourneyStage               `json:"stages,omitempty"`
	Blueprint         *schema.BlueprintDef         `json:"blueprint,omitempty"`
	Required          bool                         `json:"required,omitempty"`
	Source            string                       `json:"source,omitempty"`
	Target            string                       `json:"target,omitempty"`
	Cardinality       string                       `json:"cardinality,omitempty"`
	// Older editors omit the extended relation fields. Distinguish omissions
	// from explicit false, empty names and empty property/identity lists.
	AdjudicationMode   *string                    `json:"adjudication_mode,omitempty"`
	Direction          *string                    `json:"direction,omitempty"`
	ForwardLabel       *string                    `json:"forward_label,omitempty"`
	ReverseLabel       *string                    `json:"reverse_label,omitempty"`
	ForwardAPI         *string                    `json:"forward_api,omitempty"`
	ReverseAPI         *string                    `json:"reverse_api,omitempty"`
	Mapping            *schema.RelationMappingDef `json:"mapping,omitempty"`
	RelationProperties []RelationProperty         `json:"relation_properties,omitempty"`
	IdentityProps      []string                   `json:"identity_props,omitempty"`
	Timeline           *bool                      `json:"timeline,omitempty"`
}

type Document struct {
	ViewingRelease        *ReleaseSummary               `json:"viewing_release,omitempty"`
	ActiveBase            string                        `json:"active_base,omitempty"`
	ActiveVersion         string                        `json:"active_version,omitempty"`
	LogObjectTypes        []schema.LogObjectTypeDef     `json:"log_object_types,omitempty"`
	PublishedLogIDs       []string                      `json:"published_log_ids,omitempty"`
	HostObjectTypes       []schema.HostObjectTypeDef    `json:"host_object_types,omitempty"`
	GraphTemplates        []schema.GraphReasoningPreset `json:"graph_templates"`
	AddedTemplates        []string                      `json:"added_templates,omitempty"`
	ChangedTemplates      []string                      `json:"changed_templates,omitempty"`
	CanGenerateJoinTable  bool                          `json:"can_generate_join_table,omitempty"`
	RelationPolicyEnabled bool                          `json:"relation_policy_enabled"`
	ObjectWizard          bool                          `json:"object_wizard"`
	RelationDesign        bool                          `json:"relation_design"`
	RelationAxes          bool                          `json:"relation_axes"`
	RelationContract      bool                          `json:"relation_contract"`
	SampleModel           bool                          `json:"sample_model,omitempty"`
	Domain                string                        `json:"domain"`
	Version               string                        `json:"version"`
	Base                  string                        `json:"base"`
	Revision              int                           `json:"revision"`
	Entities              []Entity                      `json:"entities"`
	Relations             []Relation                    `json:"relations"`
	Structs               []Struct                      `json:"structs"`
	Interfaces            []Interface                   `json:"interfaces"`
	Actions               []Action                      `json:"actions"`
	Journeys              []Journey                     `json:"journeys"`
	Blueprints            []BlueprintView               `json:"blueprints"`
	AvailableDatasets     []CatalogDatasetView          `json:"available_datasets,omitempty"`
	CatalogTablesTotal    int                           `json:"catalog_tables_total"`
	RemovedStructs        []string                      `json:"removed_structs"`
	RemovedInterfaces     []string                      `json:"removed_interfaces"`
	RemovedActions        []string                      `json:"removed_actions"`
	RemovedJourneys       []string                      `json:"removed_journeys"`
	RemovedBlueprints     []string                      `json:"removed_blueprints"`
	RemovedEntities       []string                      `json:"removed_entities"`
	RemovedRelations      []string                      `json:"removed_relations"`
	Dirty                 bool                          `json:"dirty"`
}

type Entity struct {
	Key            string                   `json:"key"`
	Label          string                   `json:"label"`
	Description    string                   `json:"description"`
	PrimaryKeys    []string                 `json:"primary_keys"`
	PrimaryDisplay string                   `json:"primary_display,omitempty"`
	DataSource     string                   `json:"data_source,omitempty"`
	Properties     []Property               `json:"properties"`
	Implements     []EntityInterfaceBinding `json:"implements,omitempty"`
	Usages         []EntityUsage            `json:"usages,omitempty"`
	Changed        bool                     `json:"changed"`
}

type Property struct {
	Key              string   `json:"key"`
	Label            string   `json:"label"`
	Type             string   `json:"type"`
	EnumValues       []string `json:"enum_values,omitempty"`
	StructRef        string   `json:"struct_ref,omitempty"`
	TermRef          string `json:"term_ref,omitempty"`
	ValueTypeRef     string `json:"value_type_ref,omitempty"`     // Retired(A+): 仅用于输入拦截
	ValueTypeVersion string `json:"value_type_version,omitempty"` // Retired(A+): 仅用于输入拦截
	Description      string `json:"description"`
	Required         bool   `json:"required"`
	SourceColumn     string `json:"source_column,omitempty"`
}

type Relation struct {
	EvidencePolicy     *schema.TruthPolicyDef        `json:"evidence_policy,omitempty"`
	SourceCheck        *snapshot.RelationSourceCheck `json:"source_check,omitempty"`
	CanBindSource      bool                          `json:"can_bind_source,omitempty"`
	Key                string                        `json:"key"`
	Label              string                        `json:"label"`
	Source             string                        `json:"source"`
	Target             string                        `json:"target"`
	Cardinality        string                        `json:"cardinality"`
	Description        string                        `json:"description"`
	Changed            bool                          `json:"changed"`
	ReadOnly           bool                          `json:"readonly"`
	Direction          string                        `json:"direction"`
	AdjudicationMode   string                        `json:"adjudication_mode"`
	Discovery          string                        `json:"discovery"`
	Derivation         string                        `json:"derivation"`
	LinkKind           string                        `json:"link_kind"`
	SourceTypes        []string                      `json:"source_types,omitempty"`
	TargetTypes        []string                      `json:"target_types,omitempty"`
	ForwardLabel       string                        `json:"forward_label"`
	ReverseLabel       string                        `json:"reverse_label"`
	ForwardAPI         string                        `json:"forward_api"`
	ReverseAPI         string                        `json:"reverse_api"`
	Mapping            *schema.RelationMappingDef    `json:"mapping,omitempty"`
	RelationProperties []RelationProperty            `json:"relation_properties,omitempty"`
	IdentityProps      []string                      `json:"identity_props,omitempty"`
	Timeline           bool                          `json:"timeline"`
	Usages             []RelationUsage               `json:"usages,omitempty"`
	StructureLock      string                        `json:"structure_lock,omitempty"`
}

// Keep the design API independent of the legacy uppercase JSON keys in drafts.
type RelationProperty struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	StructRef   string   `json:"struct_ref,omitempty"`
	Description string   `json:"description,omitempty"`
	Required    bool     `json:"required,omitempty"`
	Enum        []string `json:"enum,omitempty"`
}

type RelationUsage struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Role  string `json:"role"`
}

type Service struct {
	journeyAsset func(context.Context, string, string, schema.JourneyRefParts) bool
	catalog      snapshot.RelationCatalog
	views        ViewStore
	db           *sqlutil.DB
	snap         snapshot.Provider
}

func (s *Service) WithJourneyAssets(lookup func(context.Context, string, string, schema.JourneyRefParts) bool) *Service {
	copy := *s
	copy.journeyAsset = lookup
	return &copy
}

func (s *Service) WithRelationCatalog(c snapshot.RelationCatalog) *Service {
	s.catalog = c
	return s
}

func New(ctx context.Context, db *sql.DB, snap snapshot.Provider) (*Service, error) {
	if db == nil || snap == nil {
		return nil, errors.New("ontology design requires a snapshot and Supabase store")
	}
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ontology_design_draft (
		tenant_id TEXT NOT NULL, base_digest TEXT NOT NULL, revision BIGINT NOT NULL,
		definitions TEXT NOT NULL, changed_by TEXT NOT NULL,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (tenant_id, base_digest)
	)`)
	if err != nil {
		return nil, fmt.Errorf("create ontology draft store: %w", err)
	}
	svc := &Service{db: sqlutil.Wrap(db), snap: snap}
	if err := svc.initReleaseTables(ctx); err != nil {
		return nil, err
	}
	return svc, nil
}

// Only the editable sections are stored. Other declarations (including
// legacy policies omitted by JSON) are always taken from the same pinned base.
type definitions struct {
	LogObjectTypes  []schema.LogObjectTypeDef
	Governance      *schema.GovernanceDef
	Operational     *schema.OperationalSpecDef
	GraphReasoning  *schema.GraphReasoningDef
	Entities        map[string]schema.EntityTypeDef
	Relations       []schema.RelationDef
	Structs         map[string]schema.StructTypeDef
	Interfaces      []schema.InterfaceDef
	Actions         []schema.ActionDef
	Journeys        []schema.JourneyDef
	Blueprints      []schema.BlueprintDef
	MaterialCatalog []schema.MaterialSpecDef
	SlotProfiles    []schema.SlotProfileDef
	Logic           []schema.LogicDef
}

type draft struct {
	published *schema.OntologyModel
	model     *schema.OntologyModel
	base      string
	revision  int
}

func (s *Service) load(ctx context.Context, tenant string) (*draft, error) {
	if strings.TrimSpace(tenant) == "" {
		return nil, fmt.Errorf("%w: 缺少租户", ErrInvalid)
	}
	m := s.snap.CurrentModel()
	if m == nil {
		return nil, fmt.Errorf("%w: 暂无生效模型", ErrNotFound)
	}
	// Include domain, version and all declarations, even when the same package
	// version is reloaded from changed source files.
	raw, err := yaml.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("encode ontology base: %w", err)
	}
	d := &draft{published: m, model: schema.CloneOntologyModel(m), base: fmt.Sprintf("%x", sha256.Sum256(raw))}
	var data string
	err = s.db.QueryRowContext(ctx, `SELECT revision, definitions FROM ontology_design_draft WHERE tenant_id = ? AND base_digest = ?`, tenant, d.base).Scan(&d.revision, &data)
	if errors.Is(err, sql.ErrNoRows) {
		return d, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read ontology draft: %w", err)
	}
	var defs definitions
	if err = json.Unmarshal([]byte(data), &defs); err != nil {
		return nil, fmt.Errorf("decode ontology draft: %w", err)
	}
	if defs.GraphReasoning != nil {
		d.model.GraphReasoning = defs.GraphReasoning
	}
	d.model.EntityTypes = defs.Entities
	if defs.LogObjectTypes != nil {
		d.model.LogObjectTypes = defs.LogObjectTypes
	}
	d.model.Relations = defs.Relations
	// Existing drafts predate struct editing; preserve the pinned model's
	// definitions unless the draft explicitly saved a (possibly empty) map.
	if defs.Structs != nil {
		d.model.StructTypes = defs.Structs
	}
	if defs.Interfaces != nil {
		d.model.Interfaces = defs.Interfaces
	}
	if defs.Actions != nil {
		d.model.Actions = defs.Actions
	}
	if defs.Journeys != nil {
		d.model.Journeys = defs.Journeys
	}
	if defs.Blueprints != nil {
		d.model.Blueprints = defs.Blueprints
	}
	if defs.MaterialCatalog != nil {
		d.model.MaterialCatalog = defs.MaterialCatalog
	}
	if defs.SlotProfiles != nil {
		d.model.SlotProfiles = defs.SlotProfiles
	}
	if defs.Logic != nil {
		d.model.Logic = defs.Logic
	}
	if defs.Governance != nil {
		d.model.Governance = defs.Governance
	}
	if defs.Operational != nil {
		d.model.Operational = defs.Operational
	}
	return d, nil
}

func (s *Service) Read(ctx context.Context, tenant string) (*Document, error) {
	return s.ReadForScope(ctx, tenant, "")
}

func (s *Service) ReadForScope(ctx context.Context, tenant, org string) (*Document, error) {
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, err
	}
	return s.designDocumentForScope(ctx, d, tenant, org), nil
}

func (s *Service) Change(ctx context.Context, tenant, user string, c Change) (*Document, error) {
	return s.ChangeForScope(ctx, tenant, "", user, c)
}

func (s *Service) ChangeForScope(ctx context.Context, tenant, org, user string, c Change) (*Document, error) {
	if strings.TrimSpace(user) == "" {
		return nil, fmt.Errorf("%w: 缺少编辑人", ErrInvalid)
	}
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if c.Base != d.base || c.Revision != d.revision {
		return nil, ErrConflict
	}
	if c.Action == "reset" {
		d.model = schema.CloneOntologyModel(d.published)
	} else if err := s.apply(ctx, d, c); err != nil {
		return nil, err
	}
	if c.Kind == "relation_source" {
		if check, ok := snapshot.CheckRelationSources(ctx, d.model, s.catalog)[strings.TrimSpace(c.Key)]; !ok || check.Status == "blocked" {
			return nil, invalid("无法绑定关联表。%s", check.Detail)
		}
	}
	raw, err := json.Marshal(definitions{
		LogObjectTypes:  nonNilSlice(d.model.LogObjectTypes),
		Governance:      d.model.Governance,
		Operational:     d.model.Operational,
		GraphReasoning:  d.model.GraphReasoning,
		Entities:        d.model.EntityTypes,
		Relations:       d.model.Relations,
		Structs:         d.model.StructTypes,
		Interfaces:      nonNilInterfaces(d.model.Interfaces),
		Actions:         nonNilActions(d.model.Actions),
		Journeys:        nonNilJourneys(d.model.Journeys),
		Blueprints:      nonNilBlueprints(d.model.Blueprints),
		MaterialCatalog: nonNilSlice(d.model.MaterialCatalog),
		SlotProfiles:    nonNilSlice(d.model.SlotProfiles),
		Logic:           nonNilSlice(d.model.Logic),
	})
	if err != nil {
		return nil, fmt.Errorf("encode ontology draft: %w", err)
	}
	if s.snap.CurrentModel() != d.published {
		return nil, ErrConflict
	}
	var result sql.Result
	if d.revision == 0 {
		result, err = s.db.ExecContext(ctx, `INSERT INTO ontology_design_draft (tenant_id,base_digest,revision,definitions,changed_by)
			VALUES(?,?,1,?,?) ON CONFLICT(tenant_id,base_digest) DO NOTHING`, tenant, d.base, string(raw), user)
	} else {
		result, err = s.db.ExecContext(ctx, `UPDATE ontology_design_draft SET definitions=?, revision=revision+1,
			changed_by=?, updated_at=CURRENT_TIMESTAMP WHERE tenant_id=? AND base_digest=? AND revision=?`, string(raw), user, tenant, d.base, d.revision)
	}
	if err != nil {
		return nil, fmt.Errorf("save ontology draft: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, ErrConflict
	}
	d.revision++
	return s.designDocumentForScope(ctx, d, tenant, org), nil
}

func nonempty(label, fallback string) string {
	if strings.TrimSpace(label) == "" {
		return fallback
	}
	return label
}

func readonly(m *schema.OntologyModel, r schema.RelationDef, count int) bool {
	_, source := m.EntityTypes[r.SourceEntity]
	_, target := m.EntityTypes[r.TargetEntity]
	return count != 1 || !source || !target || len(r.SourceTypes) > 0 || len(r.TargetTypes) > 0
}

// A JSON round trip elides empty optional maps/slices. A reset or an edit to
// a different object must not mark these untouched definitions as changed.
func sameDefinition(a, b any) bool {
	if reflect.DeepEqual(a, b) {
		return true
	}
	left, lerr := json.Marshal(a)
	right, rerr := json.Marshal(b)
	return lerr == nil && rerr == nil && slices.Equal(left, right)
}

func (d *draft) document() *Document {
	m, b := d.model, d.published
	doc := &Document{ObjectWizard: true, RelationDesign: true, RelationContract: true, RelationAxes: true,
		Domain: m.Domain, Version: m.Version, Base: d.base, Revision: d.revision,
		Entities: []Entity{}, Relations: []Relation{}, RemovedEntities: []string{}, RemovedRelations: []string{}}
	doc.RelationPolicyEnabled = m.Governance != nil && strings.TrimSpace(m.Governance.RiskTier) != ""
	doc.SampleModel = m.Source != nil && m.Source.Kind == "sample"
	entityUsages := indexEntityUsages(m)
	for key, e := range m.EntityTypes {
		orig, exists := b.EntityTypes[key]
		source, columns := entitySource(e)
		item := Entity{Key: key, Label: nonempty(e.Alias, key), Description: e.Description, PrimaryDisplay: e.PrimaryDisplay, DataSource: source,
			PrimaryKeys: append([]string{}, e.IdentityFields...), Properties: []Property{}, Usages: entityUsages[key], Changed: !exists || !sameDefinition(orig, e)}
		doc.Dirty = doc.Dirty || item.Changed
		for name, p := range e.Properties {
			label, desc := p.DisplayLabel, p.Description
			if p.Semantic != nil {
				label = nonempty(p.Semantic.Alias, label)
				desc = nonempty(p.Semantic.Description, desc)
			}
			var enumVals []string
			if name == "business_state" && len(e.States.Values) > 0 {
				enumVals = slices.Clone(e.States.Values)
			} else if p.Validation != nil && len(p.Validation.Enum) > 0 {
				enumVals = slices.Clone(p.Validation.Enum)
			}
			item.Properties = append(item.Properties, Property{
				Key:          name,
				Label:        nonempty(label, name),
				Type:         p.Type,
				EnumValues:   enumVals,
				StructRef:    p.StructRef,
				TermRef:      p.TermRef,
				Description:  desc,
				Required:     p.Required,
				SourceColumn: columns[name],
			})
		}
		sort.Slice(item.Properties, func(i, j int) bool { return item.Properties[i].Key < item.Properties[j].Key })
		doc.Entities = append(doc.Entities, item)
	}
	sort.Slice(doc.Entities, func(i, j int) bool { return doc.Entities[i].Key < doc.Entities[j].Key })
	for key := range b.EntityTypes {
		if _, exists := m.EntityTypes[key]; !exists {
			doc.RemovedEntities = append(doc.RemovedEntities, key)
		}
	}
	slices.Sort(doc.RemovedEntities)
	original := map[string]schema.RelationDef{}
	refs := d.indexRelations()
	counts := map[string]int{}
	for _, r := range b.Relations {
		original[r.Type] = r
	}
	for _, r := range m.Relations {
		counts[r.Type]++
	}
	for _, r := range m.Relations {
		orig, exists := original[r.Type]
		item := Relation{Key: r.Type, Label: r.Alias, Description: r.Description, Cardinality: r.Cardinality,
			Source: nonempty(r.SourceEntity, strings.Join(r.SourceTypes, " / ")), Target: nonempty(r.TargetEntity, strings.Join(r.TargetTypes, " / ")),
			AdjudicationMode: refs.adjudication[r.Type], Direction: r.Direction, Discovery: r.Discovery.Mode, Derivation: r.Derivation.Mode, LinkKind: r.LinkKind,
			SourceTypes: r.SourceTypes, TargetTypes: r.TargetTypes, Timeline: r.Timeline, IdentityProps: r.IdentityProps,
			ForwardLabel: r.ForwardLabel, ReverseLabel: r.ReverseLabel, ForwardAPI: r.ForwardAPI, ReverseAPI: r.ReverseAPI,
			EvidencePolicy: r.TruthPolicy, CanBindSource: canBindSource(r, orig, counts[r.Type]), Mapping: r.Mapping, Usages: refs.usages[r.Type], StructureLock: refs.locks[r.Type],
			Changed: counts[r.Type] == 1 && (!exists || !sameDefinition(orig, r)), ReadOnly: readonly(m, r, counts[r.Type])}
		for _, prop := range r.Properties {
			item.RelationProperties = append(item.RelationProperties, RelationProperty(prop))
		}
		doc.Dirty = doc.Dirty || item.Changed
		doc.Relations = append(doc.Relations, item)
	}
	sort.SliceStable(doc.Relations, func(i, j int) bool { return doc.Relations[i].Key < doc.Relations[j].Key })
	for key := range original {
		if counts[key] == 0 {
			doc.RemovedRelations = append(doc.RemovedRelations, key)
		}
	}
	slices.Sort(doc.RemovedRelations)
	d.describeStructs(doc)
	d.describeInterfaces(doc)
	d.describeActions(doc)
	d.describeJourneys(doc)
	doc.GraphTemplates = graphreasoning.EditablePresets(m)
	doc.HostObjectTypes, doc.LogObjectTypes = m.HostObjectTypes, nonNilSlice(m.LogObjectTypes)
	for _, pubLog := range b.LogObjectTypes {
		doc.PublishedLogIDs = append(doc.PublishedLogIDs, pubLog.ID)
	}
	slices.Sort(doc.PublishedLogIDs)
	doc.Dirty = doc.Dirty || !sameDefinition(nonNilSlice(b.LogObjectTypes), nonNilSlice(m.LogObjectTypes))
	for _, diff := range templateDiffs(b, m) {
		doc.ChangedTemplates = append(doc.ChangedTemplates, diff.Key)
		if diff.Action == "added" {
			doc.AddedTemplates = append(doc.AddedTemplates, diff.Key)
		}
		doc.Dirty = true
	}
	// Re-index reverse entity usages after all editable sections are loaded in d.model.
	doc.Dirty = doc.Dirty || len(doc.RemovedEntities) > 0 || len(doc.RemovedRelations) > 0
	return doc
}

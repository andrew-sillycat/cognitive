package ontologydesign

import (
	"context"
	"slices"
	"sort"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// EntityUsage describes a downstream ontology or application asset referencing
// an object type (and optionally specific property paths on that object type).
type EntityUsage struct {
	Kind   string   `json:"kind"` // "view" | "interface" | "logic" | "action" | "function" | "journey" | "event"
	Key    string   `json:"key"`
	Label  string   `json:"label"`
	Role   string   `json:"role,omitempty"`
	Fields []string `json:"fields,omitempty"`
	Broken []string `json:"broken,omitempty"`
}

// ViewSummary is the decoupled projection returned by an optional ViewStore.
type ViewSummary struct {
	ID           string
	Name         string
	Entity       string
	Published    bool
	Fields       []string
	BrokenFields []string
}

// ViewStore allows ontologydesign to inspect and carry forward organisation
// scene views without coupling package imports to sceneview.
type ViewStore interface {
	InspectViews(ctx context.Context, tenant, org string, active, candidate *schema.OntologyModel) ([]ViewSummary, error)
	CarryForwardViews(ctx context.Context, tenant, org string, active, candidate *schema.OntologyModel) (int, error)
}

// SolutionViewReceipt describes the per-blueprint SceneView compile & publish
// result returned during ontology / solution publication.
type SolutionViewReceipt struct {
	BlueprintID   string `json:"blueprint_id"`
	BlueprintName string `json:"blueprint_name,omitempty"`
	ViewID        string `json:"view_id"`
	AnchorEntity  string `json:"anchor_entity,omitempty"`
	Revision      int    `json:"revision,omitempty"`
	Status        string `json:"status"`
	ActionsBound  int    `json:"actions_bound,omitempty"`
	ChecksBound   int    `json:"checks_bound,omitempty"`
	Reason        string `json:"reason,omitempty"`
}

// SolutionViewProvisioner is an optional capability of ViewStore that compiles
// and publishes executable multi-stage SceneView workbenches when a Solution
// Designer blueprint is published.
type SolutionViewProvisioner interface {
	ProvisionSolutionViews(ctx context.Context, tenant, org string, model *schema.OntologyModel) ([]string, error)
}

// DetailedSolutionViewProvisioner extends SolutionViewProvisioner with
// per-blueprint structured receipts and compensation cleanup on failed publish.
type DetailedSolutionViewProvisioner interface {
	ProvisionSolutionViewsDetailed(ctx context.Context, tenant, org string, model *schema.OntologyModel) ([]SolutionViewReceipt, error)
	PurgeModelViews(ctx context.Context, tenant, org string, model *schema.OntologyModel) error
}

func (s *Service) WithViewStore(v ViewStore) *Service {
	s.views = v
	return s
}

func extractEntityFields(entityKey string, refs []string) []string {
	prefix := entityKey + "."
	out := []string{}
	seen := map[string]bool{}
	for _, r := range refs {
		field := ""
		if strings.HasPrefix(r, prefix) {
			field = strings.TrimSuffix(strings.TrimPrefix(r, prefix), "[]")
		}
		if field != "" && !seen[field] {
			seen[field] = true
			out = append(out, field)
		}
	}
	return out
}

func referencesEntity(entityKey string, refs []string) bool {
	prefix := entityKey + "."
	for _, r := range refs {
		if r == entityKey || r == entityKey+"[]" || strings.HasPrefix(r, prefix) {
			return true
		}
	}
	return false
}

// indexEntityUsages builds reverse references from model declarations to each
// EntityType in a single pass. When an entity has no usages, its slice remains
// nil so omitempty keeps backward-compatible JSON and DeepEqual behaviour.
func indexEntityUsages(m *schema.OntologyModel) map[string][]EntityUsage {
	out := map[string][]EntityUsage{}
	if m == nil {
		return out
	}
	add := func(entityKey string, u EntityUsage) {
		if _, ok := m.EntityTypes[entityKey]; !ok {
			return
		}
		out[entityKey] = append(out[entityKey], u)
	}

	// 1. Interfaces & shared property bindings
	ifaces := slices.Clone(m.Interfaces)
	sort.Slice(ifaces, func(i, j int) bool { return ifaces[i].Name < ifaces[j].Name })
	for _, iface := range ifaces {
		name := iface.Name
		if name == "" {
			continue
		}
		for _, impl := range iface.Implementations {
			fields := []string{}
			seen := map[string]bool{}
			for _, sp := range iface.SharedProperties {
				target := impl.PropertyBindings[sp.Name]
				if target == "" {
					target = sp.Name
				}
				if target != "" && !seen[target] {
					seen[target] = true
					fields = append(fields, target)
				}
			}
			slices.Sort(fields)
			add(impl.EntityType, EntityUsage{
				Kind:   "interface",
				Key:    name,
				Label:  nonempty(iface.Alias, name),
				Role:   "实现接口",
				Fields: fields,
			})
		}
	}

	// 2. Logic rules
	for _, l := range m.Logic {
		if l.ID == "" {
			continue
		}
		matched := map[string]string{}
		if l.AppliesTo != "" {
			if _, ok := m.EntityTypes[l.AppliesTo]; ok {
				matched[l.AppliesTo] = "适用主体"
			}
			for _, expanded := range m.ExpandSubjectTypes(l.AppliesTo) {
				if _, ok := m.EntityTypes[expanded]; ok && matched[expanded] == "" {
					matched[expanded] = "接口适用主体"
				}
			}
		}
		for entityKey := range m.EntityTypes {
			if matched[entityKey] != "" {
				continue
			}
			if referencesEntity(entityKey, l.Reads) || referencesEntity(entityKey, l.Writes) {
				matched[entityKey] = "读写引用"
			}
		}
		keys := make([]string, 0, len(matched))
		for k := range matched {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, entityKey := range keys {
			fields := extractEntityFields(entityKey, append(slices.Clone(l.Reads), l.Writes...))
			add(entityKey, EntityUsage{
				Kind:   "logic",
				Key:    l.ID,
				Label:  nonempty(l.Name, l.ID),
				Role:   matched[entityKey],
				Fields: fields,
			})
		}
	}

	// 3. Actions
	for _, a := range m.Actions {
		if a.ID == "" {
			continue
		}
		matched := map[string]string{}
		if a.TargetEntity != "" {
			matched[a.TargetEntity] = "目标对象"
		}
		for _, ef := range a.Effects {
			for entityKey := range m.EntityTypes {
				if matched[entityKey] == "" && (ef.Target == entityKey || strings.HasPrefix(ef.Target, entityKey+".")) {
					matched[entityKey] = "变更副作用"
				}
			}
		}
		for _, st := range a.StateTransitions {
			if st.ObjectType != "" && matched[st.ObjectType] == "" {
				matched[st.ObjectType] = "状态流转"
			}
		}
		keys := make([]string, 0, len(matched))
		for k := range matched {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, entityKey := range keys {
			refs := append(slices.Clone(a.SkillRef.Reads), a.SkillRef.Writes...)
			for _, ef := range a.Effects {
				refs = append(refs, ef.Target)
			}
			for _, p := range a.Parameters {
				if p.Source != "" {
					refs = append(refs, p.Source)
				}
			}
			fields := extractEntityFields(entityKey, refs)
			for _, st := range a.StateTransitions {
				if st.ObjectType == entityKey && st.Property != "" && !slices.Contains(fields, st.Property) {
					fields = append(fields, st.Property)
				}
			}
			add(entityKey, EntityUsage{
				Kind:   "action",
				Key:    a.ID,
				Label:  nonempty(a.Alias, nonempty(a.Name, a.ID)),
				Role:   matched[entityKey],
				Fields: fields,
			})
		}
	}

	// 4. Functions
	for _, f := range m.Functions {
		if f.ID == "" {
			continue
		}
		matched := map[string][]string{}
		for _, ar := range f.AllowedReads {
			if ar.ObjectType != "" {
				matched[ar.ObjectType] = append(matched[ar.ObjectType], ar.Properties...)
			}
		}
		for _, ports := range [][]schema.FunctionPort{f.Inputs, f.Outputs} {
			for _, port := range ports {
				if port.ObjectTypeRef != "" {
					if _, exists := matched[port.ObjectTypeRef]; !exists {
						matched[port.ObjectTypeRef] = nil
					}
				}
			}
		}
		for entityKey := range m.EntityTypes {
			if _, exists := matched[entityKey]; !exists && referencesEntity(entityKey, f.Reads) {
				matched[entityKey] = extractEntityFields(entityKey, f.Reads)
			}
		}
		keys := make([]string, 0, len(matched))
		for k := range matched {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, entityKey := range keys {
			add(entityKey, EntityUsage{
				Kind:   "function",
				Key:    f.ID,
				Label:  nonempty(f.Name, f.ID),
				Role:   "函数契约",
				Fields: matched[entityKey],
			})
		}
	}

	// 5. Journeys
	for _, j := range m.Journeys {
		if j.ID == "" {
			continue
		}
		tracked := j.TrackedObjectType
		if tracked == "" {
			tracked = j.BoundObjectType
		}
		matched := map[string]string{}
		if tracked != "" {
			matched[tracked] = "跟踪对象"
		}
		if j.SubjectType != "" && matched[j.SubjectType] == "" {
			matched[j.SubjectType] = "主体对象"
		}
		for _, p := range j.Participants {
			if p.EntityType != "" && matched[p.EntityType] == "" {
				matched[p.EntityType] = "参与对象"
			}
		}
		if j.ContextContract != nil {
			for entityKey := range m.EntityTypes {
				if matched[entityKey] == "" && referencesEntity(entityKey, j.ContextContract.Reads) {
					matched[entityKey] = "上下文读取"
				}
			}
		}
		keys := make([]string, 0, len(matched))
		for k := range matched {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, entityKey := range keys {
			var fields []string
			if j.ContextContract != nil {
				fields = extractEntityFields(entityKey, j.ContextContract.Reads)
			}
			if entityKey == tracked {
				for _, sc := range j.SuccessCriteria {
					if sc.Field != "" && !slices.Contains(fields, sc.Field) {
						fields = append(fields, sc.Field)
					}
				}
			}
			add(entityKey, EntityUsage{
				Kind:   "journey",
				Key:    j.ID,
				Label:  nonempty(j.Alias, nonempty(j.Name, j.ID)),
				Role:   matched[entityKey],
				Fields: fields,
			})
		}
	}

	// 6. Event types
	for _, ev := range m.EventTypes {
		if ev.Name == "" {
			continue
		}
		for _, ref := range ev.RelatedEntities {
			if ref.EntityType != "" {
				add(ref.EntityType, EntityUsage{
					Kind:  "event",
					Key:   ev.Name,
					Label: nonempty(ev.Alias, ev.Name),
					Role:  nonempty(ref.Role, "关联事件"),
				})
			}
		}
	}
	return out
}

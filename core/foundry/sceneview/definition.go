package sceneview

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type QueueSpec struct {
	Columns   []string `json:"columns"`
	Controls  []string `json:"controls,omitempty"`
	SortField string   `json:"sort_field,omitempty"`
	SortDir   string   `json:"sort_dir,omitempty"`
}
type Perspective struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	FactLens string        `json:"fact_lens,omitempty"`
	Fields   []string      `json:"fields"`
	Links    []LinkSection `json:"links,omitempty"`
}
type LinkSection struct {
	ID           string   `json:"id"`
	Label        string   `json:"label"`
	Relation     string   `json:"relation"`
	Direction    string   `json:"direction"`
	TargetEntity string   `json:"target_entity"`
	Fields       []string `json:"fields"`
	Aggregate    string   `json:"aggregate,omitempty"`
}
type CheckSpec struct {
	ID           string            `json:"id"`
	Label        string            `json:"label"`
	Kind         string            `json:"kind"`
	Ref          string            `json:"ref"`
	Inputs       map[string]string `json:"inputs,omitempty"`
	ThresholdBps *int64            `json:"threshold_bps,omitempty"`
}
type EntityRelationOption struct {
	Relation     string `json:"relation"`
	Label        string `json:"label"`
	Direction    string `json:"direction"`
	TargetEntity string `json:"target_entity"`
	TargetLabel  string `json:"target_label,omitempty"`
}
type CheckOption struct {
	Kind    string   `json:"kind"`
	Ref     string   `json:"ref"`
	Label   string   `json:"label"`
	Inputs  []string `json:"inputs"`
	Version string   `json:"version,omitempty"`
	Host    string   `json:"host_entity,omitempty"`
	Joined  []string `json:"joined_relations,omitempty"`
	Formula string   `json:"formula,omitempty"`
}
type ActionOption struct {
	ID               string      `json:"id"`
	Name             string      `json:"name"`
	Description      string      `json:"description,omitempty"`
	Parameters       []Parameter `json:"parameters"`
	RequiresApproval bool        `json:"requires_approval"`
	GateRefs         []string    `json:"gate_refs,omitempty"`
	RequiredFields   []string    `json:"required_fields,omitempty"`
	TouchedFields    []string    `json:"touched_fields,omitempty"`
}
type Parameter struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

func (entity *Entity) options(model *schema.OntologyModel) {
	entity.Relations = []EntityRelationOption{}
	entity.AvailableChecks = []CheckOption{}
	entity.AvailableActions = []ActionOption{}
	for _, relation := range model.Relations {
		for _, from := range append(slices.Clone(relation.SourceTypes), relation.SourceEntity) {
			for _, to := range append(slices.Clone(relation.TargetTypes), relation.TargetEntity) {
				if from == "" || to == "" {
					continue
				}
				label := cmp.Or(relation.Alias, relation.Type)
				if from == entity.Key {
					targetLabel := cmp.Or(model.EntityTypes[to].Alias, to)
					entity.Relations = append(entity.Relations, EntityRelationOption{Relation: relation.Type, Label: label, Direction: "forward", TargetEntity: to, TargetLabel: targetLabel})
				}
				if to == entity.Key {
					sourceLabel := cmp.Or(model.EntityTypes[from].Alias, from)
					entity.Relations = append(entity.Relations, EntityRelationOption{Relation: relation.Type, Label: label, Direction: "inverse", TargetEntity: from, TargetLabel: sourceLabel})
				}
			}
		}
	}
	for _, action := range model.Actions {
		if action.TargetEntity != entity.Key {
			continue
		}
		option := ActionOption{
			ID:               action.ID,
			Name:             cmp.Or(action.Alias, action.Name, action.ID),
			Description:      strings.TrimSpace(action.Description),
			Parameters:       []Parameter{},
			RequiresApproval: action.Governance.RequiresApproval || model.Governance != nil && model.Governance.RiskTier == schema.RiskTierHighRiskDecision,
		}
		for _, param := range action.Parameters {
			option.Parameters = append(option.Parameters, Parameter{param.Name, param.Type, param.Required})
		}
		addUniq := func(dst *[]string, v string) {
			v = strings.TrimSpace(v)
			if v != "" && !slices.Contains(*dst, v) {
				*dst = append(*dst, v)
			}
		}
		for _, ref := range action.AppliedLogics {
			addUniq(&option.GateRefs, ref.LogicID)
		}
		for _, rule := range model.Logic {
			if slices.Contains(rule.Governs, action.ID) {
				addUniq(&option.GateRefs, rule.ID)
			}
		}
		for _, pre := range action.Preconditions {
			if parts := conditionPattern.FindStringSubmatch(strings.TrimSpace(pre)); parts != nil {
				token := parts[2]
				isRule := strings.HasPrefix(token, "RULE_") || slices.ContainsFunc(model.Logic, func(r schema.LogicDef) bool { return r.ID == token })
				if isRule {
					addUniq(&option.GateRefs, token)
				} else if entity.field(token).Path != "" {
					addUniq(&option.RequiredFields, token)
				}
			}
		}
		for _, eff := range action.Effects {
			if path, ok := strings.CutPrefix(eff.Target, entity.Key+"."); ok && path != "" && !strings.Contains(path, ".") {
				addUniq(&option.RequiredFields, path)
				addUniq(&option.TouchedFields, path)
			}
		}
		for _, tr := range action.StateTransitions {
			if tr.ObjectType == entity.Key && tr.Property != "" {
				addUniq(&option.RequiredFields, tr.Property)
				addUniq(&option.TouchedFields, tr.Property)
			}
		}
		entity.AvailableActions = append(entity.AvailableActions, option)
	}
}

func (view *View) defaults(sample bool) {
	source := "instances"
	if sample {
		source = "sample"
	}
	view.Source = cmp.Or(view.Source, source)
	overview := func(fields []string) []Perspective {
		return []Perspective{{ID: "overview", Name: "概览", FactLens: "current", Fields: fields, Links: []LinkSection{}}}
	}
	if len(view.Perspectives) == 0 {
		view.Perspectives = overview(view.Fields)
	}
	if view.PublishedRevision > 0 {
		view.PublishedSource = cmp.Or(view.PublishedSource, source)
		if len(view.PublishedPerspectives) == 0 {
			view.PublishedPerspectives = overview(view.PublishedFields)
		}
	}
}
func (view *View) publish() {
	view.PublishedRevision, view.PublishedFields, view.PublishedName = view.Revision, view.Fields, view.Name
	view.PublishedSource, view.PublishedQueue, view.PublishedPerspectives, view.PublishedChecks, view.PublishedActions = view.Source, view.Queue, view.Perspectives, view.Checks, view.Actions
}
func (catalog *Catalog) entity(key string) Entity {
	for _, entity := range catalog.Entities {
		if entity.Key == key {
			return entity
		}
	}
	return Entity{}
}
func (entity Entity) field(path string) Field {
	for _, field := range entity.Fields {
		if field.Path == path {
			return field
		}
	}
	return Field{}
}
func (entity Entity) supports(link LinkSection) bool {
	return slices.ContainsFunc(entity.Relations, func(option EntityRelationOption) bool {
		return option.Relation == link.Relation && option.TargetEntity == link.TargetEntity && option.Direction == link.Direction
	})
}
func (view View) links() []LinkSection {
	var links []LinkSection
	for _, perspective := range view.Perspectives {
		links = append(links, perspective.Links...)
	}
	return links
}
func (catalog *Catalog) normalize(view *View) error {
	if len(view.Perspectives) == 0 {
		if err := catalog.validate(*view); err != nil {
			return err
		}
	}
	view.defaults(catalog.sample)
	if view.Source != "instances" && !(view.Source == "sample" && catalog.sample) {
		return fmt.Errorf("%w：不支持的数据来源 %s", ErrInvalid, view.Source)
	}
	if len(view.Perspectives) > 6 {
		return fmt.Errorf("%w：最多 6 个视角", ErrInvalid)
	}
	view.Fields = []string{}
	include := func(paths []string) error {
		seen := map[string]bool{}
		for _, path := range paths {
			if seen[path] {
				return fmt.Errorf("%w：重复字段 %s", ErrInvalid, path)
			}
			seen[path] = true
			if !slices.Contains(view.Fields, path) {
				view.Fields = append(view.Fields, path)
			}
		}
		return nil
	}
	if queue := view.Queue; queue != nil {
		if queue.Columns == nil {
			queue.Columns = []string{}
		}
		if err := include(queue.Columns); err != nil {
			return err
		}
		if queue.SortDir != "" && queue.SortDir != "asc" && queue.SortDir != "desc" {
			return fmt.Errorf("%w：无效排序方向", ErrInvalid)
		}
	}
	entity := catalog.entity(view.Entity)
	perspectives, sections := map[string]bool{}, map[string]bool{}
	for index := range view.Perspectives {
		perspective := &view.Perspectives[index]
		if !validID.MatchString(perspective.ID) || perspectives[perspective.ID] || strings.TrimSpace(perspective.Name) == "" || len(perspective.Links) > 4 {
			return fmt.Errorf("%w：视角 %s 无效或关联超过 4 个", ErrInvalid, perspective.ID)
		}
		perspectives[perspective.ID] = true
		perspective.FactLens = cmp.Or(perspective.FactLens, "current")
		if perspective.Fields == nil {
			perspective.Fields = []string{}
		}
		if err := include(perspective.Fields); err != nil {
			return err
		}
		for pos := range perspective.Links {
			link := &perspective.Links[pos]
			link.Aggregate = cmp.Or(link.Aggregate, "none")
			if !validID.MatchString(link.ID) || sections[link.ID] || strings.TrimSpace(link.Label) == "" || !entity.supports(*link) || link.Aggregate != "none" || len(link.Fields) < 1 || len(link.Fields) > 32 {
				return fmt.Errorf("%w：关联分区 %s 无效，请核对关系、方向、目标与字段", ErrInvalid, link.ID)
			}
			sections[link.ID] = true
			target := catalog.entity(link.TargetEntity)
			for offset, path := range link.Fields {
				if target.field(path).Path == "" || slices.Contains(link.Fields[:offset], path) {
					return fmt.Errorf("%w：关联字段 %s.%s 不存在或重复", ErrInvalid, link.ID, path)
				}
			}
		}
	}
	if queue := view.Queue; queue != nil {
		for _, path := range append(slices.Clone(queue.Controls), queue.SortField) {
			if path != "" && !slices.Contains(view.Fields, path) {
				return fmt.Errorf("%w：筛选或排序字段 %s 不可见", ErrInvalid, path)
			}
		}
	}
	return nil
}

func (view View) includes(ref string) bool {
	if path, ok := strings.CutPrefix(ref, "$primary."); ok {
		return slices.Contains(view.Fields, path)
	}
	if value, ok := strings.CutPrefix(ref, "$link."); ok {
		id, path, _ := strings.Cut(value, ".")
		for _, link := range view.links() {
			if link.ID == id {
				return slices.Contains(link.Fields, path)
			}
		}
	}
	return false
}
func (catalog *Catalog) compile(view View, model *schema.OntologyModel) error {
	entity := catalog.entity(view.Entity)
	missing := []string{}
	seen := map[string]bool{}
	for index, check := range view.Checks {
		if !validID.MatchString(check.ID) || seen[check.ID] || strings.TrimSpace(check.Label) == "" {
			return fmt.Errorf("%w：无效体检项 %s", ErrInvalid, check.ID)
		}
		seen[check.ID] = true
		option, ok := entity.check(check.Kind, check.Ref)
		if !ok {
			return fmt.Errorf("%w：体检项未激活或不适用 %s", ErrInvalid, check.Ref)
		}
		bindings := check.bindings(option)
		if check.Kind == "builtin" && len(check.Inputs) == 0 {
			for _, name := range option.Inputs {
				if entity.field(name).Path != "" {
					continue
				}
				for _, link := range view.links() {
					if !slices.Contains(link.Fields, name) {
						continue
					}
					if strings.HasPrefix(bindings[name], "$link.") {
						return fmt.Errorf("%w：请为 %s 指定唯一关联分区", ErrInvalid, name)
					}
					bindings[name] = "$link." + link.ID + "." + name
				}
			}
			view.Checks[index].Inputs = bindings
		}
		for _, name := range option.Inputs {
			if bindings[name] == "" {
				missing = append(missing, name)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(bindings)) {
			if !slices.Contains(option.Inputs, name) || !view.includes(bindings[name]) {
				missing = append(missing, bindings[name])
			}
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w：体检依赖字段未发布：%s", ErrInvalid, strings.Join(missing, "、"))
	}
	for index, id := range view.Actions {
		if view.Source != "instances" || slices.Contains(view.Actions[:index], id) {
			return fmt.Errorf("%w：行动仅支持实例视图且不可重复", ErrInvalid)
		}
		if _, err := entity.action(model, view, id); err != nil {
			return err
		}
	}
	return nil
}

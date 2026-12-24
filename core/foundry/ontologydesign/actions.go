package ontologydesign

import (
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type ActionParameter struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Source   string `json:"source,omitempty"`
}

type ActionEffect struct {
	EffectType string `json:"effect_type"`
	Target     string `json:"target"`
	Expression string `json:"expression,omitempty"`
}

type ActionStateTransition struct {
	ObjectType string `json:"object_type"`
	Property   string `json:"property"`
	From       string `json:"from"`
	To         string `json:"to"`
}

type Action struct {
	Key               string                  `json:"key"`
	Label             string                  `json:"label"`
	Description       string                  `json:"description"`
	TargetEntity      string                  `json:"target_entity"`
	SkillID           string                  `json:"skill_id,omitempty"`
	RequiresApproval  bool                    `json:"requires_approval"`
	AllowedActorKinds []string                `json:"allowed_actor_kinds,omitempty"`
	Parameters        []ActionParameter       `json:"parameters"`
	Preconditions     []string                `json:"preconditions"`
	Effects           []ActionEffect          `json:"effects"`
	StateTransitions  []ActionStateTransition `json:"state_transitions"`
	References        []string                `json:"references"`
	Changed           bool                    `json:"changed"`
}

func nonNilActions(list []schema.ActionDef) []schema.ActionDef {
	if list == nil {
		return []schema.ActionDef{}
	}
	return list
}

func findAction(m *schema.OntologyModel, key string) int {
	for i, a := range m.Actions {
		if a.ID == key {
			return i
		}
	}
	return -1
}

func actionUsers(m *schema.OntologyModel) map[string][]string {
	out := map[string][]string{}
	add := func(actionID, ref string) {
		if actionID == "" || ref == "" {
			return
		}
		if !slices.Contains(out[actionID], ref) {
			out[actionID] = append(out[actionID], ref)
		}
	}
	for _, j := range m.Journeys {
		label := "业务旅程 " + nonempty(j.Alias, nonempty(j.Name, j.ID))
		if j.ActionContract != nil {
			for _, ref := range j.ActionContract.AllowedActionRefs {
				add(ref, label)
			}
			for _, sc := range j.ActionContract.StageConstraints {
				for _, ref := range sc.ActionRefs {
					add(ref, label)
				}
			}
		}
		for _, st := range j.Stages {
			for _, ref := range st.ActionRefs {
				add(ref, label)
			}
		}
	}
	for _, o := range m.Orchestrations {
		for _, step := range o.Pipeline {
			add(step.Block, "编排 "+o.ID)
		}
	}
	for _, w := range m.Workflows {
		for _, step := range w.Steps {
			add(step.Action, "工作流 "+w.ID)
		}
	}
	for _, res := range m.BusinessResources {
		for _, ref := range res.ActionRefs {
			add(ref, "业务资源 "+res.ID)
		}
	}
	for _, cap := range m.LegacyScenarioPolicies {
		for _, ac := range cap.Actions {
			add(ac.Action, "场景策略 "+cap.ID)
		}
	}
	for _, list := range out {
		slices.Sort(list)
	}
	return out
}

func (d *draft) describeActions(doc *Document) {
	doc.Actions = []Action{}
	doc.RemovedActions = []string{}
	origByKey := map[string]schema.ActionDef{}
	for _, a := range d.published.Actions {
		if a.ID != "" {
			origByKey[a.ID] = a
		}
	}
	curKeys := map[string]bool{}
	for _, a := range d.model.Actions {
		if a.ID != "" {
			curKeys[a.ID] = true
		}
	}
	for key := range origByKey {
		if !curKeys[key] {
			doc.RemovedActions = append(doc.RemovedActions, key)
		}
	}
	slices.Sort(doc.RemovedActions)
	doc.Dirty = doc.Dirty || len(doc.RemovedActions) > 0

	refs := actionUsers(d.model)
	for _, def := range d.model.Actions {
		if def.ID == "" {
			continue
		}
		orig, exists := origByKey[def.ID]
		label := nonempty(def.Alias, nonempty(def.Name, def.ID))
		item := Action{
			Key:               def.ID,
			Label:             label,
			Description:       def.Description,
			TargetEntity:      def.TargetEntity,
			SkillID:           def.SkillRef.SkillID,
			RequiresApproval:  def.Governance.RequiresApproval,
			AllowedActorKinds: append([]string{}, def.Governance.AllowedActorKinds...),
			Parameters:        []ActionParameter{},
			Preconditions:     append([]string{}, def.Preconditions...),
			Effects:           []ActionEffect{},
			StateTransitions:  []ActionStateTransition{},
			References:        append([]string{}, refs[def.ID]...),
			Changed:           !exists || !sameDefinition(orig, def),
		}
		if item.Preconditions == nil {
			item.Preconditions = []string{}
		}
		doc.Dirty = doc.Dirty || item.Changed
		for _, p := range def.Parameters {
			item.Parameters = append(item.Parameters, ActionParameter{
				Name:     p.Name,
				Type:     p.Type,
				Required: p.Required,
				Source:   p.Source,
			})
		}
		for _, ef := range def.Effects {
			item.Effects = append(item.Effects, ActionEffect{
				EffectType: ef.EffectType,
				Target:     ef.Target,
				Expression: ef.Expression,
			})
		}
		for _, st := range def.StateTransitions {
			item.StateTransitions = append(item.StateTransitions, ActionStateTransition{
				ObjectType: st.ObjectType,
				Property:   st.Property,
				From:       st.From,
				To:         st.To,
			})
		}
		doc.Actions = append(doc.Actions, item)
	}
	sort.Slice(doc.Actions, func(i, j int) bool { return doc.Actions[i].Key < doc.Actions[j].Key })
}

func validateQualifiedPropertyRef(m *schema.OntologyModel, defaultEntity, raw string) (string, string, string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "", "", invalid("属性引用不能为空")
	}
	entKey, propKey := defaultEntity, trimmed
	if dot := strings.IndexByte(trimmed, '.'); dot > 0 {
		entKey, propKey = strings.TrimSpace(trimmed[:dot]), strings.TrimSpace(trimmed[dot+1:])
	}
	et, ok := m.EntityTypes[entKey]
	if !ok {
		return "", "", "", invalid("属性引用所属对象 %q 不存在", entKey)
	}
	if _, ok := et.Properties[propKey]; !ok {
		return "", "", "", invalid("对象 %s 中不存在属性 %q", entKey, propKey)
	}
	return entKey, propKey, entKey + "." + propKey, nil
}

func changeAction(m *schema.OntologyModel, c Change) error {
	idx := findAction(m, c.Key)
	if err := checkExistence(c, idx >= 0); err != nil {
		return err
	}
	if c.Action == "delete" {
		users := actionUsers(m)[c.Key]
		if len(users) > 0 {
			return invalid("行动类型 %s 仍被 %s 引用，请先解除绑定", c.Key, users[0])
		}
		m.Actions = slices.Delete(m.Actions, idx, idx+1)
		return nil
	}
	targetEntity := strings.TrimSpace(c.TargetEntity)
	if targetEntity == "" || !m.IsEntityOrInterface(targetEntity) {
		return invalid("请选择已声明的目标对象或接口，未找到 %q", targetEntity)
	}

	var prev schema.ActionDef
	if idx >= 0 {
		prev = m.Actions[idx]
	}

	seenParams := map[string]bool{}
	params := make([]schema.ActionParamDef, 0, len(c.Parameters))
	reads := []string{}
	addRead := func(ref string) {
		if ref != "" && !slices.Contains(reads, ref) {
			reads = append(reads, ref)
		}
	}
	for _, r := range prev.SkillRef.Reads {
		addRead(r)
	}

	for _, p := range c.Parameters {
		name := strings.TrimSpace(p.Name)
		if !identifier.MatchString(name) {
			return invalid("动作入参标识 %q 无效", name)
		}
		if seenParams[name] {
			return invalid("动作入参标识 %q 重复", name)
		}
		seenParams[name] = true
		typ := strings.TrimSpace(p.Type)
		if !schema.ValidPropertyType(typ) || schema.IsStructTypeRef(typ) || typ == "asset_set" {
			return invalid("动作入参 %s 的类型 %q 不受支持", name, typ)
		}
		src := strings.TrimSpace(p.Source)
		if src != "" && strings.Contains(src, ".") {
			_, _, qualified, err := validateQualifiedPropertyRef(m, targetEntity, src)
			if err != nil {
				return err
			}
			src = qualified
			addRead(qualified)
		}
		params = append(params, schema.ActionParamDef{
			Name:     name,
			Type:     typ,
			Required: p.Required,
			Source:   src,
		})
	}

	preconditions := []string{}
	for _, cond := range c.Preconditions {
		trimmed := strings.TrimSpace(cond)
		if trimmed == "" {
			continue
		}
		if strings.ContainsRune(trimmed, 0) || utf8.RuneCountInString(trimmed) > 1024 {
			return invalid("前置条件过长或包含非法字符")
		}
		preconditions = append(preconditions, trimmed)
	}

	writes := []string{}
	addWrite := func(ref string) {
		if ref != "" && !slices.Contains(writes, ref) {
			writes = append(writes, ref)
		}
	}

	effects := make([]schema.ActionEffectDef, 0, len(c.Effects))
	for _, ef := range c.Effects {
		efType := strings.TrimSpace(ef.EffectType)
		target := strings.TrimSpace(ef.Target)
		expr := strings.TrimSpace(ef.Expression)
		if strings.ContainsRune(expr, 0) || utf8.RuneCountInString(expr) > 2048 {
			return invalid("动作写回表达式过长或包含非法字符")
		}
		switch efType {
		case "update_property":
			entKey, propKey, qualified, err := validateQualifiedPropertyRef(m, targetEntity, target)
			if err != nil {
				return err
			}
			if slices.Contains(m.EntityTypes[entKey].IdentityFields, propKey) {
				return invalid("不能将主键属性 %s.%s 设为动作写回目标", entKey, propKey)
			}
			target = qualified
			addWrite(qualified)
		case "create_object", "delete_object":
			if target == "" {
				target = targetEntity
			}
			if !m.IsEntityOrInterface(target) {
				return invalid("动作变更目标对象 %q 不存在", target)
			}
		case "link_objects":
			if idxRel, _ := findRelation(m, target); idxRel < 0 && !m.IsEntityOrInterface(target) {
				return invalid("建立关联目标 %q 须为已声明的关系或对象类型", target)
			}
		default:
			return invalid("不支持的动作变更类型 %q", efType)
		}
		effects = append(effects, schema.ActionEffectDef{
			EffectType: efType,
			Target:     target,
			Expression: expr,
		})
	}

	transitions := make([]schema.ActionStateTransitionDef, 0, len(c.StateTransitions))
	for _, st := range c.StateTransitions {
		obj := strings.TrimSpace(st.ObjectType)
		if obj == "" {
			obj = targetEntity
		}
		prop := strings.TrimSpace(st.Property)
		from := strings.TrimSpace(st.From)
		to := strings.TrimSpace(st.To)
		if from == "" || from == "*" || to == "*" {
			return invalid("请逐条指定明确的起始状态和目标状态，不支持通配符")
		}
		if to == "" {
			return invalid("状态流转必须指定目标状态（To）")
		}
		if !validText(from, to) {
			return invalid("状态流转值包含非法字符")
		}
		_, _, qualified, err := validateQualifiedPropertyRef(m, obj, obj+"."+prop)
		if err != nil {
			return err
		}
		addWrite(qualified)
		transitions = append(transitions, schema.ActionStateTransitionDef{
			ObjectType: obj,
			Property:   prop,
			From:       from,
			To:         to,
		})
	}

	requiresApproval := prev.Governance.RequiresApproval
	if c.RequiresApproval != nil {
		requiresApproval = *c.RequiresApproval
	} else if idx < 0 {
		requiresApproval = m.Governance != nil && m.Governance.RiskTier == schema.RiskTierHighRiskDecision
	}

	actors := prev.Governance.AllowedActorKinds
	if c.AllowedActorKinds != nil {
		actors = []string{}
		for _, raw := range c.AllowedActorKinds {
			k := strings.TrimSpace(raw)
			if k == "" {
				continue
			}
			if !schema.ValidActorKind(k) {
				return invalid("执行主体类型 %q 无效", k)
			}
			if !slices.Contains(actors, k) {
				actors = append(actors, k)
			}
		}
	}
	if len(actors) == 0 {
		actors = []string{schema.ActorKindHuman}
	}
	isHighRisk := m.Governance != nil && m.Governance.RiskTier == schema.RiskTierHighRiskDecision
	if isHighRisk && !requiresApproval && slices.Contains(actors, schema.ActorKindAgent) {
		return invalid("当前本体处于高风险决策域（L3），允许 AI Agent 执行的行动必须开启人工审批")
	}

	skillID := strings.TrimSpace(c.SkillID)
	if skillID == "" {
		skillID = prev.SkillRef.SkillID
	}
	if skillID == "" {
		skillID = "action." + c.Key
	}
	if !validText(skillID, "") {
		return invalid("技能标识格式无效")
	}
	runtimeOwner := prev.SkillRef.RuntimeOwner
	if runtimeOwner == "" {
		runtimeOwner = "cognitive"
	}

	next := prev
	next.ID = c.Key
	next.Name = c.Label
	next.Alias = c.Label
	next.Description = c.Description
	next.TargetEntity = targetEntity
	next.Parameters = params
	next.Preconditions = preconditions
	next.Effects = effects
	next.StateTransitions = transitions
	if err := next.ValidateStateChanges(); err != nil {
		return invalid("%s", err)
	}
	next.SkillRef = schema.SkillRefDef{
		SkillID:      skillID,
		RuntimeOwner: runtimeOwner,
		Reads:        reads,
		Writes:       writes,
		ClosesGaps:   prev.SkillRef.ClosesGaps,
	}
	next.Governance = schema.ActionGovernance{
		RequiresApproval:  requiresApproval,
		AuditLevel:        prev.Governance.AuditLevel,
		AllowedActorKinds: actors,
	}

	if idx < 0 {
		m.Actions = append(m.Actions, next)
	} else {
		m.Actions[idx] = next
	}
	return nil
}

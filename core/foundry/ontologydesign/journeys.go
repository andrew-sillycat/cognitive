package ontologydesign

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type JourneyStage struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	ActionRefs  []string `json:"action_refs"`
	NextStages  []string `json:"next_stages,omitempty"`
}

type Journey struct {
	JourneyContract   json.RawMessage `json:"journey_contract"`
	Key               string          `json:"key"`
	Label             string          `json:"label"`
	Description       string          `json:"description"`
	TrackedObjectType string          `json:"tracked_object_type"`
	SubjectType       string          `json:"subject_type,omitempty"`
	Objective         string          `json:"objective"`
	Reads             []string        `json:"reads"`
	ApprovalRequired  bool            `json:"approval_required"`
	SuccessField      string          `json:"success_field,omitempty"`
	SuccessValue      string          `json:"success_value,omitempty"`
	Stages            []JourneyStage  `json:"stages"`
	Changed           bool            `json:"changed"`
}

func nonNilJourneys(list []schema.JourneyDef) []schema.JourneyDef {
	if list == nil {
		return []schema.JourneyDef{}
	}
	return list
}

func findJourney(m *schema.OntologyModel, key string) int {
	for i, j := range m.Journeys {
		if j.ID == key {
			return i
		}
	}
	return -1
}

func (d *draft) describeJourneys(doc *Document) {
	doc.Journeys = []Journey{}
	doc.RemovedJourneys = []string{}
	origByKey := map[string]schema.JourneyDef{}
	for _, j := range d.published.Journeys {
		if j.ID != "" {
			origByKey[j.ID] = j
		}
	}
	curKeys := map[string]bool{}
	for _, j := range d.model.Journeys {
		if j.ID != "" {
			curKeys[j.ID] = true
		}
	}
	for key := range origByKey {
		if !curKeys[key] {
			doc.RemovedJourneys = append(doc.RemovedJourneys, key)
		}
	}
	slices.Sort(doc.RemovedJourneys)
	doc.Dirty = doc.Dirty || len(doc.RemovedJourneys) > 0

	for _, def := range d.model.Journeys {
		if def.ID == "" {
			continue
		}
		orig, exists := origByKey[def.ID]
		tracked := def.TrackedObjectType
		if tracked == "" {
			tracked = def.BoundObjectType
		}
		reads := []string{}
		if def.ContextContract != nil && len(def.ContextContract.Reads) > 0 {
			reads = append(reads, def.ContextContract.Reads...)
		}
		approval := def.ActionContract != nil && def.ActionContract.ApprovalRequired
		successField, successValue := "", ""
		if len(def.SuccessCriteria) > 0 {
			successField = def.SuccessCriteria[0].Field
			if def.SuccessCriteria[0].Value != nil {
				successValue = fmt.Sprint(def.SuccessCriteria[0].Value)
			}
		}
		contract, _ := json.Marshal(def)
		item := Journey{
			JourneyContract:   contract,
			Key:               def.ID,
			Label:             nonempty(def.Alias, nonempty(def.Name, def.ID)),
			Description:       def.Description,
			TrackedObjectType: tracked,
			SubjectType:       def.SubjectType,
			Objective:         def.Objective,
			Reads:             reads,
			ApprovalRequired:  approval,
			SuccessField:      successField,
			SuccessValue:      successValue,
			Stages:            []JourneyStage{},
			Changed:           !exists || !sameDefinition(orig, def),
		}
		doc.Dirty = doc.Dirty || item.Changed
		for _, st := range def.GoalStages {
			item.Stages = append(item.Stages, JourneyStage{ID: st.ID, Name: nonempty(st.Name, st.ID), Description: st.Description, NextStages: st.NextStages, ActionRefs: []string{}})
		}
		for _, st := range def.Stages {
			nexts := append([]string{}, st.NextStages...)
			for _, tr := range st.Transitions {
				if tr.NextStage != "" && !slices.Contains(nexts, tr.NextStage) {
					nexts = append(nexts, tr.NextStage)
				}
			}
			actions := append([]string{}, st.ActionRefs...)
			if actions == nil {
				actions = []string{}
			}
			item.Stages = append(item.Stages, JourneyStage{
				ID:          st.ID,
				Name:        nonempty(st.Name, st.ID),
				Description: st.Description,
				ActionRefs:  actions,
				NextStages:  nexts,
			})
		}
		doc.Journeys = append(doc.Journeys, item)
	}
	sort.Slice(doc.Journeys, func(i, j int) bool { return doc.Journeys[i].Key < doc.Journeys[j].Key })
}

func changeJourney(m *schema.OntologyModel, c Change) error {
	idx := findJourney(m, c.Key)
	if err := checkExistence(c, idx >= 0); err != nil {
		return err
	}
	if c.Action == "delete" {
		m.Journeys = slices.Delete(m.Journeys, idx, idx+1)
		return nil
	}

	if def := c.JourneyContract; def != nil {
		if def.ID != c.Key || strings.TrimSpace(def.Objective) == "" || !validText(def.Name, def.Objective) || len(def.Stages)+len(def.GoalStages) == 0 {
			return invalid("完整旅程契约需要一致的标识、目标与阶段")
		}
		next := *def
		if next.GuardContract != nil {
			guard := *next.GuardContract
			guard.FailClosed = true
			next.GuardContract = &guard
		}
		if idx < 0 {
			m.Journeys = append(m.Journeys, next)
		} else {
			m.Journeys[idx] = next
		}
		return nil
	}
	if idx >= 0 {
		j := m.Journeys[idx]
		advanced := len(j.GoalStages) > 0 || j.Outcome != nil || len(j.ContextBindings) > 0 || j.GuardContract != nil || len(j.SuccessCriteria) > 1
		for _, st := range j.Stages {
			advanced = advanced || st.WaitFor != nil || len(st.GuardRefs)+len(st.EventRefs)+len(st.CompletionCriteria)+len(st.Conditions) > 0
			for _, tr := range st.Transitions {
				advanced = advanced || tr.EventRef != "" || tr.Condition != "" || len(tr.GuardRefs)+len(tr.EvidenceRefs) > 0
			}
		}
		if advanced {
			return invalid("此旅程含高级契约，请通过 journey_contract 提交完整定义，简化编辑不能覆盖")
		}
	}
	tracked := strings.TrimSpace(c.TrackedObjectType)
	if tracked == "" {
		return invalid("请选择业务旅程跟踪的核心对象类型")
	}
	trackedEntity, ok := m.EntityTypes[tracked]
	if !ok && !schema.IsReservedOperationalTypeName(tracked) {
		return invalid("跟踪对象类型 %q 不存在", tracked)
	}

	subject := strings.TrimSpace(c.SubjectType)
	if subject != "" {
		if _, ok := m.EntityTypes[subject]; !ok {
			return invalid("主体对象类型 %q 不存在", subject)
		}
	}

	objective := strings.TrimSpace(c.Objective)
	if objective == "" {
		objective = c.Description
	}
	if objective == "" {
		return invalid("请填写业务旅程目标（Objective）")
	}
	if !validText("", objective) {
		return invalid("业务旅程目标过长或包含非法字符")
	}

	if len(c.Stages) == 0 {
		return invalid("业务旅程至少需要配置一个阶段")
	}

	actionSet := map[string]bool{}
	for _, a := range m.Actions {
		if a.ID != "" {
			actionSet[a.ID] = true
		}
	}

	stageIDs := map[string]bool{}
	for _, st := range c.Stages {
		sid := strings.TrimSpace(st.ID)
		sname := strings.TrimSpace(st.Name)
		if !identifier.MatchString(sid) {
			return invalid("阶段标识 %q 无效", sid)
		}
		if sname == "" || !validText(sname, st.Description) {
			return invalid("请检查阶段 %s 的名称与说明", sid)
		}
		if stageIDs[sid] {
			return invalid("阶段标识 %q 重复", sid)
		}
		stageIDs[sid] = true
	}

	var prev schema.JourneyDef
	prevStages := map[string]schema.JourneyStageDef{}
	if idx >= 0 {
		prev = m.Journeys[idx]
		for _, pst := range prev.Stages {
			prevStages[pst.ID] = pst
		}
	}

	allowedActions := []string{}
	constraints := []schema.StageActionConstraint{}
	stages := make([]schema.JourneyStageDef, 0, len(c.Stages))
	for _, st := range c.Stages {
		sid := strings.TrimSpace(st.ID)
		prevStage := prevStages[sid]

		stageActions := []string{}
		for _, rawAct := range st.ActionRefs {
			aid := strings.TrimSpace(rawAct)
			if aid == "" {
				continue
			}
			if !actionSet[aid] {
				return invalid("阶段「%s」引用的行动类型 %q 尚未声明", strings.TrimSpace(st.Name), aid)
			}
			if !slices.Contains(stageActions, aid) {
				stageActions = append(stageActions, aid)
			}
			if !slices.Contains(allowedActions, aid) {
				allowedActions = append(allowedActions, aid)
			}
		}

		nextStages := []string{}
		transitions := []schema.JourneyTransition{}
		for _, rawNext := range st.NextStages {
			nid := strings.TrimSpace(rawNext)
			if nid == "" {
				continue
			}
			if !stageIDs[nid] {
				return invalid("阶段「%s」指向的下一阶段 %q 不存在", strings.TrimSpace(st.Name), nid)
			}
			if nid == sid {
				return invalid("阶段「%s」不能直接自环指向自身", strings.TrimSpace(st.Name))
			}
			if !slices.Contains(nextStages, nid) {
				nextStages = append(nextStages, nid)
				transitions = append(transitions, schema.JourneyTransition{NextStage: nid})
			}
		}

		if len(stageActions) > 0 {
			constraints = append(constraints, schema.StageActionConstraint{
				Stage:      sid,
				ActionRefs: stageActions,
			})
		}

		built := prevStage
		built.ID = sid
		built.Name = strings.TrimSpace(st.Name)
		built.Description = strings.TrimSpace(st.Description)
		built.ActionRefs = stageActions
		built.NextStages = nextStages
		built.Transitions = transitions
		stages = append(stages, built)
	}

	reads := []string{}
	for _, rawRead := range c.Reads {
		if strings.TrimSpace(rawRead) == "" {
			continue
		}
		_, _, qualified, err := validateQualifiedPropertyRef(m, tracked, rawRead)
		if err != nil {
			return err
		}
		if !slices.Contains(reads, qualified) {
			reads = append(reads, qualified)
		}
	}

	criteria := prev.SuccessCriteria
	sField := strings.TrimSpace(c.SuccessField)
	sVal := strings.TrimSpace(c.SuccessValue)
	if sField != "" {
		if _, ok := trackedEntity.Properties[sField]; !ok {
			return invalid("完成判据字段 %q 不属于跟踪对象 %s", sField, tracked)
		}
		if !validText(sVal, "") {
			return invalid("完成判据期望值包含非法字符")
		}
		desc := fmt.Sprintf("%s.%s 达到 %s", tracked, sField, nonempty(sVal, "非空"))
		op := "eq"
		var val any = sVal
		if sVal == "" {
			op = "not_null"
			val = nil
		}
		criteria = []schema.SuccessCriterion{{
			Description: desc,
			Field:       sField,
			Operator:    op,
			Value:       val,
		}}
	} else if c.Action == "update" && c.SuccessField == "" {
		criteria = nil
	}

	approvalReq := prev.ActionContract != nil && prev.ActionContract.ApprovalRequired
	if c.RequiresApproval != nil {
		approvalReq = *c.RequiresApproval
	}

	next := prev
	next.ID = c.Key
	next.Name = c.Label
	next.Alias = c.Label
	next.Description = c.Description
	next.TrackedObjectType = tracked
	next.BoundObjectType = tracked
	next.SubjectType = subject
	next.Objective = objective
	next.Stages = stages
	next.SuccessCriteria = criteria

	if next.ContextContract == nil {
		if len(reads) > 0 {
			next.ContextContract = &schema.JourneyContextContract{Reads: reads}
		}
	} else {
		copied := *next.ContextContract
		copied.Reads = reads
		next.ContextContract = &copied
	}

	var prevActionContract schema.JourneyActionContract
	if next.ActionContract != nil {
		prevActionContract = *next.ActionContract
	}
	prevActionContract.AllowedActionRefs = allowedActions
	prevActionContract.StageConstraints = constraints
	prevActionContract.ApprovalRequired = approvalReq
	next.ActionContract = &prevActionContract

	if idx < 0 {
		m.Journeys = append(m.Journeys, next)
	} else {
		m.Journeys[idx] = next
	}
	return nil
}

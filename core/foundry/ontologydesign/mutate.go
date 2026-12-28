package ontologydesign

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,127}$`)

func invalid(msg string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(msg, args...))
}

func validText(label, description string) bool {
	return !strings.ContainsRune(label+description, 0) && utf8.RuneCountInString(label) <= 256 && utf8.RuneCountInString(description) <= 8192
}

func checkPropertyType(m *schema.OntologyModel, typ, ref string) error {
	if !schema.ValidPropertyType(typ) || typ == "asset_set" {
		return invalid("不支持此属性类型 %q 或需补充专用结构定义", typ)
	}
	return checkStructRef(m, typ, ref)
}

func (s *Service) apply(ctx context.Context, d *draft, c Change) error {
	m := d.model
	if c.Action != "create" && c.Action != "update" && c.Action != "delete" {
		return invalid("不支持的操作 %q", c.Action)
	}
	c.Key = strings.TrimSpace(c.Key)
	c.Owner = strings.TrimSpace(c.Owner)
	c.Label = strings.TrimSpace(c.Label)
	c.Description = strings.TrimSpace(c.Description)
	if c.Key == "" || c.Action == "create" && !identifier.MatchString(c.Key) {
		return invalid("标识须由字母、数字或下划线组成，不能以数字开头，最多 128 个字符")
	}
	if !validText(c.Label, c.Description) {
		return invalid("名称或说明过长，或包含非法字符")
	}
	if c.Kind != "log_object_type" && c.LogObjectType != nil {
		return invalid("仅日志对象类型允许声明捕获契约")
	}
	if c.Action == "create" && c.Label == "" && c.Kind != "entity_interface" && c.Kind != "log_object_type" {
		return invalid("名称不能为空")
	}
	if (c.Kind != "entity" || c.Action != "create") && (c.Properties != nil || c.PrimaryDisplay != "" || c.DataSource != "") {
		return invalid("仅新建对象时允许批量指定属性、显示标题和数据来源")
	}
	if c.Kind != "interface" && c.SharedProperties != nil {
		return invalid("仅接口定义允许声明共享属性")
	}
	if c.Kind != "entity_interface" && c.PropertyBindings != nil {
		return invalid("仅对象接口实现允许指定共享属性绑定")
	}
	if c.Kind != "action" && (c.TargetEntity != "" || c.SkillID != "" || c.Parameters != nil || c.Preconditions != nil || c.Effects != nil || c.StateTransitions != nil || c.AllowedActorKinds != nil) {
		return invalid("仅行动类型允许指定目标对象、参数、前置条件与写回效果")
	}
	if c.Kind != "journey" && (c.JourneyContract != nil || c.TrackedObjectType != "" || c.SubjectType != "" || c.Objective != "" || c.Reads != nil || c.Stages != nil || c.SuccessField != "" || c.SuccessValue != "") {
		return invalid("仅智能体旅程允许指定跟踪对象、业务目标与阶段定义")
	}
	if c.Kind != "blueprint" && c.Blueprint != nil {
		return invalid("仅业务蓝图允许提交蓝图结构定义")
	}
	if c.RequiresApproval != nil && c.Kind != "action" && c.Kind != "journey" {
		return invalid("仅行动类型或业务旅程允许指定审批门禁")
	}
	if c.Kind != "relation" && c.Kind != "relation_source" {
		if c.AdjudicationMode != nil || c.Direction != nil || c.Mapping != nil || c.Timeline != nil || c.IdentityProps != nil || c.RelationProperties != nil ||
			c.ForwardAPI != nil || c.ReverseAPI != nil || c.ForwardLabel != nil || c.ReverseLabel != nil {
			return invalid("仅关系允许指定关系配置")
		}
		c.Label = nonempty(c.Label, c.Key)
	}
	// Some imported packs have pre-existing findings. Do not allow an edit to
	// introduce a new broken reference, or force unrelated repairs in this form.
	old := map[modelcheck.Issue]int{}
	for _, issue := range modelcheck.ValidateModel(m).Issues {
		old[issue]++
	}
	var err error
	switch c.Kind {
	case "log_object_type":
		match := func(v schema.LogObjectTypeDef) bool { return v.ID == c.Key }
		i := slices.IndexFunc(m.LogObjectTypes, match)
		if err := checkExistence(c, i >= 0); err != nil {
			return err
		}
		def := c.LogObjectType
		if c.Action != "delete" && (def == nil || def.ID != c.Key) {
			return invalid("缺少匹配的日志定义")
		}
		if j := slices.IndexFunc(d.published.LogObjectTypes, match); j >= 0 {
			old := d.published.LogObjectTypes[j]
			if c.Action == "delete" || old.Source != def.Source || old.Version == def.Version && !sameDefinition(old, *def) {
				return invalid("不可删除、改绑或原地修改已发布的日志定义")
			}
		}
		switch c.Action {
		case "create":
			m.LogObjectTypes = append(m.LogObjectTypes, *def)
		case "update":
			m.LogObjectTypes[i] = *def
		case "delete":
			m.LogObjectTypes = slices.Delete(m.LogObjectTypes, i, i+1)
		}
	case "graph_template":
		err = d.changeGraphTemplate(c)
	case "entity":
		err = s.changeEntity(ctx, m, c)
	case "property":
		err = s.changeProperty(ctx, m, c)
	case "relation":
		err = d.changeRelation(c)
	case "relation_source":
		err = d.bindSource(c)
	case "struct":
		err = changeStruct(m, c)
	case "interface":
		err = changeInterface(m, c)
	case "entity_interface":
		err = changeEntityInterface(m, c)
	case "action":
		err = changeAction(m, c)
	case "journey":
		err = changeJourney(m, c)
	case "blueprint":
		err = s.changeBlueprint(ctx, d, c)
	default:
		return invalid("不支持的定义种类 %q", c.Kind)
	}
	if err != nil {
		return err
	}
	for _, issue := range modelcheck.ValidateModel(m).Issues {
		if issue.Severity == modelcheck.SeverityError && old[issue] == 0 {
			return invalid("%s · %s", issue.Location, issue.Message)
		}
		old[issue]--
	}
	return nil
}

func checkExistence(c Change, exists bool) error {
	if c.Action == "create" && exists {
		return invalid("标识 %q 已存在", c.Key)
	}
	if c.Action != "create" && !exists {
		return fmt.Errorf("%w: %s", ErrNotFound, c.Key)
	}
	return nil
}

func (s *Service) changeEntity(ctx context.Context, m *schema.OntologyModel, c Change) error {
	e, exists := m.EntityTypes[c.Key]
	if err := checkExistence(c, exists); err != nil {
		return err
	}
	switch c.Action {
	case "delete":
		if dep := dependency(m, c); dep != "" {
			return invalid("对象 %s 仍被 %s 引用", c.Key, dep)
		}
		delete(m.EntityTypes, c.Key)
		return nil
	case "create":
		if _, found := m.InterfaceByName(c.Key); found {
			return invalid("标识与接口 %s 重名", c.Key)
		}
		if !identifier.MatchString(c.PrimaryKey) {
			return invalid("请填写有效的主键字段标识")
		}
		e = schema.EntityTypeDef{IdentityFields: []string{c.PrimaryKey}, LifecycleState: schema.EntityLifecycleExperimental}
		if err := s.initializeProperties(ctx, m, &e, c); err != nil {
			return err
		}
		if m.Governance != nil && m.Governance.RiskTier == schema.RiskTierHighRiskDecision {
			e.ConflictStrategy = schema.ConflictStrategyHumanReview
		}
		if m.EntityTypes == nil {
			m.EntityTypes = make(map[string]schema.EntityTypeDef)
		}
	default:
		if c.PrimaryKey != "" && (len(e.IdentityFields) != 1 || c.PrimaryKey != e.IdentityFields[0]) {
			return invalid("不能通过对象编辑变更主键")
		}
		if c.PrimaryType != "" && (len(e.IdentityFields) != 1 || e.Properties[e.IdentityFields[0]].Type != c.PrimaryType) {
			return invalid("不能通过对象编辑变更主键类型")
		}
	}
	e.Alias = c.Label
	e.Description = c.Description
	m.EntityTypes[c.Key] = e
	return nil
}

func (s *Service) changeProperty(ctx context.Context, m *schema.OntologyModel, c Change) error {
	e, exists := m.EntityTypes[c.Owner]
	if !exists {
		return fmt.Errorf("%w: 对象 %s", ErrNotFound, c.Owner)
	}
	p, exists := e.Properties[c.Key]
	if err := checkExistence(c, exists); err != nil {
		return err
	}
	if !exists && relationAPIInUse(m, c.Owner, c.Key, "") {
		return invalid("属性 %s.%s 与关系 API 重名", c.Owner, c.Key)
	}
	if c.Type == p.Type && c.StructRef == "" && schema.IsStructTypeRef(c.Type) {
		c.StructRef = p.StructRef
	}
	typeChanged := p.Type != c.Type || p.StructRef != c.StructRef
	if slices.Contains(e.IdentityFields, c.Key) && (c.Action == "delete" || typeChanged || p.Required != c.Required) {
		return invalid("不能删除主键、修改主键类型或必填设置")
	}
	if c.Action == "delete" || exists && typeChanged {
		if dep := dependency(m, c); dep != "" {
			return invalid("属性 %s.%s 仍被 %s 引用", c.Owner, c.Key, dep)
		}
	}
	if c.Action == "delete" {
		delete(e.Properties, c.Key)
		return nil
	}
	if !exists || typeChanged {
		if err := checkPropertyType(m, c.Type, c.StructRef); err != nil {
			return err
		}
		if p.StructRef != "" || p.AssetMeta != nil || p.Validation != nil || p.TruthPolicy != nil || p.BindingRef != "" {
			return invalid("此属性包含结构、校验或绑定约束，不能直接修改类型")
		}
	}
	if c.ValueTypeRef != nil || c.ValueTypeVersion != nil {
		return invalid("%s", schema.ErrValueTypeRetired.Error())
	}
	nextTermRef := p.TermRef
	if c.TermRef != nil {
		var termErr error
		nextTermRef, termErr = validateTermRef(*c.TermRef)
		if termErr != nil {
			return termErr
		}
	}
	p.Type = c.Type
	p.StructRef = c.StructRef
	p.TermRef = nextTermRef
	p.ValueTypeRef = ""
	p.ValueTypeVersion = ""
	if p.Required != c.Required && p.Cardinality != schema.CardinalityMany {
		p.Cardinality = schema.CardinalityOptional
		if c.Required {
			p.Cardinality = schema.CardinalityOne
		}
	}
	p.Required = c.Required
	if p.Semantic == nil {
		p.Semantic = &schema.SemanticDef{}
	}
	if p.Semantic.Alias != c.Label || p.Semantic.Description != c.Description {
		p.Semantic.EmbeddingCached = false
	}
	p.Semantic.Alias = c.Label
	p.Semantic.Description = c.Description
	// Keep previously populated compatibility fields in sync.
	if p.DisplayLabel != "" {
		p.DisplayLabel = c.Label
	}
	if p.Description != "" {
		p.Description = c.Description
	}
	if e.Properties == nil {
		e.Properties = make(map[string]schema.PropertyDef)
	}
	e.Properties[c.Key] = p
	m.EntityTypes[c.Owner] = e
	return nil
}

func findRelation(m *schema.OntologyModel, key string) (int, int) {
	index, count := -1, 0
	for i, rel := range m.Relations {
		if rel.Type == key {
			index = i
			count++
		}
	}
	return index, count
}

func (d *draft) changeRelation(c Change) error {
	m := d.model
	index, count := findRelation(m, c.Key)
	if err := checkExistence(c, count > 0); err != nil {
		return err
	}
	prev := schema.RelationDef{Type: c.Key}
	if index >= 0 {
		prev = m.Relations[index]
		if readonly(m, prev, count) {
			return invalid("多态或重名关系请在完整模型包中编辑")
		}
		if c.Action == "delete" {
			if err := d.checkRelationStructure(c); err != nil {
				return err
			}
			m.Relations = slices.Delete(m.Relations, index, index+1)
			return nil
		}
	}
	for _, k := range []string{c.Source, c.Target} {
		if _, ok := m.EntityTypes[k]; !ok {
			return invalid("关系端点对象 %q 不存在", k)
		}
	}
	r := prev
	r.Alias = c.Label
	r.Description = c.Description
	r.SourceEntity = c.Source
	r.TargetEntity = c.Target
	r.Cardinality = c.Cardinality
	if err := d.editRelation(c, prev, &r); err != nil {
		return err
	}
	if index < 0 {
		m.Relations = append(m.Relations, r)
	} else {
		m.Relations[index] = r
	}
	return nil
}

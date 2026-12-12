package pipeline

import (
	"fmt"
	"sort"
	"strings"

	"dintal.io/ontology/schema"
)

const (
	DefinitionAPIVersion = "cognitive.pipeline/v1"
	DefinitionKind       = "PipelineDefinition"
	MaxDefinitionTargets = 16
)

// PortDef 是算子注册契约中的一个类型端口。Type 支持用 | 声明兼容联合类型。
type PortDef struct {
	Name     string `json:"name" yaml:"name"`
	Type     string `json:"type" yaml:"type"`
	Required bool   `json:"required,omitempty" yaml:"required,omitempty"`
	Multiple bool   `json:"multiple,omitempty" yaml:"multiple,omitempty"`
}

// ConfigFieldDef 描述前端可编辑的声明式配置字段；执行凭据只保存资源引用，不进入 Definition。
type ConfigFieldDef struct {
	Key         string   `json:"key" yaml:"key"`
	Label       string   `json:"label" yaml:"label"`
	Type        string   `json:"type" yaml:"type"`
	Required    bool     `json:"required,omitempty" yaml:"required,omitempty"`
	Default     any      `json:"default,omitempty" yaml:"default,omitempty"`
	Options     []string `json:"options,omitempty" yaml:"options,omitempty"`
	Placeholder string   `json:"placeholder,omitempty" yaml:"placeholder,omitempty"`
	Help        string   `json:"help,omitempty" yaml:"help,omitempty"`
}

// OperatorDescriptor 是 Registry 对设计器公开的稳定契约，而不是运行时实现本身。
type OperatorDescriptor struct {
	Ref            string           `json:"ref" yaml:"ref"`
	Name           string           `json:"name" yaml:"name"`
	Kind           string           `json:"kind" yaml:"kind"`
	Category       string           `json:"category" yaml:"category"`
	Description    string           `json:"description" yaml:"description"`
	Implementation string           `json:"implementation" yaml:"implementation"`
	SchemaRef      string           `json:"schema_ref" yaml:"schema_ref"`
	Profiles       []string         `json:"profiles,omitempty" yaml:"profiles,omitempty"`
	Inputs         []PortDef        `json:"inputs" yaml:"inputs,omitempty"`
	Outputs        []PortDef        `json:"outputs" yaml:"outputs,omitempty"`
	ConfigFields   []ConfigFieldDef `json:"config_fields,omitempty" yaml:"config_fields,omitempty"`
}

// OperatorRegistry 只解析已发布的版本化算子契约。
type OperatorRegistry interface {
	List() []OperatorDescriptor
	Resolve(ref string) (OperatorDescriptor, bool)
}

type StaticOperatorRegistry struct {
	byRef map[string]OperatorDescriptor
}

func NewStaticOperatorRegistry(operators []OperatorDescriptor) *StaticOperatorRegistry {
	r := &StaticOperatorRegistry{byRef: make(map[string]OperatorDescriptor, len(operators))}
	for _, operator := range operators {
		if operator.Inputs == nil {
			operator.Inputs = []PortDef{}
		}
		if operator.Outputs == nil {
			operator.Outputs = []PortDef{}
		}
		if operator.ConfigFields == nil {
			operator.ConfigFields = []ConfigFieldDef{}
		}
		r.byRef[operator.Ref] = cloneOperatorDescriptor(operator)
	}
	return r
}

func (r *StaticOperatorRegistry) Resolve(ref string) (OperatorDescriptor, bool) {
	op, ok := r.byRef[ref]
	return cloneOperatorDescriptor(op), ok
}

func (r *StaticOperatorRegistry) List() []OperatorDescriptor {
	items := make([]OperatorDescriptor, 0, len(r.byRef))
	for _, op := range r.byRef {
		items = append(items, cloneOperatorDescriptor(op))
	}
	categoryOrder := map[string]int{"数据源": 0, "文档理解": 1, "转换处理": 2, "关联融合": 3, "知识原生": 4, "AI 与扩展": 5, "质量与输出": 6}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Category == items[j].Category {
			return items[i].Name < items[j].Name
		}
		left, leftOK := categoryOrder[items[i].Category]
		right, rightOK := categoryOrder[items[j].Category]
		if leftOK && rightOK {
			return left < right
		}
		if leftOK != rightOK {
			return leftOK
		}
		return items[i].Category < items[j].Category
	})
	return items
}

func cloneOperatorDescriptor(operator OperatorDescriptor) OperatorDescriptor {
	operator.Profiles = append([]string{}, operator.Profiles...)
	operator.Inputs = append([]PortDef{}, operator.Inputs...)
	operator.Outputs = append([]PortDef{}, operator.Outputs...)
	fields := make([]ConfigFieldDef, len(operator.ConfigFields))
	for i, field := range operator.ConfigFields {
		field.Options = append([]string(nil), field.Options...)
		fields[i] = field
	}
	operator.ConfigFields = fields
	return operator
}

// BuiltinOperatorRegistry 是结构化/文档知识管线的内置货架。设计器可增删这些算子，
// 但发布时仍由 ValidateDefinition 强制守住端口、本体目标、无环和写闸约束。
func BuiltinOperatorRegistry() *StaticOperatorRegistry {
	recordsOut := []PortDef{{Name: "records", Type: "record_batch", Required: true}}
	recordsIn := []PortDef{{Name: "records", Type: "record_batch", Required: true}}
	operators := []OperatorDescriptor{
		{Ref: "source.table@1", Name: "数据库表", Kind: "source", Category: "数据源", Description: "从业务资源中的只读表或视图产生版本化行集。", Implementation: "runtime://pipeline/source-table@1", SchemaRef: "schema://pipeline/source-table@1", Outputs: recordsOut, ConfigFields: []ConfigFieldDef{
			{Key: "resource_ref", Label: "业务资源", Type: "resource", Required: true, Placeholder: "resource://database/...", Help: "只保存业务资源引用，不保存连接凭据。"},
			{Key: "source_object", Label: "源对象", Type: "text", Required: true, Placeholder: "schema.table"},
			{Key: "read_mode", Label: "读取模式", Type: "select", Default: "snapshot", Options: []string{"snapshot", "watermark"}},
		}},
		{Ref: "source.file@1", Name: "结构化文件", Kind: "source", Category: "数据源", Description: "读取已登记的数据集文件或对象存储快照。", Implementation: "runtime://pipeline/source-file@1", SchemaRef: "schema://pipeline/source-file@1", Outputs: recordsOut, ConfigFields: []ConfigFieldDef{
			{Key: "resource_ref", Label: "文件资源", Type: "resource", Required: true, Placeholder: "resource://dataset/..."},
			{Key: "format", Label: "文件格式", Type: "select", Default: "auto", Options: []string{"auto", "csv", "xlsx", "jsonl", "parquet"}},
		}},
		{Ref: "transform.select@1", Name: "选择与转换", Kind: "transform", Category: "转换处理", Description: "选择、重命名并转换字段类型。", Implementation: "runtime://pipeline/select@1", SchemaRef: "schema://pipeline/select@1", Inputs: recordsIn, Outputs: recordsOut, ConfigFields: []ConfigFieldDef{
			{Key: "projection", Label: "字段投影", Type: "textarea", Required: true, Placeholder: "source_field -> target_field"},
		}},
		{Ref: "transform.filter@1", Name: "过滤", Kind: "transform", Category: "转换处理", Description: "按声明式表达式过滤记录。", Implementation: "runtime://pipeline/filter@1", SchemaRef: "schema://pipeline/filter@1", Inputs: recordsIn, Outputs: recordsOut, ConfigFields: []ConfigFieldDef{
			{Key: "expression", Label: "过滤表达式", Type: "textarea", Required: true, Placeholder: "status == 'active'"},
		}},
		{Ref: "transform.dedup@1", Name: "去重", Kind: "transform", Category: "转换处理", Description: "按稳定键去重，保留首条或末条记录。", Implementation: "runtime://pipeline/dedup@1", SchemaRef: "schema://pipeline/dedup@1", Inputs: recordsIn, Outputs: recordsOut, ConfigFields: []ConfigFieldDef{
			{Key: "keys", Label: "去重键", Type: "text", Required: true, Placeholder: "entity_id, period"},
			{Key: "keep", Label: "保留记录", Type: "select", Default: "first", Options: []string{"first", "last"}},
		}},
		{Ref: "transform.aggregate@1", Name: "聚合与窗口", Kind: "transform", Category: "转换处理", Description: "按分组键聚合并计算窗口指标。", Implementation: "runtime://pipeline/aggregate@1", SchemaRef: "schema://pipeline/aggregate@1", Inputs: recordsIn, Outputs: recordsOut, ConfigFields: []ConfigFieldDef{
			{Key: "group_by", Label: "分组键", Type: "text", Required: true, Placeholder: "industry_code, period"},
			{Key: "measures", Label: "聚合指标", Type: "textarea", Required: true, Placeholder: "sum(value) as total_value"},
		}},
		{Ref: "transform.join@1", Name: "Join / Lookup", Kind: "transform", Category: "关联融合", Description: "多源按稳定键关联，是结构化管线的受控汇合点。", Implementation: "runtime://pipeline/join@1", SchemaRef: "schema://pipeline/join@1", Inputs: []PortDef{{Name: "records", Type: "record_batch", Required: true, Multiple: true}}, Outputs: recordsOut, ConfigFields: []ConfigFieldDef{
			{Key: "left_key", Label: "左侧键", Type: "text", Required: true},
			{Key: "right_key", Label: "右侧键", Type: "text", Required: true},
			{Key: "join_type", Label: "关联方式", Type: "select", Default: "left", Options: []string{"left", "inner"}},
		}},
		{Ref: "knowledge.identity@1", Name: "身份解析", Kind: "transform", Category: "知识原生", Description: "按主键、别名和主数据引用解析稳定身份。", Implementation: "runtime://pipeline/identity@1", SchemaRef: "schema://pipeline/identity@1", Inputs: recordsIn, Outputs: recordsOut, ConfigFields: []ConfigFieldDef{
			{Key: "identity_fields", Label: "身份字段", Type: "text", Required: true, Placeholder: "org_code"},
		}},
		{Ref: "knowledge.entity-map@1", Name: "对象映射", Kind: "mapping", Category: "知识原生", Description: "把行字段映射为当前 KOS 中声明的对象属性候选。", Implementation: "runtime://pipeline/entity-map@1", SchemaRef: "schema://pipeline/entity-map@1", Inputs: recordsIn, Outputs: []PortDef{{Name: "candidates", Type: "fact_candidate", Required: true}}, ConfigFields: []ConfigFieldDef{
			{Key: "target_schema_ref", Label: "目标 Schema", Type: "resource", Placeholder: "entity://...；多目标管线必填"},
			{Key: "field_map", Label: "字段映射", Type: "textarea", Required: true, Placeholder: "source_field -> property"},
			{Key: "array_property", Label: "按实体聚合的数组属性", Type: "text", Placeholder: "leases"},
			{Key: "array_order_by", Label: "组内唯一排序列（文本升序）", Type: "text", Placeholder: "lease_id"},
		}},
		{Ref: "knowledge.relation-map@1", Name: "关系映射", Kind: "mapping", Category: "知识原生", Description: "把行字段映射为当前 KOS 中声明的关系候选。", Implementation: "runtime://pipeline/relation-map@1", SchemaRef: "schema://pipeline/relation-map@1", Inputs: recordsIn, Outputs: []PortDef{{Name: "candidates", Type: "fact_candidate", Required: true}}, ConfigFields: []ConfigFieldDef{
			{Key: "target_schema_ref", Label: "目标 Schema", Type: "resource", Placeholder: "relation://...；多目标管线必填"},
			{Key: "source_identity", Label: "起点身份", Type: "text", Required: true},
			{Key: "target_identity", Label: "终点身份", Type: "text", Required: true},
		}},
		{Ref: "quality.gate@1", Name: "质量门禁", Kind: "gate", Category: "质量与输出", Description: "按完整性、端点、基数和证据规则分流可提交候选与问题。", Implementation: "runtime://pipeline/quality-gate@1", SchemaRef: "schema://pipeline/quality-gate@1", Inputs: []PortDef{{Name: "candidates", Type: "fact_candidate", Required: true, Multiple: true}}, Outputs: []PortDef{{Name: "accepted", Type: "accepted_candidate", Required: true}, {Name: "issues", Type: "quality_issue"}}, ConfigFields: []ConfigFieldDef{
			{Key: "policy_ref", Label: "质量策略", Type: "resource", Required: true, Placeholder: "policy://..."},
		}},
		{Ref: "sink.graph-upsert@1", Name: "Graph Upsert", Kind: "sink", Category: "质量与输出", Description: "经人工确认和写闸后幂等写入本体事实层。", Implementation: "runtime://pipeline/graph-upsert@1", SchemaRef: "schema://pipeline/graph-upsert@1", Inputs: []PortDef{{Name: "accepted", Type: "accepted_candidate", Required: true}}, Outputs: []PortDef{{Name: "receipt", Type: "write_receipt"}}, ConfigFields: []ConfigFieldDef{
			{Key: "write_mode", Label: "写入模式", Type: "select", Default: "upsert", Options: []string{"upsert", "append"}},
			{Key: "human_confirm", Label: "人工确认", Type: "boolean", Default: true, Required: true},
		}},
		{Ref: "sink.quarantine@1", Name: "隔离区", Kind: "quarantine", Category: "质量与输出", Description: "保存失败上下文、修复记录和可重放位置。", Implementation: "runtime://pipeline/quarantine@1", SchemaRef: "schema://pipeline/quarantine@1", Inputs: []PortDef{{Name: "issues", Type: "quality_issue", Required: true}}, Outputs: []PortDef{{Name: "receipt", Type: "write_receipt"}}, ConfigFields: []ConfigFieldDef{
			{Key: "queue_ref", Label: "责任队列", Type: "resource", Required: true, Placeholder: "queue://..."},
		}},
		{Ref: "source.document@1", Name: "文档资源", Kind: "source", Category: "数据源", Profiles: []string{"document"}, Description: "读取已登记的 PDF、Office 或文本文件快照。", Implementation: "runtime://pipeline/source-document@1", SchemaRef: "schema://pipeline/source-document@1", Outputs: []PortDef{{Name: "document", Type: "document_blob", Required: true}}, ConfigFields: []ConfigFieldDef{
			{Key: "resource_ref", Label: "文档资源", Type: "resource", Required: true, Placeholder: "resource://document/..."},
			{Key: "media_type", Label: "媒体类型", Type: "select", Default: "auto", Options: []string{"auto", "pdf", "doc", "docx", "ppt", "pptx", "text"}},
		}},
		{Ref: "document.parse@1", Name: "文档解析", Kind: "transform", Category: "文档理解", Profiles: []string{"document"}, Description: "提取原生文本、页、段落、表格和附件结构。", Implementation: "runtime://pipeline/document-parse@1", SchemaRef: "schema://pipeline/document-parse@1", Inputs: []PortDef{{Name: "document", Type: "document_blob", Required: true}}, Outputs: []PortDef{{Name: "artifact", Type: "document_artifact", Required: true}}, ConfigFields: []ConfigFieldDef{
			{Key: "parser", Label: "解析器", Type: "select", Default: "auto", Options: []string{"auto", "pdf-native", "office-native"}},
			{Key: "preserve_tables", Label: "保留表格结构", Type: "boolean", Default: true},
		}},
		{Ref: "document.ocr@1", Name: "Layout OCR", Kind: "transform", Category: "文档理解", Profiles: []string{"document"}, Description: "对扫描页或低文本覆盖页执行版面感知 OCR。", Implementation: "runtime://pipeline/layout-ocr@1", SchemaRef: "schema://pipeline/layout-ocr@1", Inputs: []PortDef{{Name: "artifact", Type: "document_artifact", Required: true}}, Outputs: []PortDef{{Name: "artifact", Type: "document_artifact", Required: true}}, ConfigFields: []ConfigFieldDef{
			{Key: "engine", Label: "OCR 引擎", Type: "select", Default: "auto", Options: []string{"auto", "paddleocr", "cloud-ocr"}},
			{Key: "languages", Label: "语言", Type: "text", Default: "zh-CN,en"},
			{Key: "only_if_needed", Label: "仅扫描页启用", Type: "boolean", Default: true},
		}},
		{Ref: "document.layout@1", Name: "版面与表格理解", Kind: "transform", Category: "文档理解", Profiles: []string{"document"}, Description: "恢复标题层级、阅读顺序、表格单元格和跨页结构。", Implementation: "runtime://pipeline/document-layout@1", SchemaRef: "schema://pipeline/document-layout@1", Inputs: []PortDef{{Name: "artifact", Type: "document_artifact", Required: true}}, Outputs: []PortDef{{Name: "artifact", Type: "document_artifact", Required: true}}, ConfigFields: []ConfigFieldDef{
			{Key: "strategy", Label: "版面策略", Type: "select", Default: "layout-first", Options: []string{"layout-first", "text-first", "table-first"}},
		}},
		{Ref: "document.chunk@1", Name: "语义分块", Kind: "transform", Category: "文档理解", Profiles: []string{"document"}, Description: "按标题、段落和表格边界生成带页码证据的语义块。", Implementation: "runtime://pipeline/document-chunk@1", SchemaRef: "schema://pipeline/document-chunk@1", Inputs: []PortDef{{Name: "artifact", Type: "document_artifact", Required: true}}, Outputs: []PortDef{{Name: "chunks", Type: "chunk_set", Required: true}}, ConfigFields: []ConfigFieldDef{
			{Key: "strategy", Label: "分块策略", Type: "select", Default: "section-aware", Options: []string{"section-aware", "paragraph", "table-row"}},
			{Key: "max_tokens", Label: "最大 Token", Type: "number", Default: 800},
		}},
		{Ref: "document.extract@1", Name: "知识对象抽取", Kind: "mapping", Category: "知识原生", Profiles: []string{"document"}, Description: "在锁定 KOS 范围内抽取对象、关系和属性候选并附证据。", Implementation: "runtime://pipeline/document-extract@1", SchemaRef: "schema://pipeline/document-extract@1", Inputs: []PortDef{{Name: "chunks", Type: "chunk_set", Required: true}}, Outputs: []PortDef{{Name: "candidates", Type: "fact_candidate", Required: true}}, ConfigFields: []ConfigFieldDef{
			{Key: "target_schema_ref", Label: "目标 Schema", Type: "resource", Required: true, Placeholder: "entity://... 或 relation://..."},
			{Key: "extract_profile", Label: "抽取 Profile", Type: "select", Default: "evidence-first", Options: []string{"evidence-first", "table-first", "relation-first"}},
			{Key: "min_confidence", Label: "最低置信度", Type: "number", Default: 0.65},
		}},
	}
	for i := range operators {
		if len(operators[i].Profiles) > 0 {
			continue
		}
		if operators[i].Kind == "gate" || operators[i].Kind == "sink" || operators[i].Kind == "quarantine" {
			operators[i].Profiles = []string{"structured", "document"}
		} else {
			operators[i].Profiles = []string{"structured"}
		}
	}
	return NewStaticOperatorRegistry(operators)
}

type DefinitionMetadata struct {
	ID          string `json:"id" yaml:"id"`
	Name        string `json:"name" yaml:"name"`
	Revision    int    `json:"revision" yaml:"revision"`
	Status      string `json:"status" yaml:"status"`
	DerivedFrom string `json:"derived_from,omitempty" yaml:"derived_from,omitempty"`
}

type OntologyTarget struct {
	Kind         string `json:"kind" yaml:"kind"` // entity | relation
	Ref          string `json:"ref" yaml:"ref"`
	Domain       string `json:"domain,omitempty" yaml:"domain,omitempty"`
	ModelVersion string `json:"model_version,omitempty" yaml:"model_version,omitempty"`
}

type NodePosition struct {
	X float64 `json:"x" yaml:"x"`
	Y float64 `json:"y" yaml:"y"`
}

type DefinitionNode struct {
	ID          string         `json:"id" yaml:"id"`
	OperatorRef string         `json:"operator_ref" yaml:"operator_ref"`
	Config      map[string]any `json:"config,omitempty" yaml:"config,omitempty"`
	Position    NodePosition   `json:"position" yaml:"position"`
}

type EdgeEndpoint struct {
	Node string `json:"node" yaml:"node"`
	Port string `json:"port" yaml:"port"`
}

type DefinitionEdge struct {
	ID   string       `json:"id" yaml:"id"`
	From EdgeEndpoint `json:"from" yaml:"from"`
	To   EdgeEndpoint `json:"to" yaml:"to"`
}

type DefinitionSpec struct {
	Profile           string           `json:"profile,omitempty" yaml:"profile,omitempty"`
	Target            OntologyTarget   `json:"target" yaml:"target"`
	Targets           []OntologyTarget `json:"targets,omitempty" yaml:"targets,omitempty"`
	SupportingTargets []OntologyTarget `json:"supporting_targets,omitempty" yaml:"supporting_targets,omitempty"`
	Nodes             []DefinitionNode `json:"nodes" yaml:"nodes"`
	Edges             []DefinitionEdge `json:"edges" yaml:"edges"`
}

type Definition struct {
	APIVersion string             `json:"api_version" yaml:"api_version"`
	Kind       string             `json:"kind" yaml:"kind"`
	Metadata   DefinitionMetadata `json:"metadata" yaml:"metadata"`
	Spec       DefinitionSpec     `json:"spec" yaml:"spec"`
}

type ValidationIssue struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Path     string `json:"path"`
	Message  string `json:"message"`
}

type ValidationResult struct {
	Valid  bool              `json:"valid"`
	Issues []ValidationIssue `json:"issues"`
}

// ValidateDefinition 校验设计态 Definition。它允许保存不完整草稿，但只有零 error 的
// Definition 才能进入样本试跑或发布。
func ValidateDefinition(def Definition, registry OperatorRegistry, model *schema.OntologyModel) ValidationResult {
	issues := make([]ValidationIssue, 0)
	add := func(code, path, message string) {
		issues = append(issues, ValidationIssue{Code: code, Severity: "error", Path: path, Message: message})
	}
	if def.APIVersion != DefinitionAPIVersion {
		add("definition.api_version", "api_version", "api_version 必须为 "+DefinitionAPIVersion)
	}
	if def.Kind != DefinitionKind {
		add("definition.kind", "kind", "kind 必须为 "+DefinitionKind)
	}
	if strings.TrimSpace(def.Metadata.Name) == "" {
		add("definition.name_required", "metadata.name", "管线名称不能为空")
	}
	if len(def.Spec.Nodes) == 0 {
		add("definition.nodes_required", "spec.nodes", "画布中至少需要一个算子")
	}
	profile := strings.TrimSpace(def.Spec.Profile)
	if profile == "" {
		profile = "structured"
	}
	if profile != "structured" && profile != "document" {
		add("definition.profile", "spec.profile", "profile 必须是 structured 或 document")
	}

	nodes := make(map[string]DefinitionNode, len(def.Spec.Nodes))
	descriptors := make(map[string]OperatorDescriptor, len(def.Spec.Nodes))
	kindCount := map[string]int{}
	for i, node := range def.Spec.Nodes {
		path := fmt.Sprintf("spec.nodes[%d]", i)
		if strings.TrimSpace(node.ID) == "" {
			add("node.id_required", path+".id", "节点 id 不能为空")
			continue
		}
		if _, exists := nodes[node.ID]; exists {
			add("node.id_duplicate", path+".id", "节点 id 重复: "+node.ID)
			continue
		}
		nodes[node.ID] = node
		desc, ok := registry.Resolve(node.OperatorRef)
		if !ok {
			add("node.operator_unknown", path+".operator_ref", "算子未在 Registry 发布: "+node.OperatorRef)
			continue
		}
		descriptors[node.ID] = desc
		kindCount[desc.Kind]++
		if len(desc.Profiles) > 0 && !containsString(desc.Profiles, profile) {
			add("node.profile_incompatible", path+".operator_ref", fmt.Sprintf("算子 %s 不支持 %s profile", node.OperatorRef, profile))
		}
		for _, field := range desc.ConfigFields {
			if !field.Required {
				continue
			}
			value, exists := node.Config[field.Key]
			if !exists || isEmptyConfig(value) {
				add("node.config_required", path+".config."+field.Key, "缺少必填配置: "+field.Label)
			}
		}
	}
	for _, requiredKind := range []string{"source", "mapping", "gate", "sink"} {
		if kindCount[requiredKind] == 0 {
			add("definition.required_operator", "spec.nodes", "缺少 "+requiredKind+" 类算子")
		}
	}

	incoming := map[string]int{}
	outgoing := map[string]int{}
	adj := map[string][]string{}
	edgeKeys := map[string]struct{}{}
	for i, edge := range def.Spec.Edges {
		path := fmt.Sprintf("spec.edges[%d]", i)
		fromNode, fromOK := nodes[edge.From.Node]
		toNode, toOK := nodes[edge.To.Node]
		if !fromOK {
			add("edge.from_missing", path+".from.node", "起点节点不存在: "+edge.From.Node)
		}
		if !toOK {
			add("edge.to_missing", path+".to.node", "终点节点不存在: "+edge.To.Node)
		}
		if !fromOK || !toOK {
			continue
		}
		if edge.From.Node == edge.To.Node {
			add("edge.self_loop", path, "节点不能连接自身")
			continue
		}
		key := edge.From.Node + ":" + edge.From.Port + "->" + edge.To.Node + ":" + edge.To.Port
		if _, duplicate := edgeKeys[key]; duplicate {
			add("edge.duplicate", path, "重复连线: "+key)
			continue
		}
		edgeKeys[key] = struct{}{}
		fromDesc, fromResolved := descriptors[fromNode.ID]
		toDesc, toResolved := descriptors[toNode.ID]
		if fromResolved && toResolved {
			outPort, outOK := findPort(fromDesc.Outputs, edge.From.Port)
			inPort, inOK := findPort(toDesc.Inputs, edge.To.Port)
			if !outOK {
				add("edge.output_port_unknown", path+".from.port", "输出端口不存在: "+edge.From.Port)
			}
			if !inOK {
				add("edge.input_port_unknown", path+".to.port", "输入端口不存在: "+edge.To.Port)
			}
			if outOK && inOK && !portTypesCompatible(outPort.Type, inPort.Type) {
				add("edge.port_incompatible", path, fmt.Sprintf("端口类型不兼容: %s → %s", outPort.Type, inPort.Type))
			}
			if inOK && !inPort.Multiple && incoming[edge.To.Node+":"+edge.To.Port] > 0 {
				add("edge.input_cardinality", path+".to.port", "输入端口不允许多条连线: "+edge.To.Port)
			}
		}
		incoming[edge.To.Node+":"+edge.To.Port]++
		incoming[edge.To.Node]++
		outgoing[edge.From.Node]++
		adj[edge.From.Node] = append(adj[edge.From.Node], edge.To.Node)
	}

	for id, desc := range descriptors {
		for _, port := range desc.Inputs {
			if port.Required && incoming[id+":"+port.Name] == 0 {
				add("node.input_unconnected", "spec.nodes."+id, "必填输入端口未连接: "+port.Name)
			}
		}
		if desc.Kind == "source" && incoming[id] > 0 {
			add("node.source_has_input", "spec.nodes."+id, "数据源算子不能有上游")
		}
		if (desc.Kind == "sink" || desc.Kind == "quarantine") && outgoing[id] > 0 {
			add("node.sink_has_output", "spec.nodes."+id, "输出算子不能连接下游")
		}
	}
	if hasCycle(nodes, adj) {
		add("definition.cycle", "spec.edges", "管线不能包含回环")
	}

	targets := validateDefinitionTargetScope(def, model, add)
	usedTargets := map[string]bool{}
	for i, node := range def.Spec.Nodes {
		descriptor, ok := descriptors[node.ID]
		if !ok || descriptor.Kind != "mapping" {
			continue
		}
		configured := strings.TrimSpace(fmt.Sprint(node.Config["target_schema_ref"]))
		if configured == "<nil>" {
			configured = ""
		}
		if len(targets) > 1 && configured == "" {
			add("node.target_required", fmt.Sprintf("spec.nodes[%d].config.target_schema_ref", i), "多目标管线的映射/抽取节点必须绑定目标 Schema")
			continue
		}
		target, err := ResolveDefinitionNodeTarget(def, node)
		if err != nil {
			add("node.target_scope", fmt.Sprintf("spec.nodes[%d].config.target_schema_ref", i), err.Error())
			continue
		}
		usedTargets[ontologyTargetKey(target)] = true
	}
	if len(targets) > 1 {
		for _, target := range targets {
			if !usedTargets[ontologyTargetKey(target)] {
				add("target.unused", "spec.targets", fmt.Sprintf("目标 %s://%s 没有绑定任何映射/抽取节点", target.Kind, target.Ref))
			}
		}
	}
	return ValidationResult{Valid: len(issues) == 0, Issues: issues}
}

// BusinessDefinitionTargets returns the task-selected output scope. Solution
// templates may add supporting_targets for reference objects without forcing
// users to manually select every internal dependency.
func BusinessDefinitionTargets(def Definition) []OntologyTarget {
	if len(def.Spec.Targets) == 0 {
		return []OntologyTarget{normalizeOntologyTarget(def.Spec.Target)}
	}
	result := make([]OntologyTarget, 0, len(def.Spec.Targets))
	for _, target := range def.Spec.Targets {
		result = append(result, normalizeOntologyTarget(target))
	}
	return result
}

// EffectiveDefinitionTargets returns the complete immutable runtime scope:
// user-selected business outputs followed by solution-declared support
// objects. Every item still requires an explicit mapping/extraction node and
// passes through the same quality/review/write gates.
func EffectiveDefinitionTargets(def Definition) []OntologyTarget {
	result := BusinessDefinitionTargets(def)
	for _, target := range def.Spec.SupportingTargets {
		result = append(result, normalizeOntologyTarget(target))
	}
	return result
}

// ResolveDefinitionNodeTarget binds a mapping node to one target in the locked
// definition scope. Non-mapping nodes without target_schema_ref use the primary
// target only as compatibility metadata; quality/write adapters inspect each
// candidate's own target inside the same locked scope.
func ResolveDefinitionNodeTarget(def Definition, node DefinitionNode) (OntologyTarget, error) {
	targets := EffectiveDefinitionTargets(def)
	configured := strings.TrimSpace(fmt.Sprint(node.Config["target_schema_ref"]))
	if configured == "" || configured == "<nil>" {
		return normalizeOntologyTarget(def.Spec.Target), nil
	}
	kind, ref, ok := strings.Cut(configured, "://")
	if !ok || (kind != schema.TargetKindEntity && kind != schema.TargetKindRelation) || strings.TrimSpace(ref) == "" {
		return OntologyTarget{}, fmt.Errorf("目标 Schema %q 必须是 entity://... 或 relation://...", configured)
	}
	wanted := OntologyTarget{Kind: kind, Ref: strings.TrimSpace(ref)}
	for _, target := range targets {
		if ontologyTargetKey(target) == ontologyTargetKey(wanted) {
			return target, nil
		}
	}
	return OntologyTarget{}, fmt.Errorf("目标 Schema %s 不在当前任务锁定范围", configured)
}

func validateDefinitionTargetScope(def Definition, model *schema.OntologyModel, add func(string, string, string)) []OntologyTarget {
	targets := EffectiveDefinitionTargets(def)
	if len(targets) == 0 || (len(targets) == 1 && strings.TrimSpace(targets[0].Ref) == "") {
		validateTarget(def.Spec.Target, model, add)
		return targets
	}
	if len(targets) > MaxDefinitionTargets {
		add("target.too_many", "spec.targets", fmt.Sprintf("业务目标与支撑目标合计最多锁定 %d 个目标", MaxDefinitionTargets))
	}
	primary := normalizeOntologyTarget(def.Spec.Target)
	businessTargets := BusinessDefinitionTargets(def)
	if len(businessTargets) > 0 && ontologyTargetKey(primary) != ontologyTargetKey(businessTargets[0]) {
		add("target.primary_mismatch", "spec.target", "主目标必须等于 spec.targets 的第一项")
	}
	seen := map[string]bool{}
	for index, target := range targets {
		key := ontologyTargetKey(target)
		if seen[key] {
			add("target.duplicate", fmt.Sprintf("spec.targets[%d]", index), fmt.Sprintf("目标重复: %s://%s", target.Kind, target.Ref))
			continue
		}
		seen[key] = true
		validateTarget(target, model, func(code, path, message string) {
			base := fmt.Sprintf("spec.targets[%d]", index)
			suffix := strings.TrimPrefix(path, "spec.target")
			add(code, base+suffix, message)
		})
		if index > 0 && (target.Domain != targets[0].Domain || target.ModelVersion != targets[0].ModelVersion) {
			add("target.snapshot_mismatch", fmt.Sprintf("spec.targets[%d]", index), "所有目标必须来自同一个 KOS 快照")
		}
	}
	return targets
}

func normalizeOntologyTarget(target OntologyTarget) OntologyTarget {
	target.Kind = strings.TrimSpace(target.Kind)
	target.Ref = strings.TrimSpace(target.Ref)
	target.Ref = strings.TrimPrefix(target.Ref, target.Kind+"://")
	target.Domain = strings.TrimSpace(target.Domain)
	target.ModelVersion = strings.TrimSpace(target.ModelVersion)
	return target
}

func ontologyTargetKey(target OntologyTarget) string {
	target = normalizeOntologyTarget(target)
	return target.Kind + "://" + target.Ref
}

func containsString(items []string, value string) bool {
	for _, item := range items {
		if item == value {
			return true
		}
	}
	return false
}

func findPort(ports []PortDef, name string) (PortDef, bool) {
	for _, port := range ports {
		if port.Name == name {
			return port, true
		}
	}
	return PortDef{}, false
}

func portTypesCompatible(output, input string) bool {
	outs := strings.Split(output, "|")
	ins := strings.Split(input, "|")
	for _, a := range outs {
		for _, b := range ins {
			a, b = strings.TrimSpace(a), strings.TrimSpace(b)
			if a == "any" || b == "any" || (a != "" && a == b) {
				return true
			}
		}
	}
	return false
}

func hasCycle(nodes map[string]DefinitionNode, adj map[string][]string) bool {
	state := map[string]uint8{}
	var visit func(string) bool
	visit = func(node string) bool {
		if state[node] == 1 {
			return true
		}
		if state[node] == 2 {
			return false
		}
		state[node] = 1
		for _, next := range adj[node] {
			if visit(next) {
				return true
			}
		}
		state[node] = 2
		return false
	}
	for id := range nodes {
		if visit(id) {
			return true
		}
	}
	return false
}

func validateTarget(target OntologyTarget, model *schema.OntologyModel, add func(string, string, string)) {
	if target.Kind != schema.TargetKindEntity && target.Kind != schema.TargetKindRelation {
		add("target.kind", "spec.target.kind", "目标类型必须是 entity 或 relation")
		return
	}
	ref := strings.TrimSpace(target.Ref)
	if ref == "" {
		add("target.ref_required", "spec.target.ref", "必须选择目标 KOS 对象或关系")
		return
	}
	if model == nil {
		add("target.model_unavailable", "spec.target", "当前 KOS 快照不可用")
		return
	}
	if target.Domain != "" && model.Domain != "" && target.Domain != model.Domain {
		add("target.domain", "spec.target.domain", "目标领域与当前 KOS 快照不一致")
	}
	if target.ModelVersion != "" && model.Version != "" && target.ModelVersion != model.Version {
		add("target.model_version", "spec.target.model_version", "目标 KOS 版本与当前快照不一致")
	}
	normalized, ok := schema.ResolveTargetRef(model, target.Kind, ref)
	if ok {
		return
	}
	if target.Kind == schema.TargetKindEntity {
		add("target.entity_unknown", "spec.target.ref", "当前 KOS 中不存在对象: "+normalized)
		return
	}
	add("target.relation_unknown", "spec.target.ref", "当前 KOS 中不存在关系: "+normalized)
}

func isEmptyConfig(value any) bool {
	if value == nil {
		return true
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed) == ""
	case []string:
		return len(typed) == 0
	case []any:
		return len(typed) == 0
	}
	return false
}

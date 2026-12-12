package schema

func solutionAssetMetaDef(name, alias, description string, fields []MetaFieldDef, refs []MetaRefDef, constraints []string) MetaModelDef {
	return MetaModelDef{
		Name: name, Alias: alias, Description: description, Category: MetaCategoryInert,
		Fields: fields, References: refs, Constraints: constraints,
	}
}

func analysisSpecMetaDef() MetaModelDef {
	return solutionAssetMetaDef("analysis_spec", "分析方案", "定义分析目标、范围、指标、方法、证据和输出契约的方案资产", []MetaFieldDef{
		{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "分析方案唯一标识"},
		{Name: "analysis_kind", Alias: "分析类型", Type: "enum", Required: false, Description: "分析方案类型", EnumValues: []string{"scheduled", "ad_hoc", "diagnostic", "forecast", "risk"}},
		{Name: "subject_scope", Alias: "对象范围", Type: "array", Required: true, Description: "分析针对的对象类型", RefTarget: "entity_type"},
		{Name: "metric_refs", Alias: "指标引用", Type: "array", Required: false, Description: "使用的指标", RefTarget: "metric_spec"},
		{Name: "method_refs", Alias: "方法引用", Type: "array", Required: false, Description: "使用的分析方法", RefTarget: "analysis_method_spec"},
		{Name: "function_refs", Alias: "函数引用", Type: "array", Required: false, Description: "使用的确定性计算函数", RefTarget: "function"},
		{Name: "logic_refs", Alias: "事理引用", Type: "array", Required: false, Description: "使用的判断逻辑", RefTarget: "logic"},
		{Name: "section_refs", Alias: "章节引用", Type: "array", Required: false, Description: "输出的报告章节", RefTarget: "report_section_spec"},
		{Name: "output_contract", Alias: "输出契约", Type: "object", Required: true, Description: "结果、证据和未知值处理要求"},
	}, []MetaRefDef{
		{Field: "metric_refs", Target: "metric_spec", Cardinality: "N:M", Description: "分析使用多个指标"},
		{Field: "method_refs", Target: "analysis_method_spec", Cardinality: "N:M", Description: "分析使用多个方法"},
		{Field: "function_refs", Target: "function", Cardinality: "N:M", Description: "分析使用多个函数"},
		{Field: "logic_refs", Target: "logic", Cardinality: "N:M", Description: "分析使用判断逻辑"},
		{Field: "section_refs", Target: "report_section_spec", Cardinality: "N:M", Description: "分析输出报告章节"},
	}, []string{
		"AnalysisSpec 描述分析语义，不描述 Workflow 步骤",
		"所有指标、方法、事理和章节引用必须闭合",
	})
}

func functionSpecMetaDef() MetaModelDef {
	return solutionAssetMetaDef("function", "函数", "无业务副作用的计算、转换或查询契约", []MetaFieldDef{
		{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "函数唯一标识"},
		{Name: "mode", Alias: "执行模式", Type: "enum", Required: false, Description: "纯计算或受控本体查询；旧契约默认 calculation", EnumValues: []string{"calculation", "ontology_query"}, DefaultValue: "calculation"},
		{Name: "ontology_version", Alias: "本体版本", Type: "string", Required: false, Description: "对象类型与读取声明固定的模型版本，不代表实例数据快照"},
		{Name: "allowed_reads", Alias: "读取上限", Type: "array", Required: false, Description: "允许读取的对象类型、属性与关系；不授予数据访问权限"},
		{Name: "inputs", Alias: "输入", Type: "array", Required: false, Description: "类型化输入端口"},
		{Name: "outputs", Alias: "输出", Type: "array", Required: false, Description: "类型化输出端口"},
		{Name: "implementation_ref", Alias: "实现引用", Type: "string", Required: false, Description: "受支持表达式或已注册实现的固定引用；不自动授权外部调用"},
		{Name: "deterministic", Alias: "确定性", Type: "bool", Required: false, Description: "是否为确定性函数"},
	}, nil, []string{
		"Function 不直接产生业务副作用",
		"Calculation 不隐式读取本体；Ontology Query 的读取声明不等于权限授予",
		"本体版本与实例快照分别固定，不能仅凭 as_of 宣称查询可回放",
		"运行时实例必须记录输入、输出和错误回执",
	})
}

func evidenceTypeSpecMetaDef() MetaModelDef {
	return solutionAssetMetaDef("evidence_type", "证据类型", "定义可支持事实、判断和完成条件的证据契约", []MetaFieldDef{
		{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "证据类型唯一标识"},
		{Name: "source_kind", Alias: "来源类型", Type: "enum", Required: true, Description: "文档、接口、数据集或人工确认等", EnumValues: []string{"document", "api", "dataset", "field", "human_confirmation", "receipt", "inference"}},
		{Name: "locator_schema", Alias: "定位结构", Type: "string", Required: false, Description: "证据定位格式"},
		{Name: "authority_level", Alias: "权威等级", Type: "string", Required: false, Description: "证据的权威等级"},
		{Name: "freshness", Alias: "有效期", Type: "string", Required: false, Description: "证据新鲜度要求"},
	}, nil, []string{
		"证据类型定义不能携带原始业务内容",
		"运行时 Evidence 必须保留来源、定位和校验值",
	})
}

func metricSpecMetaDef() MetaModelDef {
	return solutionAssetMetaDef("metric_spec", "指标规格", "定义可复用指标的口径、公式、粒度、时间和来源", []MetaFieldDef{
		{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "指标唯一标识"},
		{Name: "metric_kind", Alias: "类型", Type: "enum", Required: true, Description: "指标类型", EnumValues: []string{"measure", "derived", "forecast"}},
		{Name: "formula", Alias: "公式", Type: "string", Required: false, Description: "确定性计算公式或函数引用"},
		{Name: "grain", Alias: "粒度", Type: "string", Required: true, Description: "指标事实归属的对象粒度", RefTarget: "entity_type"},
		{Name: "dimensions", Alias: "维度", Type: "array", Required: false, Description: "指标可切分的属性或对象维度"},
		{Name: "source_bindings", Alias: "来源绑定", Type: "array", Required: false, Description: "指标数据来源"},
	}, nil, []string{
		"MetricSpec 是指标口径；实际数值必须存为 MetricObservation 或 FactAssertion",
		"属性、状态和信号不得仅因可聚合而声明为 MetricSpec",
	})
}

func analysisMethodSpecMetaDef() MetaModelDef {
	return solutionAssetMetaDef("analysis_method_spec", "分析方法规格", "定义比较、排序、趋势、异常和下钻等可复用分析方法", []MetaFieldDef{
		{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "方法唯一标识"},
		{Name: "method_kind", Alias: "方法类型", Type: "string", Required: true, Description: "方法类别"},
		{Name: "inputs", Alias: "输入", Type: "array", Required: false, Description: "方法输入契约"},
		{Name: "parameters", Alias: "参数", Type: "array", Required: false, Description: "方法参数"},
		{Name: "function_ref", Alias: "函数引用", Type: "string", Required: false, Description: "确定性计算实现", RefTarget: "function"},
		{Name: "logic_ref", Alias: "事理引用", Type: "string", Required: false, Description: "判断型方法使用的 Logic", RefTarget: "logic"},
		{Name: "outputs", Alias: "输出", Type: "array", Required: false, Description: "方法输出"},
	}, nil, []string{
		"展示方式属于 VisualizationSpec，不应伪装成分析方法",
		"风险判断等裁决逻辑应引用 LogicDef",
	})
}

func reportSectionSpecMetaDef() MetaModelDef {
	return solutionAssetMetaDef("report_section_spec", "报告章节规格", "定义报告章节的分析引用、输出契约和动态展开条件", []MetaFieldDef{
		{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "章节唯一标识"},
		{Name: "module", Alias: "模块", Type: "string", Required: false, Description: "报告模块"},
		{Name: "mode", Alias: "模式", Type: "enum", Required: true, Description: "章节是否必选", EnumValues: []string{"required", "configured", "optional"}},
		{Name: "scope", Alias: "对象范围", Type: "array", Required: false, Description: "章节针对的对象类型", RefTarget: "entity_type"},
		{Name: "analysis_refs", Alias: "分析引用", Type: "array", Required: false, Description: "章节使用的分析方案", RefTarget: "analysis_spec"},
		{Name: "metric_refs", Alias: "指标引用", Type: "array", Required: false, Description: "章节使用的指标", RefTarget: "metric_spec"},
		{Name: "expansion_triggers", Alias: "展开触发器", Type: "array", Required: false, Description: "动态增加章节或页面的条件"},
	}, nil, []string{
		"章节规格和章节运行实例必须分开",
		"章节不能重新定义指标口径",
	})
}

func reportTemplateSpecMetaDef() MetaModelDef {
	return solutionAssetMetaDef("report_template_spec", "报告模板", "定义报告章节组织和版式，不重新定义分析语义", []MetaFieldDef{
		{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "模板唯一标识"},
		{Name: "section_order", Alias: "章节顺序", Type: "array", Required: true, Description: "模板包含的章节及其顺序", RefTarget: "report_section_spec"},
		{Name: "layout_ref", Alias: "版式引用", Type: "string", Required: false, Description: "渲染版式引用"},
		{Name: "page_budget", Alias: "页数预算", Type: "string", Required: false, Description: "页数或篇幅预算"},
		{Name: "rendering_rules", Alias: "渲染规则", Type: "array", Required: false, Description: "版式渲染规则"},
	}, []MetaRefDef{{Field: "section_order", Target: "report_section_spec", Cardinality: "N:M", Description: "模板组织报告章节"}}, []string{
		"模板只负责版式和章节组织，不负责指标口径或业务判断",
		"章节顺序引用必须闭合",
	})
}

func workflowMetaDef() MetaModelDef {
	return solutionAssetMetaDef("workflow", "工作流", "由外部 Harness 或运行时消费的执行步骤契约", []MetaFieldDef{
		{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "工作流唯一标识"},
		{Name: "trigger", Alias: "触发事件", Type: "string", Required: false, Description: "可选触发事件", RefTarget: "event_type"},
		{Name: "steps", Alias: "步骤", Type: "array", Required: true, Description: "Action、Function 或 Analysis 的执行步骤"},
		{Name: "failure_policy", Alias: "失败策略", Type: "string", Required: false, Description: "失败、重试和补偿策略"},
		{Name: "resource_refs", Alias: "资源引用", Type: "array", Required: false, Description: "外部资源绑定", RefTarget: "business_resource"},
	}, nil, []string{
		"Workflow 不属于语义内核",
		"没有真实消费者的 Workflow 不应进入发布包",
	})
}

func journeyMetaDef() MetaModelDef {
	return solutionAssetMetaDef("journey", "业务旅程", "围绕业务对象持续推进目标的事件驱动生命周期定义", []MetaFieldDef{
		{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "Journey 唯一标识"},
		{Name: "subject_type", Alias: "主体类型", Type: "string", Required: false, Description: "发起或参与旅程的对象类型", RefTarget: "entity_type"},
		{Name: "tracked_object_type", Alias: "跟踪对象类型", Type: "string", Required: true, Description: "旅程唯一主跟踪对象", RefTarget: "entity_type"},
		{Name: "activation_contract", Alias: "激活契约", Type: "object", Required: false, Description: "事件、意图和去重规则"},
		{Name: "decision_contract", Alias: "决策契约", Type: "object", Required: false, Description: "证据、逻辑和人工门控"},
		{Name: "completion_contract", Alias: "完成契约", Type: "object", Required: false, Description: "成功、失败、取消和升级条件"},
		{Name: "memory_contract", Alias: "记忆契约", Type: "object", Required: false, Description: "状态推进后允许写回的事实"},
	}, []MetaRefDef{
		{Field: "subject_type", Target: "entity_type", Cardinality: "N:1", Description: "Journey 主体对象类型"},
		{Field: "tracked_object_type", Target: "entity_type", Cardinality: "N:1", Description: "Journey 主跟踪对象类型"},
	}, []string{
		"Journey 是持续生命周期定义，不是 Capability 或 Workflow 的别名",
		"一个运行实例只能有一个主 tracked_object_ref",
	})
}

func orchestrationMetaDef() MetaModelDef {
	return solutionAssetMetaDef("orchestration", "旧编排", "旧模型确定性管道的兼容读取类型，迁移后由 Workflow 或 Journey 承接", []MetaFieldDef{
		{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "旧编排标识"},
		{Name: "pipeline", Alias: "管道", Type: "array", Required: true, Description: "旧 Action 顺序管道"},
	}, nil, []string{
		"仅用于兼容读取和迁移",
		"不得作为新的平台通用语义原语",
	})
}

func resourceBindingMetaDef() MetaModelDef {
	return solutionAssetMetaDef("resource_binding", "资源绑定", "外部 API、MCP、数据库、文件、模型或数据集的无凭证引用", []MetaFieldDef{
		{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "资源绑定唯一标识"},
		{Name: "resource_kind", Alias: "资源类型", Type: "enum", Required: true, Description: "外部资源类型", EnumValues: []string{"api", "mcp", "database", "file", "model", "skill", "dataset"}},
		{Name: "endpoint_or_ref", Alias: "端点引用", Type: "string", Required: true, Description: "端点或外部资源引用"},
		{Name: "permission_scope", Alias: "权限范围", Type: "string", Required: false, Description: "运行时权限范围"},
		{Name: "secret_ref", Alias: "密钥引用", Type: "string", Required: false, Description: "Secret Manager 引用，不保存凭证"},
	}, nil, []string{"资源绑定不能携带明文凭证", "健康状态由运行时探测，不是本体事实"})
}

func harnessBindingMetaDef() MetaModelDef {
	return solutionAssetMetaDef("harness_binding", "Harness 绑定", "外部执行 Harness 的能力探测、协议和连接状态", []MetaFieldDef{
		{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "Harness 绑定唯一标识"},
		{Name: "harness_type", Alias: "Harness 类型", Type: "string", Required: true, Description: "外部执行器类型"},
		{Name: "supported_manifest_versions", Alias: "支持版本", Type: "array", Required: false, Description: "支持的交付清单版本"},
		{Name: "status", Alias: "状态", Type: "enum", Required: true, Description: "连接状态", EnumValues: []string{"connected", "unavailable", "degraded", "unverified"}},
	}, nil, []string{"Harness 只消费交付契约，不改变本体定义"})
}

func deliveryManifestMetaDef() MetaModelDef {
	return solutionAssetMetaDef("delivery_manifest", "交付清单", "将发布版本、Workflow、资源和兼容性要求交给外部 Harness 的契约", []MetaFieldDef{
		{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "交付清单唯一标识"},
		{Name: "release_ref", Alias: "发布引用", Type: "string", Required: true, Description: "不可变发布引用"},
		{Name: "workflow_refs", Alias: "工作流引用", Type: "array", Required: false, Description: "交付的 Workflow", RefTarget: "workflow"},
		{Name: "resource_refs", Alias: "资源引用", Type: "array", Required: false, Description: "交付所需资源", RefTarget: "resource_binding"},
		{Name: "content_digest", Alias: "内容摘要", Type: "string", Required: true, Description: "交付内容摘要"},
	}, []MetaRefDef{
		{Field: "workflow_refs", Target: "workflow", Cardinality: "N:M", Description: "交付工作流"},
		{Field: "resource_refs", Target: "resource_binding", Cardinality: "N:M", Description: "交付资源"},
	}, []string{"DeliveryManifest 不重新定义语义，只固定发布版本和交付边界"})
}

// evaluationSuiteMetaDef EvaluationSuite 元模型的自描述 — 治理类。
// 定义发布前必须通过的验收契约，被 Journey/方案资产的 evaluation_contract 引用。
func evaluationSuiteMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "evaluation_suite",
		Alias:       "评测套件",
		Description: "定义发布前必须通过的验收契约 — 数据集、案例、指标与阈值",
		Category:    MetaCategoryGovernance,
		Fields: []MetaFieldDef{
			{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "评测套件唯一标识"},
			{Name: "dataset_refs", Alias: "数据集引用", Type: "array", Required: false, Description: "评测数据集"},
			{Name: "eval_cases", Alias: "评测案例", Type: "array", Required: true, Description: "回放案例（given/expect）"},
			{Name: "metrics", Alias: "指标", Type: "array", Required: false, Description: "评测指标"},
			{Name: "pass_thresholds", Alias: "通过阈值", Type: "array", Required: false, Description: "指标与最低通过值"},
			{Name: "replay_policy", Alias: "回放策略", Type: "string", Required: false, Description: "重放策略"},
		},
		References: []MetaRefDef{
			{Field: "suite_refs", Target: "evaluation_suite", Cardinality: "N:M", Description: "Journey 的 evaluation_contract 引用评测套件"},
		},
		Constraints: []string{
			"案例与阈值是验收判据，不得当作业务指标口径",
			"Journey 的 suite_refs 必须闭合到已声明的评测套件",
		},
	}
}

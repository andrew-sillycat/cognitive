package schema

// businessResourceMetaDef describes governed data and executable resources.
// It is an inert catalog declaration and does not enter the business fact graph.
func businessResourceMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "business_resource",
		Alias:       "业务资源",
		Description: "可发现、可授权、可运行和可供给的数据、API、MCP、工具或 Skill 声明",
		Category:    MetaCategoryInert,
		Fields: []MetaFieldDef{
			{Name: "id", Alias: "声明标识", Type: "string", Required: true, Description: "模型内稳定且唯一的资源声明 ID"},
			{Name: "name", Alias: "名称", Type: "string", Required: true, Description: "人可读资源名称"},
			{Name: "description", Alias: "描述", Type: "string", Required: false, Description: "资源用途与边界"},
			{Name: "type", Alias: "资源类型", Type: "enum", Required: true, Description: "统一目录类型", EnumValues: []string{"data", "api", "mcp", "tool", "skill"}},
			{Name: "resource_ref", Alias: "资源引用", Type: "string", Required: true, Description: "稳定、部署中立的逻辑引用"},
			{Name: "version", Alias: "版本", Type: "string", Required: true, Description: "不可变资源版本"},
			{Name: "status", Alias: "声明状态", Type: "enum", Required: true, Description: "声明治理状态", EnumValues: []string{"draft", "active", "deprecated", "blocked"}},
			{Name: "lifecycle_stage", Alias: "生命周期阶段", Type: "enum", Required: true, Description: "资源六阶段门禁位置", EnumValues: []string{"register", "acquire", "parse", "organize", "classify", "supply"}},
			{Name: "owner_ref", Alias: "责任方", Type: "string", Required: true, Description: "责任主体逻辑引用"},
			{Name: "access", Alias: "访问边界", Type: "object", Required: true, Description: "public/internal/restricted 与允许角色"},
			{Name: "connector_ref", Alias: "连接器", Type: "string", Required: false, Description: "部署中立连接器逻辑名"},
			{Name: "implementation_ref", Alias: "运行实现", Type: "string", Required: false, Description: "API/MCP/Tool/Skill 运行时逻辑引用"},
			{Name: "action_refs", Alias: "能力引用", Type: "array", Required: false, Description: "资源支撑的已声明动作", RefTarget: "action"},
			{Name: "metadata", Alias: "补充元数据", Type: "map", Required: false, Description: "非敏感、部署中立的受控元数据"},
		},
		References: []MetaRefDef{
			{Field: "action_refs", Target: "action", Cardinality: "N:M", Description: "资源支撑的动作"},
		},
		Lifecycle: &MetaLifecycle{
			States:    []string{"register", "acquire", "parse", "organize", "classify", "supply"},
			InitState: "register",
			Transitions: []string{
				"register -> acquire", "acquire -> parse", "parse -> organize",
				"organize -> classify", "classify -> supply",
			},
		},
		Constraints: []string{
			"resource_ref 在模型内唯一且必须携带不可变 version",
			"本体声明不得保存 endpoint、host 或凭据",
			"只有运行时注册表确认已装配后，前台才可显示为可使用",
		},
	}
}

// entityTypeMetaDef EntityType 元模型的自描述
func entityTypeMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "entity_type",
		Alias:       "实体类型",
		Description: "有稳定身份的业务对象定义；多模态特征通过对象视图组合，物理数据可联邦存储",
		Category:    MetaCategoryReasoning,
		Fields: []MetaFieldDef{
			{Name: "object_kind", Alias: "对象类别", Type: "enum", Required: false, Description: "统一对象底座行为分档：operational 驻留作业空间且物理禁入商业图谱", EnumValues: []string{"entity", "domain", "dict", "operational"}, DefaultValue: "entity"},
			{Name: "alias", Alias: "别名", Type: "string", Required: true, Description: "实体类型的中文名称"},
			{Name: "natural_language_definition", Alias: "自然语言定义", Type: "string", Required: true, Description: "用自然语言描述这个实体类型是什么"},
			{Name: "description", Alias: "描述", Type: "string", Required: false, Description: "补充描述"},
			{Name: "identity_fields", Alias: "身份特征", Type: "array", Required: true, Description: "唯一标识对象的 inline、单值特征列表"},
			{Name: "primary_display", Alias: "主显示特征", Type: "string", Required: false, Description: "对象在人机界面中的首要可读标识"},
			{Name: "features", Alias: "特征集合", Type: "map", Required: true, Description: "规范化的多模态特征定义 map[key]FeatureDef", RefTarget: "feature"},
			{Name: "properties", Alias: "属性集合(兼容)", Type: "map", Required: false, Description: "旧模型兼容入口；加载后归一到 features 语义", RefTarget: "property"},
			{Name: "property_groups", Alias: "条件激活属性组", Type: "array", Required: false, Description: "按条件激活的扩展属性组(Traits)，联动必收材料画像而无需拆分角色子实体"},
			{Name: "bound_mappings", Alias: "绑定数据源", Type: "array", Required: false, Description: "技术数据源绑定列表", RefTarget: "source_mapping"},
			{Name: "storage", Alias: "旧存储路由", Type: "object", Required: false, Description: "对象级主存储/附件存储兼容配置；新模型优先使用特征级 binding_ref"},
			{Name: "object_views", Alias: "对象视图", Type: "array", Required: false, Description: "按场景组合一组有界特征，避免构造无边界大对象"},
			{Name: "projections", Alias: "消费投影", Type: "array", Required: false, Description: "由本体声明 graph/search/vector/timeseries/object 可重建投影"},
			{Name: "conflict_strategy", Alias: "冲突策略", Type: "string", Required: false, Description: "多源冲突时的解决策略"},
			{Name: "affordances", Alias: "可行动性", Type: "array", Required: false, Description: "该实体上可触发的行动声明", RefTarget: "affordance"},
			{Name: "cognitive_rules", Alias: "认知规则", Type: "array", Required: false, Description: "Agent 行为治理的元规则"},
			{Name: "intent_visibility", Alias: "意图可见性", Type: "enum", Required: false, Description: "控制 Entity 是否进入不同入口的意图候选", EnumValues: []string{"primary", "operator", "supporting", "internal"}, DefaultValue: "primary"},
			{Name: "cognitive_domain", Alias: "认知域", Type: "string", Required: false, Description: "业务版图分区归属，合法值由行业包 manifest.cognitive_domains 声明"},
		},
		References: []MetaRefDef{
			{Field: "features", Target: "feature", Cardinality: "1:N", Description: "一个对象类型拥有多个模态特征"},
			{Field: "properties", Target: "property", Cardinality: "1:N", Description: "旧模型的属性兼容入口"},
			{Field: "bound_mappings", Target: "source_mapping", Cardinality: "1:N", Description: "一个实体可绑定多个数据源"},
			{Field: "affordances", Target: "affordance", Cardinality: "1:N", Description: "一个实体可声明多个可行动性"},
		},
		Constraints: []string{
			"identity_fields 中的特征必须存在，且 carrier=inline、cardinality=one",
			"features 与 properties 不得声明同名项；加载器会将两者归一到统一运行时视图",
			"object_views 只引用本对象已声明的特征",
			"bound_mappings[].binds_entity 必须等于本实体 key",
			"cognitive_domain 决定在版图视图中的分区位置",
		},
	}
}

// featureMetaDef Feature 元模型的自描述。
func featureMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "feature",
		Alias:       "对象特征",
		Description: "对象的一项可寻址认知：语义、模态、基数、时态与物理承载彼此正交",
		Category:    MetaCategoryInert,
		Fields: []MetaFieldDef{
			{Name: "type", Alias: "逻辑类型", Type: "string", Required: true, Description: "值的逻辑结构: string/integer/int64/decimal/money_fen/rate_bps/credit_code/id_card/phone/email/float/boolean/date/datetime/enum/struct/struct[]/object/array/asset_set/file"},
			{Name: "struct_ref", Alias: "结构体引用", Type: "string", Required: false, Description: "type=struct/struct[] 时引用的复合结构体名称", RefTarget: "struct_type"},
			{Name: "term_ref", Alias: "业务术语引用", Type: "string", Required: false, Description: "弱关联源域术语词典（管业务释义、同义词与数据标准贯标追溯，不驱动运行时校验）"},
			{Name: "truth_policy", Alias: "真值融合策略", Type: "object", Required: false, Description: "多源权威顺位、冲突偏差容忍度、五锚点门禁、时效上限与真人确权要求"},
			{Name: "modality", Alias: "模态", Type: "enum", Required: false, Description: "特征的感知或检索模态", EnumValues: []string{"structured", "text", "image", "audio", "video", "timeseries", "vector"}, DefaultValue: "structured"},
			{Name: "cardinality", Alias: "基数", Type: "enum", Required: false, Description: "每个对象拥有该特征值的数量约束", EnumValues: []string{"one", "optional", "many"}, DefaultValue: "optional"},
			{Name: "temporality", Alias: "时态", Type: "object", Required: false, Description: "特征随时间变化的语义，不指定物理数据库"},
			{Name: "temporality.mode", Alias: "时态模式", Type: "enum", Required: false, Description: "当前值、有效时间、双时态或事件流", EnumValues: []string{"static", "current", "valid_time", "bitemporal", "event_stream"}, DefaultValue: "current"},
			{Name: "temporality.valid_time_field", Alias: "有效时间字段", Type: "string", Required: false, Description: "双时态或有效时间的业务时间字段"},
			{Name: "temporality.recorded_at_field", Alias: "记录时间字段", Type: "string", Required: false, Description: "双时态的系统记录时间字段"},
			{Name: "required", Alias: "必填", Type: "bool", Required: false, Description: "该特征是否必须有值"},
			{Name: "description", Alias: "描述(deprecated)", Type: "string", Required: false, Description: "属性语义描述 — deprecated，迁移到 semantic.description"},
			{Name: "display_label", Alias: "显示标签(deprecated)", Type: "string", Required: false, Description: "UI 展示用的标签 — deprecated，迁移到 semantic.alias"},
			{Name: "scope", Alias: "作用域", Type: "enum", Required: false, Description: "实例级(instance)还是类型级(type)知识", EnumValues: []string{"instance", "type"}, DefaultValue: "instance"},
			{Name: "semantic", Alias: "语义身份", Type: "object", Required: false, Description: "业务描述/AI用途/别名 — 供 OAG 查询路由"},
			{Name: "semantic.description", Alias: "业务描述", Type: "string", Required: true, Description: "这条认知在业务中代表什么"},
			{Name: "semantic.ai_usage", Alias: "AI用途", Type: "string", Required: false, Description: "Agent 拿这条认知做什么判断"},
			{Name: "semantic.alias", Alias: "别名", Type: "string", Required: true, Description: "中文别名"},
			{Name: "supply", Alias: "来历轴", Type: "object", Required: true, Description: "值由谁供给 — declared/sourced/derived/relational/stateful/none"},
			{Name: "supply.schedule", Alias: "调度声明", Type: "object", Required: false, Description: "调度频率和同步方式 — 仅 supply.kind=sourced 时有效"},
			{Name: "supply.schedule.frequency", Alias: "调度频率", Type: "enum", Required: false, Description: "数据刷新频率", EnumValues: []string{"realtime", "5min", "15min", "hourly", "6h", "daily", "weekly"}},
			{Name: "supply.schedule.sync_mode", Alias: "同步方式", Type: "enum", Required: false, Description: "增量/全量 — 仅 shape=point 时有效", EnumValues: []string{"incremental", "full"}},
			{Name: "carrier", Alias: "承载方式", Type: "enum", Required: false, Description: "inline=注册表内联事实；ref=不透明引用；query=按需联邦查询", EnumValues: []string{"inline", "ref", "query"}, DefaultValue: "inline"},
			{Name: "binding_ref", Alias: "存储绑定", Type: "string", Required: false, Description: "ref/query 特征引用的部署中立 StorageBinding", RefTarget: "storage_binding"},
			{Name: "shape", Alias: "值形态", Type: "enum", Required: false, Description: "点值/窗口/时序引用/对象引用", EnumValues: []string{"point", "windowed", "series_ref", "object_ref"}},
			{Name: "projections", Alias: "消费投影", Type: "array", Required: false, Description: "该特征进入 graph/search/vector/timeseries/object 投影的声明"},
			{Name: "asset_meta", Alias: "资产元数据", Type: "object", Required: false, Description: "type=asset_set 时必填 — 子属性/存储约定/管线配置"},
			{Name: "asset_meta.media_type", Alias: "媒体类型", Type: "enum", Required: false, Description: "决定走哪条预处理管线", EnumValues: []string{"image", "document", "audio_video"}},
			{Name: "asset_meta.sub_properties", Alias: "子属性", Type: "array", Required: false, Description: "子属性定义列表（key/label/description/required）"},
			{Name: "asset_meta.convention", Alias: "存储约定", Type: "object", Required: false, Description: "路径模式/文件模式/上限/格式白名单"},
			{Name: "asset_meta.pipeline", Alias: "管线配置", Type: "object", Required: false, Description: "预处理管线模板引用 + 参数覆盖"},
			{Name: "searchable", Alias: "可搜索", Type: "bool", Required: false, Description: "是否进入 OAG 搜索索引"},
			{Name: "filterable", Alias: "可过滤", Type: "bool", Required: false, Description: "是否支持 OAG 过滤"},
			{Name: "sortable", Alias: "可排序", Type: "bool", Required: false, Description: "是否支持 OAG 排序"},
			{Name: "vectorized", Alias: "向量化", Type: "bool", Required: false, Description: "是否进入向量索引"},
			{Name: "validation", Alias: "校验规则", Type: "object", Required: false, Description: "值的校验约束（min/max/pattern/enum/plasticity）"},
		},
		References: []MetaRefDef{
			{Field: "binding_ref", Target: "storage_binding", Cardinality: "1:1", Description: "外部承载特征由一个逻辑存储绑定解析"},
		},
		Constraints: []string{
			"supply.kind 决定值的变更权威来源",
			"carrier=inline 的值由对象注册表承载；carrier=ref/query 必须通过 binding_ref 闭合到 StorageBinding",
			"StorageBinding 只保存逻辑 connector_ref 与 locator，不保存 endpoint 或凭据",
			"temporality.mode=bitemporal 时 valid_time_field 与 recorded_at_field 必填",
			"投影是可重建副本，不改变特征事实的权威来源",
			"validation.plasticity 控制 Agent 对规则的可挑战程度(rigid/firm/elastic)",
			"scope=type 时: type 必须为 string, carrier=inline, shape=point, supply.kind∈{sourced,declared}",
			"type=asset_set 时: asset_meta 必填, carrier=ref, shape=object_ref, scope=instance",
			"supply.schedule 仅 supply.kind=sourced 时有效; shape=series_ref 时 sync_mode 无意义",
		},
	}
}

// propertyMetaDef 保留旧 UI/API 的 Property 元模型名称；新的建模界面应
// 优先展示 Feature。
func propertyMetaDef() MetaModelDef {
	definition := featureMetaDef()
	definition.Name = "property"
	definition.Alias = "属性（兼容）"
	definition.Description = "FeatureDef 的兼容名称；旧 properties 写法加载后归一为对象特征"
	return definition
}

// storageBindingMetaDef StorageBinding 元模型的自描述。
func storageBindingMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "storage_binding",
		Alias:       "特征存储绑定",
		Description: "把对象特征路由到外部存储连接器的部署中立契约，与采集 SourceMapping 分离",
		Category:    MetaCategoryInert,
		Fields: []MetaFieldDef{
			{Name: "ref", Alias: "绑定标识", Type: "string", Required: true, Description: "版本快照内唯一的逻辑引用"},
			{Name: "entity_type", Alias: "对象类型", Type: "string", Required: true, Description: "绑定所属对象类型", RefTarget: "entity_type"},
			{Name: "feature", Alias: "对象特征", Type: "string", Required: true, Description: "绑定所属特征", RefTarget: "feature"},
			{Name: "connector_ref", Alias: "连接器引用", Type: "string", Required: true, Description: "运行时注入的逻辑连接器名，不是 endpoint"},
			{Name: "locator", Alias: "逻辑定位", Type: "map", Required: false, Description: "measurement/bucket/index/collection 等非敏感定位参数"},
			{Name: "freshness", Alias: "新鲜度", Type: "string", Required: false, Description: "查询可接受的新鲜度目标"},
			{Name: "consistency", Alias: "一致性", Type: "enum", Required: false, Description: "读取一致性要求", EnumValues: []string{"strong", "snapshot", "eventual"}},
			{Name: "capabilities", Alias: "能力", Type: "array", Required: false, Description: "连接器必须提供的 filter/range/vector/content 等能力"},
		},
		References: []MetaRefDef{
			{Field: "entity_type", Target: "entity_type", Cardinality: "N:1", Description: "多个特征绑定可属于同一对象类型"},
			{Field: "feature", Target: "feature", Cardinality: "1:1", Description: "每个外部特征在一个快照中只有一个绑定"},
		},
		Constraints: []string{
			"(entity_type, feature) 在一个快照内唯一",
			"目标特征的 binding_ref 必须反向引用本 ref",
			"connector_ref 与 locator 不得包含 endpoint、token、password 或 secret",
		},
	}
}

// relationMetaDef Relation 元模型的自描述
func relationMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "relation",
		Alias:       "关系",
		Description: "两个实体类型之间的结构性关联 — 声明方向、数量关系及双向语义",
		Category:    MetaCategoryReasoning,
		Fields: []MetaFieldDef{
			{Name: "type", Alias: "关系类型", Type: "string", Required: true, Description: "关系类型标识"},
			{Name: "alias", Alias: "关系名称", Type: "string", Required: true, Description: "中文名称"},
			{Name: "link_kind", Alias: "关系性质", Type: "enum", Required: false, Description: "客观商业事实连接 vs 纯规则派生风险线索边", EnumValues: []string{"domain_fact", "derived_clue"}, DefaultValue: "domain_fact"},
			{Name: "source_entity", Alias: "源实体或接口", Type: "string", Required: false, Description: "关系起始端 EntityType 或多态 Interface", RefTarget: "entity_type|interface"},
			{Name: "source_types", Alias: "联合源类型", Type: "array", Required: false, Description: "受控多态起始端类型集合(与 source_entity 二选一)"},
			{Name: "target_entity", Alias: "目标实体或接口", Type: "string", Required: false, Description: "关系终止端 EntityType 或多态 Interface", RefTarget: "entity_type|interface"},
			{Name: "target_types", Alias: "联合目标类型", Type: "array", Required: false, Description: "受控多态终止端类型集合(与 target_entity 二选一)"},
			{Name: "cardinality", Alias: "数量关系", Type: "enum", Required: true, Description: "从起点到终点的数量关系", EnumValues: []string{"1:1", "1:N", "N:1", "M:N"}},
			{Name: "direction", Alias: "方向", Type: "enum", Required: true, Description: "关系方向", EnumValues: []string{"directed", "undirected", "bidirectional"}},
			{Name: "forward_label", Alias: "正向名称", Type: "string", Required: true, Description: "从起点访问终点的业务名称"},
			{Name: "reverse_label", Alias: "反向名称", Type: "string", Required: true, Description: "从终点访问起点的业务名称"},
			{Name: "identity_props", Alias: "多边区分属性", Type: "array", Required: false, Description: "同一对主体间区分多期/多角色/多合同边的业务属性名列表"},
			{Name: "truth_policy", Alias: "真值融合策略", Type: "object", Required: false, Description: "边级权威顺位、跨源孰高对账与强制真人确权(如实控人认定)"},
			{Name: "discovery", Alias: "发现方式", Type: "object", Required: false, Description: "关系如何被发现（显式声明/推导/AI发现）"},
			{Name: "derivation", Alias: "推导规则", Type: "object", Required: false, Description: "从属性值推导关系的规则"},
			{Name: "properties", Alias: "关系属性", Type: "array", Required: false, Description: "关系自身携带的属性(支持 struct_ref 内嵌结构体)"},
			{Name: "projections", Alias: "消费投影", Type: "array", Required: false, Description: "关系是否进入 graph 等可重建投影"},
		},
		References: []MetaRefDef{
			{Field: "source_entity", Target: "entity_type", Cardinality: "N:1", Description: "多个关系可从同一领域实体出发"},
			{Field: "source_entity", Target: "interface", Cardinality: "N:1", Description: "多个关系可从同一多态业务接口出发"},
			{Field: "target_entity", Target: "entity_type", Cardinality: "N:1", Description: "多个关系可指向同一领域实体"},
			{Field: "target_entity", Target: "interface", Cardinality: "N:1", Description: "多个关系可指向同一多态业务接口"},
		},
		Constraints: []string{
			"source_entity/source_types 和 target_entity/target_types 必须闭合到已定义的 EntityType 或 InterfaceDef",
			"identity_props 必须引用关系已声明的 properties",
			"link_kind=derived_clue 时仅允许规则推导，禁止人工直接建边",
			"derivation.mode 为 property_match 时需要 source_property 和 target_property",
		},
	}
}

// logicMetaDef Logic(事理) 元模型的自描述
func logicMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "logic",
		Alias:       "事理",
		Description: "本体里做判断的知识单元 — AI-native: Intent是一等真相, Expression是结晶",
		Category:    MetaCategoryReasoning,
		Fields: []MetaFieldDef{
			{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "事理唯一ID"},
			{Name: "name", Alias: "名称", Type: "string", Required: true, Description: "事理名称"},
			{Name: "version", Alias: "版本", Type: "string", Required: false, Description: "Logic 实现版本"},
			{Name: "status", Alias: "状态", Type: "string", Required: false, Description: "Logic 资产治理状态"},
			{Name: "intent", Alias: "判断意图", Type: "string", Required: true, Description: "自然语言判断意图 — 一等真相"},
			{Name: "logic_type", Alias: "事理类型", Type: "enum", Required: true, Description: "事理的分类;calculation 已弃用,纯计算归 FunctionSpec", EnumValues: []string{"validation", "inference", "risk", "trigger", "constraint", "calculation"}},
			{Name: "supply", Alias: "来历轴", Type: "object", Required: true, Description: "事理知识由谁供给: declared/expert/learned/sourced"},
			{Name: "resolution", Alias: "裁决方式", Type: "object", Required: true, Description: "如何做出判断: reasoning(基线)/deterministic(结晶)/hybrid/model/orchestrated"},
			{Name: "implementation", Alias: "实现形态", Type: "string", Required: false, Description: "expression/decision_table/pipeline/sort 等运行实现"},
			{Name: "expression", Alias: "确定性表达式", Type: "string", Required: false, Description: "Intent 稳定后结晶出的确定性表达式"},
			{Name: "inputs", Alias: "函数输入", Type: "array", Required: false, Description: "类型化 Logic Function 输入契约"},
			{Name: "output", Alias: "函数输出", Type: "object", Required: false, Description: "类型化 Logic Function 返回契约"},
			{Name: "model_ref", Alias: "模型引用", Type: "string", Required: false, Description: "resolution=model 时引用的 ModelVersionDef", RefTarget: "model_version"},
			{Name: "workflow_ref", Alias: "工作流引用", Type: "string", Required: false, Description: "resolution=orchestrated 时引用的运行时 Workflow"},
			{Name: "applies_to", Alias: "作用实体或接口", Type: "string", Required: true, Description: "该事理作用于哪个 EntityType 或多态 Interface;constraint 可空", RefTarget: "entity_type|interface"},
			{Name: "governs", Alias: "治理目标", Type: "array", Required: false, Description: "受本条约束的 Action/Journey ID"},
			{Name: "strength", Alias: "约束强度", Type: "enum", Required: false, Description: "hard/firm/soft/advisory", EnumValues: []string{"hard", "firm", "soft", "advisory"}},
			{Name: "effective_from", Alias: "生效起点", Type: "string", Required: false, Description: "ISO 8601 生效时点"},
			{Name: "effective_until", Alias: "失效时点", Type: "string", Required: false, Description: "ISO 8601 失效时点"},
			{Name: "approver_role", Alias: "审批角色", Type: "string", Required: false, Description: "strength=firm 时可审批覆盖本条的角色"},
			{Name: "trigger_on", Alias: "触发条件", Type: "string", Required: false, Description: "何时触发该事理评估"},
			{Name: "action_ref", Alias: "行动引用", Type: "string", Required: false, Description: "裁决后触发的行动", RefTarget: "action"},
		},
		References: []MetaRefDef{
			{Field: "applies_to", Target: "entity_type", Cardinality: "N:1", Description: "多条事理可作用于同一实体"},
			{Field: "applies_to", Target: "interface", Cardinality: "N:1", Description: "多条事理可作用于同一多态接口"},
			{Field: "model_ref", Target: "model_version", Cardinality: "N:1", Description: "多条事理可引用同一模型"},
			{Field: "action_ref", Target: "action", Cardinality: "1:1", Description: "裁决后可触发一个行动"},
		},
		Constraints: []string{
			"intent 必填 — 是事理的一等真相，expression 只是结晶产物",
			"resolution.kind=deterministic 时 expression 必须有值",
			"resolution.kind=model 时 model_ref 必须有值",
			"supply.kind=expert 时 descriptor 应包含专家归属信息",
			"logic_type=constraint 承载治理约束(原 Policy 条款),须有 applies_to、scope 或 governs 之一",
			"governs 必须闭合到已声明的 Action 或 Journey",
		},
	}
}

// policyMetaDef Policy 元模型的自描述。
func policyMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "policy",
		Alias:       "策略包",
		Description: "治理 Logic 的发布分组 — 不是语义原语,约束条款本身是 constraint 类 Logic",
		Category:    MetaCategoryGovernance,
		Fields: []MetaFieldDef{
			{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "Policy 唯一 ID"},
			{Name: "name", Alias: "名称", Type: "string", Required: true, Description: "Policy 名称"},
			{Name: "version", Alias: "版本", Type: "string", Required: false, Description: "Policy 版本"},
			{Name: "status", Alias: "状态", Type: "string", Required: false, Description: "Policy 资产治理状态"},
			{Name: "domain", Alias: "所属领域", Type: "string", Required: false, Description: "Policy 的领域语义所有权"},
			{Name: "logic_refs", Alias: "成员事理", Type: "array", Required: true, Description: "包内治理 Logic 的 ID", RefTarget: "logic"},
		},
		References: []MetaRefDef{
			{Field: "logic_refs", Target: "logic", Cardinality: "N:M", Description: "策略包按发布需要分组治理 Logic"},
		},
		Constraints: []string{
			"id、name 和至少一条 logic_refs 必填",
			"logic_refs 必须闭合到已声明的 Logic",
			"PolicyPack 不承载语义,只做命名、版本和成员清单",
		},
	}
}

// actionMetaDef Action 元模型的自描述
func actionMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "action",
		Alias:       "行动",
		Description: "修复意图元模型 — 声明本体语义下的改进意图，由 Workspace 工具层承载执行",
		Category:    MetaCategoryReasoning,
		Fields: []MetaFieldDef{
			{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "行动唯一ID"},
			{Name: "name", Alias: "名称", Type: "string", Required: true, Description: "行动名称"},
			{Name: "alias", Alias: "别名", Type: "string", Required: false, Description: "中文别名"},
			{Name: "skill_ref", Alias: "技能引用", Type: "object", Required: true, Description: "关联的运行时技能（Workspace 工具层提供执行）"},
			{Name: "target_entity", Alias: "目标实体或接口", Type: "string", Required: true, Description: "行动作用的 EntityType 或多态 Interface", RefTarget: "entity_type|interface"},
			{Name: "parameters", Alias: "参数", Type: "array", Required: false, Description: "行动执行所需参数"},
			{Name: "preconditions", Alias: "前置条件", Type: "array", Required: false, Description: "执行前必须满足的条件"},
			{Name: "effects", Alias: "效果", Type: "array", Required: false, Description: "执行后产生的效果声明"},
			{Name: "governance", Alias: "治理", Type: "object", Required: false, Description: "审批和审计控制"},
		},
		References: []MetaRefDef{
			{Field: "target_entity", Target: "entity_type", Cardinality: "N:1", Description: "多个行动可针对同一实体"},
			{Field: "target_entity", Target: "interface", Cardinality: "N:1", Description: "多个行动可针对同一多态接口"},
			{Field: "skill_ref.skill_id", Target: "(workspace_tool)", Cardinality: "1:1", Description: "行动映射到 Workspace 工具层的一个 tool"},
		},
		Constraints: []string{
			"skill_ref.runtime_owner 声明谁负责执行(harvest/claw/external)",
			"preconditions 与 EntityType.Affordances 联动 — 两者取交集决定可用性",
			"governance.requires_approval=true 时需人工审批才能执行",
		},
	}
}

// eventTypeMetaDef EventType 元模型的自描述
func eventTypeMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "event_type",
		Alias:       "事件类型",
		Description: "无状态声明 — 定义'什么事可以发生'，事件发生可触发 Task 创建",
		Category:    MetaCategoryReasoning,
		Fields: []MetaFieldDef{
			{Name: "name", Alias: "名称", Type: "string", Required: true, Description: "事件类型标识"},
			{Name: "alias", Alias: "别名", Type: "string", Required: false, Description: "中文别名"},
			{Name: "category", Alias: "分类", Type: "string", Required: true, Description: "事件分类"},
			{Name: "related_entities", Alias: "关联实体", Type: "array", Required: false, Description: "事件涉及的实体类型及角色"},
			{Name: "properties", Alias: "事件属性", Type: "array", Required: false, Description: "事件实例携带的属性"},
			{Name: "triggers", Alias: "触发动作", Type: "array", Required: false, Description: "事件发生后触发的动作列表"},
		},
		References: []MetaRefDef{
			{Field: "related_entities[].entity_type", Target: "entity_type", Cardinality: "N:M", Description: "事件可关联多个实体类型"},
		},
		Constraints: []string{
			"EventType 是无状态声明，不是执行容器 — Task 才是有状态的",
			"事件发生(Event Instance) → 可能创建 Workspace Task",
			"triggers[] 中的条目指向 LogicDef 或 ActionDef",
		},
	}
}

// interfaceMetaDef Interface 元模型的自描述
func interfaceMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "interface",
		Alias:       "多态业务接口",
		Description: "跨实体类型的多态业务契约 — 可直接作为 Relation 端点、Logic 作用目标与报告受控表绑定源，避免按角色拆实体",
		Category:    MetaCategoryReasoning,
		Fields: []MetaFieldDef{
			{Name: "name", Alias: "名称", Type: "string", Required: true, Description: "接口标识(不得与 EntityType 重名)"},
			{Name: "alias", Alias: "别名", Type: "string", Required: false, Description: "中文别名"},
			{Name: "shared_properties", Alias: "共享属性", Type: "array", Required: false, Description: "接口声明的统一共享属性"},
			{Name: "implementations", Alias: "实现实体", Type: "array", Required: false, Description: "实现该接口的实体类型及属性绑定列表"},
		},
		References: []MetaRefDef{
			{Field: "implementations[].entity_type", Target: "entity_type", Cardinality: "1:N", Description: "一个多态接口被多个领域实体实现"},
		},
		Constraints: []string{
			"接口名称不得与任何已声明的 EntityType 重名",
			"implementations[].entity_type 必须是已声明的 EntityType",
			"implementations[].property_bindings 必须覆盖接口必填共享属性并闭合到实现实体的具体属性",
		},
	}
}

// hypothesisMetaDef Hypothesis 元模型的自描述
func hypothesisMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "hypothesis",
		Alias:       "假设",
		Description: "假设与验证元模型 — 记录待验证的业务假说及其验证路径",
		Category:    MetaCategoryGovernance,
		Fields: []MetaFieldDef{
			{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "假设唯一ID"},
			{Name: "statement", Alias: "陈述", Type: "string", Required: true, Description: "假设的自然语言陈述"},
			{Name: "status", Alias: "状态", Type: "enum", Required: true, Description: "验证状态", EnumValues: []string{"proposed", "testing", "confirmed", "refuted"}},
			{Name: "verification_method", Alias: "验证方法", Type: "string", Required: false, Description: "如何验证该假设"},
			{Name: "action_id", Alias: "关联行动", Type: "string", Required: false, Description: "验证后触发的行动", RefTarget: "action"},
		},
		References: []MetaRefDef{
			{Field: "action_id", Target: "action", Cardinality: "1:1", Description: "验证通过后可触发行动"},
		},
		Lifecycle: &MetaLifecycle{
			States:      []string{"proposed", "testing", "confirmed", "refuted"},
			InitState:   "proposed",
			Transitions: []string{"proposed→testing", "testing→confirmed", "testing→refuted"},
		},
		Constraints: []string{
			"confirmed 的假设可通过 sandbox.Commit 固化为正式 LogicDef",
		},
	}
}

// modelVersionMetaDef ModelVersion 元模型的自描述
func modelVersionMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "model_version",
		Alias:       "模型版本",
		Description: "外部 AI 模型的版本登记 — 只登记 artifact 和评测证据，不管理 API/routing",
		Category:    MetaCategoryGovernance,
		Fields: []MetaFieldDef{
			{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "模型版本唯一ID"},
			{Name: "name", Alias: "名称", Type: "string", Required: true, Description: "模型名称"},
			{Name: "provider", Alias: "供应商", Type: "string", Required: true, Description: "模型提供方"},
			{Name: "model_type", Alias: "模型类型", Type: "string", Required: true, Description: "模型用途分类"},
			{Name: "version", Alias: "版本号", Type: "string", Required: false, Description: "语义版本"},
			{Name: "artifact_uri", Alias: "产物URI", Type: "string", Required: false, Description: "模型文件地址"},
			{Name: "capability_profiles", Alias: "能力画像", Type: "array", Required: false, Description: "模型在不同场景下的能力评估"},
			{Name: "evaluation_evidence", Alias: "评测证据", Type: "array", Required: false, Description: "评测报告引用"},
			{Name: "status", Alias: "状态", Type: "enum", Required: true, Description: "上线状态", EnumValues: []string{"draft", "evaluating", "active", "deprecated"}},
		},
		Lifecycle: &MetaLifecycle{
			States:      []string{"draft", "evaluating", "active", "deprecated"},
			InitState:   "draft",
			Transitions: []string{"draft→evaluating", "evaluating→active", "active→deprecated"},
		},
		Constraints: []string{
			"不管理 API key/endpoint/retry/routing — 那是运行时 infra 职责",
			"capability_profiles 按 (task_type, entity_types) 维度评估",
		},
	}
}

// sourceMappingMetaDef SourceMapping 元模型的自描述
func sourceMappingMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "source_mapping",
		Alias:       "数据源绑定",
		Description: "技术数据源到业务属性的映射桥梁 — N个技术字段聚合成业务对象的关键机制",
		Category:    MetaCategoryInert,
		Fields: []MetaFieldDef{
			{Name: "key", Alias: "标识", Type: "string", Required: true, Description: "供给者标识(如 crm_api, erp_db, m01_license)"},
			{Name: "binds_entity", Alias: "绑定实体", Type: "string", Required: true, Description: "绑定到哪个实体类型", RefTarget: "entity_type"},
			{Name: "field_map", Alias: "字段映射", Type: "map", Required: false, Description: "源字段→本实体属性key的直接映射"},
			{Name: "field_proofs", Alias: "证明力分层映射", Type: "map", Required: false, Description: "区分 direct_proof(直接证明) / clue_only(跨材料线索) / artifact_metadata(文件自身元数据)"},
			{Name: "identity_map", Alias: "身份映射", Type: "map", Required: false, Description: "用哪些源字段认领本实体实例"},
		},
		References: []MetaRefDef{
			{Field: "binds_entity", Target: "entity_type", Cardinality: "N:1", Description: "多个数据源可绑定同一实体"},
		},
		Constraints: []string{
			"field_map 的 value 必须是 binds_entity 的 properties key — 不得跨实体",
			"一个 SourceMapping 只能绑定一个实体(单对象约束)",
			"这是 Workspace 数据层(技术元数据) 与 Harvest 本体层(业务聚合) 的桥梁",
		},
	}
}

// affordanceMetaDef Affordance 元模型的自描述
func affordanceMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "affordance",
		Alias:       "可行动性",
		Description: "某个 Action 在什么条件下对某实体可用 — Agent 行为的准入控制",
		Category:    MetaCategoryInert,
		Fields: []MetaFieldDef{
			{Name: "action", Alias: "关联行动", Type: "string", Required: true, Description: "对应的 Action ID", RefTarget: "action"},
			{Name: "available_when", Alias: "可用条件", Type: "array", Required: true, Description: "满足时 Action 可被触发的条件列表"},
			{Name: "unavailable_when", Alias: "不可用条件", Type: "array", Required: false, Description: "满足时 Action 被阻止，附带原因"},
			{Name: "risk_level", Alias: "风险等级", Type: "string", Required: false, Description: "执行该行动的风险等级"},
			{Name: "human_approval", Alias: "需人工审批", Type: "bool", Required: false, Description: "是否需要人工确认才能执行"},
		},
		References: []MetaRefDef{
			{Field: "action", Target: "action", Cardinality: "N:1", Description: "多个 Affordance 可指向同一 Action(不同条件下)"},
		},
		Constraints: []string{
			"Affordance 住在 EntityType.affordances[] 里，是实体粒度的准入控制",
			"available_when 和 Action.preconditions 取交集决定最终可用性",
		},
	}
}

// evidenceNodeMetaDef EvidenceNode 元模型的自描述（已废弃出商业推理图，防止切片物化爆炸）
func evidenceNodeMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "evidence_node",
		Alias:       "证据节点(已废弃)",
		Description: "[Deprecated] 旧版原文块图节点定义 — 严肃核验业务严禁将切片物化进商业图谱，请改用内嵌 SourceAnchor Struct 与作业空间 DocumentArtifact",
		Category:    MetaCategoryInert,
		Fields: []MetaFieldDef{
			{Name: "id", Alias: "标识", Type: "string", Required: true, Description: "证据节点唯一 ID"},
			{Name: "name", Alias: "名称", Type: "string", Required: true, Description: "人可读名称"},
			{Name: "alias", Alias: "别名", Type: "string", Required: false, Description: "中文别名"},
			{Name: "description", Alias: "描述", Type: "string", Required: false, Description: "节点用途说明"},
			{Name: "content_type", Alias: "内容类型", Type: "enum", Required: true, Description: "原文块类型", EnumValues: []string{"text", "table", "title", "image_desc"}},
		},
		Constraints: []string{
			"Deprecated: L3_HIGH_RISK_DECISION 风险档模型包严禁声明 evidence_nodes，防止切片节点淹没商业关系图谱",
			"原件页码、坐标框、字面摘录与回读状态统一由内嵌 SourceAnchor Struct 承载",
		},
	}
}

// structTypeMetaDef StructType 强类型复合值结构体元模型自描述
func structTypeMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "struct_type",
		Alias:       "复合值结构体",
		Description: "无独立全局主键、内嵌于属性或关系边中的强类型数据包 — 零 JOIN 读写、不污染商业图谱且直接参与 CEL/事理推理",
		Category:    MetaCategoryInert,
		Fields: []MetaFieldDef{
			{Name: "alias", Alias: "别名", Type: "string", Required: true, Description: "结构体中文名称"},
			{Name: "description", Alias: "描述", Type: "string", Required: false, Description: "结构体业务语义说明"},
			{Name: "builtin", Alias: "平台内建", Type: "bool", Required: false, Description: "是否为平台预置标准结构体(SourceAnchor/CandidateClaim/ProvenanceShell/Money/DateRange)"},
			{Name: "fields", Alias: "子字段集合", Type: "map", Required: true, Description: "强类型子字段契约 map[key]StructFieldDef"},
		},
		References: []MetaRefDef{
			{Field: "fields[].struct_ref", Target: "struct_type", Cardinality: "N:1", Description: "结构体子字段可组合嵌套其他非循环结构体"},
		},
		Constraints: []string{
			"结构体没有独立业务全局主键，不生成商业图谱顶点",
			"自定义 struct_types 不得覆写平台内建的 SourceAnchor / CandidateClaim / ProvenanceShell / Money / DateRange",
			"严禁出现直接或间接的循环嵌套(A -> B -> A)",
		},
	}
}

// materialSpecMetaDef MaterialSpec 标准收件材料目录项自描述
func materialSpecMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "material_spec",
		Alias:       "标准收件材料",
		Description: "行业核验业务的标准收件材料编码契约(如 M01~M78) — 统一约束时效上限、权威等级与收件槽引用",
		Category:    MetaCategoryInert,
		Fields: []MetaFieldDef{
			{Name: "code", Alias: "材料编码", Type: "string", Required: true, Description: "标准材料唯一编码(如 M01, M38)"},
			{Name: "name", Alias: "材料名称", Type: "string", Required: true, Description: "人可读标准材料名称"},
			{Name: "category", Alias: "材料分类", Type: "string", Required: false, Description: "收件目录分组"},
			{Name: "max_age_days", Alias: "时效上限(天)", Type: "int", Required: false, Description: "超过该天数自动触发过期缺口(如企业征信 30 天)"},
			{Name: "authority_level", Alias: "权威层级", Type: "string", Required: false, Description: "法定证照/审计报告/纳税申报/自编台账等权威分级"},
		},
		Constraints: []string{
			"code 在包内全局唯一，max_age_days 必须 >= 0",
		},
	}
}

// slotProfileMetaDef SlotProfile 收件清单与核查画像自描述
func slotProfileMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "slot_profile",
		Alias:       "收件与核查画像",
		Description: "按领域实体、多态接口、激活属性组或关系边角色自动派发必收材料槽与专属核查事理，无需为角色拆分子实体",
		Category:    MetaCategoryGovernance,
		Fields: []MetaFieldDef{
			{Name: "id", Alias: "画像标识", Type: "string", Required: true, Description: "收件核查画像唯一 ID"},
			{Name: "name", Alias: "名称", Type: "string", Required: true, Description: "画像名称"},
			{Name: "target_kind", Alias: "挂载目标类别", Type: "enum", Required: true, Description: "画像触发载体类型", EnumValues: []string{"entity", "interface", "property_group", "relation_role"}},
			{Name: "target_ref", Alias: "挂载目标引用", Type: "string", Required: true, Description: "目标 EntityType / Interface / EntityType.GroupKey / RelationType"},
			{Name: "relation_endpoint", Alias: "关系端点", Type: "enum", Required: false, Description: "target_kind=relation_role 时指定 source 或 target", EnumValues: []string{"source", "target"}},
			{Name: "role_filter", Alias: "角色过滤条件", Type: "string", Required: false, Description: "关系边属性过滤条件"},
			{Name: "required_materials", Alias: "必收材料清单", Type: "array", Required: false, Description: "必收材料编码列表", RefTarget: "material_spec"},
			{Name: "optional_materials", Alias: "选收材料清单", Type: "array", Required: false, Description: "条件选收材料编码列表", RefTarget: "material_spec"},
			{Name: "logic_refs", Alias: "专属核查事理", Type: "array", Required: false, Description: "自动派发执行的核查事理列表", RefTarget: "logic"},
		},
		References: []MetaRefDef{
			{Field: "required_materials", Target: "material_spec", Cardinality: "N:M", Description: "画像引用标准必收材料目录"},
			{Field: "logic_refs", Target: "logic", Cardinality: "N:M", Description: "画像绑定专属核查事理"},
		},
		Constraints: []string{
			"target_ref 必须闭合到对应 target_kind 已声明的目标定义",
			"当包声明了 material_catalog 时，required_materials 与 optional_materials 必须闭合到目录编码",
			"logic_refs 必须闭合到已声明的 LogicDef",
		},
	}
}

// operationalSpecMetaDef OperationalSpec 平台作业运营对象空间自描述
func operationalSpecMetaDef() MetaModelDef {
	return MetaModelDef{
		Name:        "operational_spec",
		Alias:       "作业运营对象空间",
		Description: "平台标准作业运营对象（DDCase/DocumentArtifact/IssueAlert/ChangeProposal）治理声明 — 与客户商业图谱物理分仓，受控变更提案为唯一写门禁",
		Category:    MetaCategoryGovernance,
		Fields: []MetaFieldDef{
			{Name: "case_policy", Alias: "案卷治理", Type: "object", Required: false, Description: "尽调案卷租户/支行机构隔离与异人职责分离(SoD)契约"},
			{Name: "artifact_policy", Alias: "收件原件治理", Type: "object", Required: false, Description: "收件文档生命周期、材料目录强制与跨案复用授权契约"},
			{Name: "issue_policy", Alias: "预警与问题单治理", Type: "object", Required: false, Description: "风险/核查问题单三层条款绑定、特批豁免角色白名单与豁免率阈值契约"},
			{Name: "proposal_policy", Alias: "受控变更提案治理", Type: "object", Required: false, Description: "唯一写门禁与真人签批确权关系/属性清单契约"},
		},
		Constraints: []string{
			"DDCase/DocumentArtifact/IssueAlert/ChangeProposal 为平台保留类型名，领域 EntityTypes 不得同名遮蔽",
			"作业运营对象单向引用领域业务对象，物理禁入客户商业关系图谱(onto_graph)",
			"L3_HIGH_RISK_DECISION 下 EnforceProposalWriteGate 与 RequireSoDReviewer 强制 Fail-Closed 开启",
		},
	}
}

# ResponsibilityEvidencePacket

```json
{
  "schema_version": "responsibility-evidence-runtime/1.0",
  "case_id": "string",
  "work_items": [
    {
      "work_item_id": "string",
      "obligation_text": "逐字原文",
      "intent": [{"text": "来文原词", "concept_id": "intent:L1-01|null"}],
      "actions": [{"text": "来文原词", "concept_id": "action:E06|null"}],
      "objects": [{"text": "来文原词", "type": "项目|null", "concept_id": "domain:012|null"}],
      "scopes": [{"text": "来文原词", "concept_id": "domain:012|event:01-01|null"}],
      "requested_change": [{
        "text": "来文中表达变化的原词",
        "target": "发生变化的对象|null",
        "change_type": "新增|扩展|改造|修复|治理|维持|终止|其他|null",
        "change_dimensions": ["规模|功能|用途|状态|质量|合规性|信息完整性|其他"],
        "normalization_status": "matched|unmapped"
      }],
      "purpose": "原文明确表达的办理目的|null",
      "deliverables": [{"text": "来文原词", "artifact_type": "string|null"}],
      "modality": "required|conditional|informational|aspirational|unknown",
      "process_stage": ["谋划|申报|立项审批|投资计划|实施|监督检查|验收|运营养护|整改|材料汇总|正式报送|正式答复|unknown"],
      "actors": [
        {
          "text": "原文写法",
          "normalized_unit": "简称|null",
          "relation_hint": "lead|co|joint|null",
          "identity_only": false,
          "evidence_refs": [{"locator": "正文:起-止", "quote": "点名单位及其关系的逐字引文"}]
        }
      ],
      "jurisdiction": ["福田区|具体街道|全市|各区|市级成员单位|null"],
      "constraints": {
        "procedure": ["原文明示的程序要求"],
        "joint_requirements": ["会同、配合、联合办理要求"],
        "funding_investment": ["政府投资|社会投资|财政资金|专项债|预算资金|资金申请"],
        "other": ["其他原文约束"]
      },
      "deadline": [{"text": "原文时限", "subject": "责任主体|null", "handoff": "接收方|null"}],
      "applicability_status": "current_required|current_conditional|informational|historical|aspirational|unknown",
      "unmapped_terms": [],
      "evidence_refs": [{"locator": "正文:起-止", "quote": "逐字引文"}]
    }
  ],
  "background_items": [],
  "document_deadlines": ["来文里的时限原词"],
  "missing_facts": []
}
```

约束：

## 原文保真

- `obligation_text` 与 `quote` 必须与原文逐字一致，不得改写、compress 或补全。
- `actions[].text` / `objects[].text` / `deliverables[].text` 必须是**来文里的原词**，
  不得填概念清单里的概念名称。写「制定方案/政策/措施」而原文是「制定排查整治工作方案」
  即违约——那是把菜单抄回来，不是抽取。
- `locator` 用输入段落标注里的 `@正文:起-止`，不要自造「正文第一条」这类描述。
- `requested_change[].text` 同样必须是原词，允许出现分类表之外的表达。
  无法可靠归一时保留 `text`，将 `change_type` 置为 `null`、
  `normalization_status` 置为 `unmapped`，并把原词加入 `unmapped_terms`。

## 逐项精确，禁止灌文档主题

- `objects` 只填**该项真实涉及**的对象。文档级主题不得灌进每一项：
  「请区财政局按程序做好整治资金保障」的对象是资金，不是老旧小区。
- 每项 `objects` 不超过 2 条，`actions` 不超过 3 条。抽不出就留空，不要凑数。
- 同一组 `objects` 出现在全部 work_item 上是明确的过度抽取信号。

## 动作提取规则

- `actions` 可空。原文只有事项描述、征求意见、阅知、报告时，`actions` 留空数组。
- 「推进、落实、加强、开展、做好、抓好、强化、统筹、协调」等通用动词，
  只有在原文中带明确业务对象时才提取；没有明确对象的不提取。
- 不允许因为字段必填而补造动作。动作不是 WorkItem 的必要条件——
  有明确对象、范围或交付物的事项即使没有具体动作也是有效 WorkItem。
- 动作用于区分同一对象上的不同责任关系（编制 vs 审批 vs 保障 vs 实施），
  不是用来推断哪些部门相关。

## 什么不是 work_item

- 全文统一的时限要求（如「请各单位于X日前报送」）进 `background_items`，
  时限原词另填 `document_deadlines`。它约束上面所有事项，不是独立办理义务。
- 已完成事项、背景叙述、外部辖区事项进 `background_items`。
- 发文机关、抄送、标题、成文日期不进 `work_items`。

## 字段边界

- 每个 work_item 至少一条 `evidence_refs`；缺原文定位的事项不得进 `work_items`。
- `actions[].concept_id` / `objects[].concept_id` 必须存在于 L2 概念层；
  归一不了填 `null` 并把原词放 `unmapped_terms`。
- `actors[].normalized_unit` 只做写法归一。`relation_hint` 只能是
  `lead` / `co` / `joint` / `null`——那是语义关系，不是原文动词。
  写「牵头」「技术指导」「资金保障」这类原文词即违约。
- `identity_only: true` 表示仅被提及、不暗示承办（抄送、发文机关、汇总接收方）。
- 非 `identity_only` 的主体必须带 `evidence_refs`，引用点名该单位及其关系的原文；
  该片段可以与 `obligation_text` 相邻但不能跨越当前办理范围。
- 本契约**不含** `matched_concepts`——它由运行时从 `intent` / `actions` / `objects` / `scopes` 的
  `concept_id` 确定性推导，模型重复输出一遍只是冗余。
- `object_class` 并入 `objects[].type`，`procedure_signals` 并入 `constraints.procedure`，
  `inherited_scope` 由运行时从全文和父 WorkItem 派生，不由模型填写。
- 「形成报告/方案/清单/材料」属于 `deliverables`，不得作为
  `requested_change`；只有事项对象本身被要求发生变化时才填该字段。
- 本契约不含 `role`、`lead_units`、`co_units`。出现即违约。
- 抽不到的必填事实进 `missing_facts`，不得用空值或推测填充。


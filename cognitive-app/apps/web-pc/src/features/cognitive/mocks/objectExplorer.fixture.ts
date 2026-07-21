import type { BusinessMapEntityListContract, InstanceGraphContract, InstanceTimelineContract } from '../types'

export const OBJECT_EXPLORER_FIXTURE_TYPES: BusinessMapEntityListContract = {
  total: 6,
  items: [
    { name: 'IndicatorObservation', alias: '指标观测', domain: 'economic-analysis', domain_label: '经济运行', description: '某地区、行业、指标与统计周期下的结构化观测事实。', lifecycle_state: 'Active', lifecycle_label: 'Active', property_count: 16, relation_count: 8, source_summary: '月度报告 + 审核写入', display_config: { summary_fields: ['统计周期', '地区', '累计值', '同比增速'], primary_facts: ['累计值', '同比增速', '统计周期', '地区'], display_columns: ['统计周期', '累计值', '同比增速'] } },
    { name: 'IndicatorDefinition', alias: '指标口径', domain: 'economic-analysis', domain_label: '经济运行', description: '指标含义、单位、计算方法、适用范围与年度版本。', lifecycle_state: 'Active', lifecycle_label: 'Active', property_count: 14, relation_count: 6, source_summary: 'KOS 定义', display_config: { summary_fields: ['单位', '频率'], primary_facts: ['单位', '频率'] } },
    { name: 'Industry', alias: '行业', domain: 'economic-analysis', domain_label: '经济运行', description: '行业分类节点及其年度有效范围、上位类和对比口径。', lifecycle_state: 'Active', lifecycle_label: 'Active', property_count: 9, relation_count: 5, source_summary: '行业分类目录', display_config: { summary_fields: ['代码', '年度版本'], primary_facts: ['代码', '年度版本'] } },
    { name: 'BusinessReport', alias: '经济运行报告', domain: 'knowledge-engineering', domain_label: '知识工程', description: '报告版本、统计周期、发布状态及其结构化事实集合。', lifecycle_state: 'Active', lifecycle_label: 'Active', property_count: 13, relation_count: 9, source_summary: '文档 Pipeline', display_config: { summary_fields: ['统计周期', '发布状态'], primary_facts: ['统计周期', '发布状态'] } },
    { name: 'CauseClaim', alias: '原因分析片段', domain: 'economic-analysis', domain_label: '经济运行', description: '对指标变化原因的证据化判断，关联报告片段和对比事实。', lifecycle_state: 'Experimental', lifecycle_label: 'Experimental', property_count: 12, relation_count: 7, source_summary: '抽取 + 人工确认', display_config: { summary_fields: ['方向', '适用周期'], primary_facts: ['方向', '适用周期'] } },
    { name: 'Task', alias: '任务', domain: 'task-collaboration', domain_label: '任务协同', description: '承载下发、协同、催办、办结与责任归属的业务事项。', lifecycle_state: 'Active', lifecycle_label: 'Active', property_count: 18, relation_count: 6, source_summary: '业务系统', display_config: { summary_fields: ['责任单位', '截止日期'], primary_facts: ['责任单位', '截止日期'] } }
  ]
}

export const OBJECT_EXPLORER_FIXTURE_GRAPH: InstanceGraphContract = {
  limit: 120,
  total_nodes: 15,
  total_links: 18,
  truncated: false,
  hidden_nodes_by_type: {},
  domains: [
    { name: '经济运行', color: '', instance_count: 6 },
    { name: '知识工程', color: '', instance_count: 2 },
    { name: '任务协同', color: '', instance_count: 1 }
  ],
  relation_filters: [],
  links: [],
  nodes: [
    { id: 'T:IndicatorObservation', type: 'onto', label: '指标观测', api_name: 'IndicatorObservation', domain: '经济运行', instance_count: 3, cognition_count: 16, description: '结构化周期观测事实。' },
    { id: 'T:IndicatorDefinition', type: 'onto', label: '指标口径', api_name: 'IndicatorDefinition', domain: '经济运行', instance_count: 2, cognition_count: 14, description: '受控指标定义。' },
    { id: 'T:Industry', type: 'onto', label: '行业', api_name: 'Industry', domain: '经济运行', instance_count: 2, cognition_count: 9, description: '年度有效行业分类。' },
    { id: 'T:BusinessReport', type: 'onto', label: '经济运行报告', api_name: 'BusinessReport', domain: '知识工程', instance_count: 2, cognition_count: 13, description: '月度报告与发布版本。' },
    { id: 'T:CauseClaim', type: 'onto', label: '原因分析片段', api_name: 'CauseClaim', domain: '经济运行', instance_count: 1, cognition_count: 12, description: '带证据的变化原因判断。' },
    { id: 'T:Task', type: 'onto', label: '任务', api_name: 'Task', domain: '任务协同', instance_count: 1, cognition_count: 18, description: '任务协同业务对象。' },
    { id: 'I:obs-2026-06-gdp', type: 'inst', label: '地区生产总值 · 2026年1-6月', instance_id: 'obs-2026-06-gdp', entity_type_key: 'IndicatorObservation', entity_type: '指标观测', domain: '经济运行', quality: 'verified', health: 96, properties: [{ key: '统计周期', value: '2026年1-6月', source: '报告第 4 页 / 表 2', confidence: .99 }, { key: '地区', value: '示例区', source: '统计范围', confidence: 1 }, { key: '累计值', value: '3124.8 亿元', source: '报告第 4 页 / 表 2 / 第 3 行', confidence: .98 }, { key: '同比增速', value: '6.1%', source: '审核单 AUD-2026-0718-02', confidence: 1 }], relations: [{ direction: 'outgoing', name: '使用口径', target: '地区生产总值' }, { direction: 'outgoing', name: '来源于', target: '2026年上半年经济运行分析' }] },
    { id: 'I:obs-2026-06-retail', type: 'inst', label: '社会消费品零售总额 · 2026年1-6月', instance_id: 'obs-2026-06-retail', entity_type_key: 'IndicatorObservation', entity_type: '指标观测', domain: '经济运行', quality: 'pending_review', health: 78, properties: [{ key: '统计周期', value: '2026年1-6月', source: '报告第 7 页 / 表 5', confidence: .93 }, { key: '累计值', value: '1288.3 亿元', source: 'OCR p7:b14', confidence: .86 }, { key: '同比增速', value: '2.4%', source: 'OCR p7:b14', confidence: .88 }], relations: [{ direction: 'outgoing', name: '解释原因', target: '汽车消费承压' }] },
    { id: 'I:obs-2026-05-fixed', type: 'inst', label: '固定资产投资 · 2026年1-5月', instance_id: 'obs-2026-05-fixed', entity_type_key: 'IndicatorObservation', entity_type: '指标观测', domain: '经济运行', quality: 'verified', health: 91, properties: [{ key: '统计周期', value: '2026年1-5月', source: '报告第 3 页', confidence: .97 }, { key: '同比增速', value: '8.7%', source: '核心指标段落', confidence: .95 }], relations: [{ direction: 'outgoing', name: '使用口径', target: '固定资产投资' }] },
    { id: 'I:def-gdp', type: 'inst', label: '地区生产总值', instance_id: 'def-gdp', entity_type_key: 'IndicatorDefinition', entity_type: '指标口径', domain: '经济运行', quality: 'active', health: 99, properties: [{ key: '单位', value: '亿元', source: 'KOS Release 2026.1', confidence: 1 }, { key: '频率', value: '月度累计', source: 'KOS Release 2026.1', confidence: 1 }], relations: [{ direction: 'incoming', name: '被观测', target: '3 条指标观测' }] },
    { id: 'I:def-retail', type: 'inst', label: '社会消费品零售总额', instance_id: 'def-retail', entity_type_key: 'IndicatorDefinition', entity_type: '指标口径', domain: '经济运行', quality: 'active', health: 97, properties: [{ key: '单位', value: '亿元', source: 'KOS Release 2026.1', confidence: 1 }, { key: '频率', value: '月度累计', source: 'KOS Release 2026.1', confidence: 1 }], relations: [{ direction: 'incoming', name: '被观测', target: '1 条指标观测' }] },
    { id: 'I:industry-info', type: 'inst', label: '信息传输、软件和信息技术服务业', instance_id: 'industry-info', entity_type_key: 'Industry', entity_type: '行业', domain: '经济运行', quality: 'active', health: 98, properties: [{ key: '年度版本', value: '2026', source: '行业分类目录 2026-v2', confidence: 1 }, { key: '代码', value: 'I', source: '行业分类目录 2026-v2', confidence: 1 }], relations: [{ direction: 'outgoing', name: '上位分类', target: '第三产业' }] },
    { id: 'I:industry-finance', type: 'inst', label: '金融业', instance_id: 'industry-finance', entity_type_key: 'Industry', entity_type: '行业', domain: '经济运行', quality: 'active', health: 98, properties: [{ key: '年度版本', value: '2026', source: '行业分类目录 2026-v2', confidence: 1 }, { key: '代码', value: 'J', source: '行业分类目录 2026-v2', confidence: 1 }], relations: [{ direction: 'outgoing', name: '上位分类', target: '第三产业' }] },
    { id: 'I:report-2026-h1', type: 'inst', label: '2026年上半年经济运行分析', instance_id: 'report-2026-h1', entity_type_key: 'BusinessReport', entity_type: '经济运行报告', domain: '知识工程', quality: 'published', health: 94, properties: [{ key: '统计周期', value: '2026年1-6月', source: '文档元数据', confidence: 1 }, { key: '发布状态', value: '已发布', source: 'Release 记录', confidence: 1 }], relations: [{ direction: 'outgoing', name: '包含观测', target: '39 条指标观测' }] },
    { id: 'I:cause-667', type: 'inst', label: '汽车消费回落拖累零售增速', instance_id: 'cause-667', entity_type_key: 'CauseClaim', entity_type: '原因分析片段', domain: '经济运行', quality: 'pending_review', health: 82, properties: [{ key: '方向', value: '负向', source: '报告第 12 页第 3 段', confidence: .82 }, { key: '适用周期', value: '2026年1-6月', source: '报告上下文', confidence: .95 }], relations: [{ direction: 'outgoing', name: '解释', target: '社会消费品零售总额' }] },
    { id: 'I:task-2026-0719', type: 'inst', label: '核验上半年主要经济指标', instance_id: 'task-2026-0719', entity_type_key: 'Task', entity_type: '任务', domain: '任务协同', quality: 'active', health: 88, properties: [{ key: '责任单位', value: '数据审核组', source: '任务系统', confidence: 1 }, { key: '截止日期', value: '2026-07-22', source: '任务系统', confidence: 1 }], relations: [{ direction: 'outgoing', name: '核验对象', target: '2026年上半年经济运行分析' }] }
  ]
}

export function objectExplorerFixtureTimeline(instanceId: string, entityTypeKey: string): InstanceTimelineContract {
  return {
    instance_id: instanceId,
    entity_type_key: entityTypeKey,
    total: 3,
    next_cursor: null,
    events: [
      { id: `${instanceId}-evt-3`, type: 'property_changed', occurred_at: '2026-07-19T10:18:00Z', source: '数据审核组', title: '确认结构化事实', property_key: 'quality', previous_value: 'candidate', current_value: 'verified', evidence_refs: [{ id: 'AUD-2026-0718-02', name: '审核单', type: 'review' }] },
      { id: `${instanceId}-evt-2`, type: 'relation_added', occurred_at: '2026-07-18T08:42:00Z', source: '知识工程 Pipeline', title: '建立来源关系', relation_key: 'sourced_from', target_instance_id: 'report-2026-h1', target_label: '2026年上半年经济运行分析' },
      { id: `${instanceId}-evt-1`, type: 'asset_changed', occurred_at: '2026-07-17T03:16:00Z', source: 'document-extraction@1.4', title: '写入候选对象', asset_id: 'doc-2026-h1', file_name: '2026年上半年经济运行分析.docx', status: 'candidate' }
    ]
  }
}

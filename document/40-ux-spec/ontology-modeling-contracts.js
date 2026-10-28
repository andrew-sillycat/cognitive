/* Shared by the existing Logic catalog and the current workbench.
 * governanceGap is extracted from business-map-logic.html; keep its two bounds.
 * Property vocabulary follows ontology/schema/types.go and EntityWorkbenchPlaceholderView.vue.
 */
globalThis.OntologyModeling = Object.freeze({
  logicGovernanceGaps(l) {
    const gaps=[];
    if (!l.prohibitions?.length) gaps.push('缺禁止推理');
    if (!(l.reviewWhen || l.review_when)?.length) gaps.push('缺转人工条件');
    return gaps;
  },
  modality: [['structured','结构化'],['text','文本'],['image','图像'],['audio','音频'],['video','视频'],['timeseries','时序'],['vector','向量']],
  cardinality: [['one','单值'],['optional','可空单值'],['many','多值']],
  temporality: [['static','静态'],['current','当前值'],['valid_time','有效时间'],['bitemporal','双时态'],['event_stream','事件流']],
  carrier: [['inline','内联事实'],['ref','引用回钻'],['query','按需查询']],
  projection: [['graph','图谱'],['search','搜索'],['object','对象存储'],['timeseries','时序'],['vector','向量']]
});

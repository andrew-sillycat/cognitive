const pptxgen = require('pptxgenjs');

const pptx = new pptxgen();
pptx.defineLayout({ name: 'WIDE_CUSTOM', width: 13.333, height: 7.5 });
pptx.layout = 'WIDE_CUSTOM';
pptx.author = 'Cognitive Architecture Team';
pptx.company = 'Cognitive';
pptx.subject = 'Enterprise Ontology training v1.1';
pptx.title = '从数据到知识：Ontology 企业工程培训 v1.1';
pptx.lang = 'zh-CN';
pptx.theme = {
  headFontFace: 'PingFang SC',
  bodyFontFace: 'PingFang SC',
  lang: 'zh-CN',
};

const OUT = '/Users/andredw/workspace/cognitive/cognitive-document/90-调研报告/2026-08-06-Ontology企业培训/Ontology工程培训-v1.1.pptx';
const W = 13.333;
const H = 7.5;
const FONT = 'PingFang SC';

const C = {
  ink: '18211C', dark: '101713', paper: 'F6F5F0', white: 'FFFFFF', fog: 'E8EAE6',
  line: 'C8CEC8', muted: '647069', teal: '0F766E', mint: 'DDEDE8', amber: 'C38A22',
  paleAmber: 'F2E7CC', red: 'B64C47', paleRed: 'F3DEDB', blue: '315F76', paleBlue: 'DDE8ED',
  violet: '6B5C78', paleViolet: 'E8E2EC', graphite: '35403A', green: '44795C',
};

const shadow = () => ({ type: 'outer', color: '000000', blur: 1.5, angle: 45, distance: 1, opacity: 0.12 });

function addText(slide, text, x, y, w, h, opts = {}) {
  slide.addText(text, {
    x, y, w, h, fontFace: FONT, fontSize: 17, color: C.ink, margin: 0,
    valign: 'mid', fit: 'shrink', breakLine: false, charSpacing: 0, ...opts,
  });
}

function rect(slide, x, y, w, h, fill, line = fill, opts = {}) {
  slide.addShape(pptx.ShapeType.rect, {
    x, y, w, h, fill: { color: fill }, line: { color: line, width: opts.lineWidth || 0.8 },
    ...(opts.shadow ? { shadow: shadow() } : {}),
  });
}

function roundRect(slide, x, y, w, h, fill, line = fill, opts = {}) {
  slide.addShape(pptx.ShapeType.roundRect, {
    x, y, w, h, rectRadius: 0.06, fill: { color: fill },
    line: { color: line, width: opts.lineWidth || 0.8 },
    ...(opts.shadow ? { shadow: shadow() } : {}),
  });
}

function line(slide, x, y, w, h, color = C.line, width = 1, endArrowType) {
  slide.addShape(pptx.ShapeType.line, { x, y, w, h, line: { color, width, endArrowType } });
}

function circle(slide, x, y, d, fill, text = '', color = C.white, fontSize = 16) {
  slide.addShape(pptx.ShapeType.ellipse, { x, y, w: d, h: d, fill: { color: fill }, line: { color: fill } });
  if (text) addText(slide, text, x, y, d, d, { align: 'center', bold: true, fontSize, color });
}

function label(slide, text, x, y, w, color = C.teal, fill = C.mint) {
  roundRect(slide, x, y, w, 0.32, fill, fill);
  addText(slide, text, x, y, w, 0.32, { align: 'center', fontSize: 11, bold: true, color });
}

function addBullets(slide, items, x, y, w, h, opts = {}) {
  const runs = [];
  items.forEach((item, idx) => {
    runs.push({ text: item, options: { bullet: true, breakLine: idx < items.length - 1, paraSpaceAfterPt: 9 } });
  });
  slide.addText(runs, { x, y, w, h, fontFace: FONT, fontSize: opts.fontSize || 16, color: opts.color || C.ink, fit: 'shrink', valign: 'top', margin: 0.04, ...opts });
}

function addHeader(slide, page, section, title, kicker = '') {
  slide.background = { color: C.paper };
  label(slide, section, 0.62, 0.38, 1.35, C.teal, C.mint);
  addText(slide, String(page).padStart(2, '0'), 11.92, 0.32, 0.65, 0.36, { align: 'right', fontSize: 14, bold: true, color: C.muted });
  addText(slide, title, 0.62, 0.88, 11.55, 0.62, { fontSize: 28, bold: true, color: C.ink });
  if (kicker) addText(slide, kicker, 0.62, 1.5, 11.6, 0.34, { fontSize: 13, color: C.muted });
  addText(slide, 'FROM DATA TO KNOWLEDGE · TO ACTION', 0.62, 7.12, 4.2, 0.18, { fontSize: 8.5, bold: true, color: C.muted, charSpacing: 1.2 });
  addText(slide, 'Cognitive · Ontology Training v1.1', 9.5, 7.1, 3.1, 0.2, { fontSize: 9, color: C.muted, align: 'right' });
}

function addCard(slide, x, y, w, h, title, body, accent = C.teal, fill = C.white) {
  roundRect(slide, x, y, w, h, fill, C.line, { shadow: true });
  rect(slide, x, y, 0.08, h, accent, accent);
  addText(slide, title, x + 0.22, y + 0.18, w - 0.38, 0.34, { fontSize: 17, bold: true, color: accent });
  addText(slide, body, x + 0.22, y + 0.62, w - 0.38, h - 0.78, { fontSize: 13.5, color: C.graphite, valign: 'top' });
}

function arrow(slide, x1, y1, x2, y2, color = C.teal, width = 2.2) {
  line(slide, x1, y1, x2 - x1, y2 - y1, color, width, 'triangle');
}

// ========== 页面生成 ==========

// P1: 封面
{
  const s = pptx.addSlide();
  s.background = { color: C.dark };
  rect(s, 0, 0, 0.18, H, C.teal, C.teal);
  circle(s, 9.6, 0.7, 2.2, C.teal);
  circle(s, 10.45, 2.05, 1.35, C.amber);
  circle(s, 8.7, 2.55, 0.78, C.red);
  line(s, 9.1, 3.1, 2.4, -1.1, C.white, 1.2);
  line(s, 10.5, 1.8, -1.25, 1.0, C.white, 1.2);
  addText(s, '从数据到知识 到行动', 0.85, 1.2, 7.7, 0.7, { fontSize: 36, bold: true, color: C.white });
  addText(s, 'Ontology 企业工程培训 v1.1', 0.85, 2.02, 7.7, 0.78, { fontSize: 31, bold: true, color: 'A8D6CC' });
  addText(s, '建模 · 治理 · 运行 · 评测', 0.87, 3.05, 5.5, 0.42, { fontSize: 17, color: 'D4DDD8', charSpacing: 1.1 });
  addText(s, 'v1.1 改版：主线闭环 + 架构提前', 0.87, 5.55, 4.5, 0.3, { fontSize: 13, color: C.amber });
  addText(s, 'Cognitive · 2026-08-06', 0.87, 6.36, 4.0, 0.32, { fontSize: 13, color: 'AAB5AF' });
}

// P2: 背景 - Agent 四要素
{
  const s = pptx.addSlide();
  addHeader(s, 2, '背景', 'Agent 不只需要模型，还需要业务知识');
  addText(s, 'Agent 有模型、有工具，为什么仍然不知道企业自己的业务该怎么做？', 0.72, 1.85, 11.9, 0.42, { fontSize: 18, color: C.graphite });
  const components = [
    { x: 0.85, title: 'Model', desc: '理解与生成', c: C.blue },
    { x: 3.65, title: 'Memory', desc: '保留上下文', c: C.violet },
    { x: 6.45, title: 'Tools', desc: '调用系统、执行动作', c: C.amber },
    { x: 9.25, title: 'Knowledge', desc: '理解企业自己的对象、规则和业务关系', c: C.teal },
  ];
  components.forEach((comp, i) => {
    roundRect(s, comp.x, 2.65, 2.35, 2.1, C.white, comp.c, { lineWidth: 1.3, shadow: true });
    addText(s, comp.title, comp.x + 0.15, 2.95, 2.05, 0.4, { align: 'center', fontSize: 22, bold: true, color: comp.c });
    addText(s, comp.desc, comp.x + 0.2, 3.65, 1.95, 0.65, { align: 'center', fontSize: 14, color: C.graphite });
    if (i < 3) arrow(s, comp.x + 2.38, 3.68, components[i+1].x - 0.05, 3.68, C.line, 1.6);
  });
  rect(s, 0.85, 5.35, 11.65, 0.72, C.mint, C.mint);
  addText(s, 'Skill = 知道怎么做（Knowledge）+ 能够执行（Tools）', 1.15, 5.35, 11.05, 0.72, { align: 'center', fontSize: 20, bold: true, color: C.teal });
  addText(s, '前三项已有大量框架与产品支持；决定 Agent 能否进入业务现场的，往往是第四项', 1.05, 6.35, 11.25, 0.38, { align: 'center', fontSize: 15, color: C.graphite });
}

// P3: 背景 - 数据冰山
{
  const s = pptx.addSlide();
  addHeader(s, 3, '背景', '企业知识分布：你的业务知识 70% 在数据库管不到的地方');
  const y1 = 2.2, y2 = 4.8;
  rect(s, 1.5, y1, 4.5, y2-y1, C.paleBlue, C.blue, { lineWidth: 1.2 });
  addText(s, '30%', 2.2, y1+0.3, 3.1, 0.5, { align: 'center', fontSize: 36, bold: true, color: C.blue });
  addText(s, '结构化', 2.5, y1+1.0, 2.5, 0.35, { align: 'center', fontSize: 20, bold: true, color: C.blue });
  addText(s, '[数据库·数仓·表单]', 2.05, y1+1.55, 3.4, 0.32, { align: 'center', fontSize: 13, color: C.graphite });
  rect(s, 7.0, y1, 4.5, y2-y1, C.paleAmber, C.amber, { lineWidth: 1.2 });
  addText(s, '70%', 7.7, y1+0.3, 3.1, 0.5, { align: 'center', fontSize: 36, bold: true, color: C.amber });
  addText(s, '非结构化', 7.95, y1+1.0, 2.6, 0.35, { align: 'center', fontSize: 20, bold: true, color: C.amber });
  addText(s, '[制度文件·邮件·会议记录·报告·PDF]', 7.25, y1+1.55, 4.0, 0.32, { align: 'center', fontSize: 13, color: C.graphite });
  addText(s, '非结构化的问题是「答不出来」，结构化的问题是「答出来了，但是错的」。', 1.25, 6.05, 10.85, 0.42, { align: 'center', fontSize: 17, bold: true, color: C.red });
}

// P4: 痛点 - 结构化三断点（保持采购审批例子）
{
  const s = pptx.addSlide();
  addHeader(s, 4, '痛点', '结构化数据的三个断点：不报错，所以更隐蔽');
  const issues = [
    { n: '1', title: '有值无义', q: 'approval_level=2 到底是什么？', c: C.teal },
    { n: '2', title: '同名不同义', q: '采购系统 380 家，财务系统 210 家，join 出 195 家', c: C.blue },
    { n: '3', title: '规则无处安放', q: '阈值写在 if-else，改一次要等发版', c: C.violet },
  ];
  issues.forEach((issue, i) => {
    const y = 2.05 + i * 1.45;
    circle(s, 0.95, y+0.15, 0.55, issue.c, issue.n, C.white, 16);
    addText(s, issue.title, 1.78, y, 2.2, 0.5, { fontSize: 22, bold: true, color: issue.c });
    roundRect(s, 4.15, y, 8.1, 0.85, C.white, C.line, { shadow: true });
    addText(s, issue.q, 4.45, y, 7.5, 0.85, { fontSize: 16, color: C.graphite, valign: 'mid' });
  });
  rect(s, 0.85, 6.1, 11.65, 0.62, C.paleRed, C.paleRed);
  addText(s, '这三个问题会在后面「价值」部分用同一个采购审批案例回答', 1.15, 6.1, 11.05, 0.62, { align: 'center', fontSize: 17, bold: true, color: C.red });
}

// P5: 痛点 - 非结构化三断点
{
  const s = pptx.addSlide();
  addHeader(s, 5, '痛点', '非结构化侧三个断点：RAG 切碎文档的那一刻，逻辑就开始丢失');
  const flow = [
    { x: 0.85, t: '完整 PDF', c: C.muted, fill: C.fog },
    { x: 3.15, t: '切成 200 个 chunk', c: C.blue, fill: C.paleBlue },
    { x: 6.15, t: '向量化', c: C.violet, fill: C.paleViolet },
    { x: 9.15, t: '散点', c: C.red, fill: C.paleRed },
  ];
  flow.forEach((f, i) => {
    roundRect(s, f.x, 2.0, 2.45, 0.88, f.fill, f.c, { lineWidth: 1.1 });
    addText(s, f.t, f.x + 0.15, 2.0, 2.15, 0.88, { align: 'center', fontSize: 15, bold: true, color: f.c });
    if (i < 3) arrow(s, f.x + 2.48, 2.44, flow[i+1].x - 0.05, 2.44, C.line, 1.6);
  });
  const problems = [
    { n: '1', t: '规则被切断', d: '条件、阈值、审批人落在不同 chunk', c: C.teal },
    { n: '2', t: '引用关系丢失', d: '「例外见第 7 条」变成孤立句', c: C.blue },
    { n: '3', t: '约束无处表达', d: '互斥、必须、不得', c: C.violet },
  ];
  problems.forEach((p, i) => {
    const y = 3.35 + i * 1.0;
    circle(s, 1.05, y+0.08, 0.48, p.c, p.n, C.white, 14);
    addText(s, p.t, 1.75, y, 2.8, 0.4, { fontSize: 18, bold: true, color: p.c });
    addText(s, p.d, 4.65, y, 7.7, 0.4, { fontSize: 15, color: C.graphite });
    addText(s, '✕', 12.5, y, 0.35, 0.4, { fontSize: 22, bold: true, color: C.red, align: 'center' });
  });
  addText(s, 'RAG 提供召回，但不提供语义完整性和逻辑约束；这些需要 Ontology。', 1.25, 6.55, 10.85, 0.42, { align: 'center', fontSize: 17, bold: true, color: C.teal });
}

// P6: 是什么 - Ontology 工程定义
{
  const s = pptx.addSlide();
  addHeader(s, 6, '是什么', 'Ontology 的工程定义：共享概念模型的形式化、明确化描述');
  const words = [
    { t: '共享', d: '不是某个系统的私有字段表，而是跨角色可对齐的业务语言', c: C.teal },
    { t: '概念模型', d: '描述业务世界中的对象、关系、判断和行动', c: C.blue },
    { t: '形式化', d: '机器可以校验、查询、编译和执行', c: C.violet },
    { t: '明确化', d: '身份、方向、基数、证据、版本与权威不靠猜', c: C.amber },
  ];
  words.forEach((w, i) => {
    const x = i % 2 === 0 ? 0.85 : 6.82;
    const y = i < 2 ? 2.05 : 4.22;
    addCard(s, x, y, 5.65, 1.72, w.t, w.d, w.c, C.white);
  });
  addText(s, '注意：它描述的不只是「事实是什么」，还描述「值从哪来、如何判断、允许做什么」。', 1.0, 6.22, 11.3, 0.46, { align: 'center', fontSize: 17, bold: true, color: C.red });
}

// P7: 是什么 - 五类核心对象
{
  const s = pptx.addSlide();
  addHeader(s, 7, '是什么', '五类核心对象：谁、怎么连、如何判断、允许做什么、值从哪来');
  const nodes = [
    { x: 0.72, title: 'Entity', cn: '实体', q: '这是谁？', c: C.teal },
    { x: 3.2, title: 'Relation', cn: '关系', q: '它连向谁？', c: C.blue },
    { x: 5.68, title: 'Logic', cn: '事理', q: '如何判断？', c: C.violet },
    { x: 8.16, title: 'Action', cn: '行动', q: '允许做什么？', c: C.red },
    { x: 10.64, title: 'SourceBinding', cn: '供给绑定', q: '值从哪来？', c: C.amber },
  ];
  nodes.forEach((n, i) => {
    roundRect(s, n.x, 2.1, 1.98, 3.15, C.white, C.line, { shadow: true });
    circle(s, n.x + 0.64, 2.46, 0.7, n.c, String(i + 1), C.white, 16);
    addText(s, n.title, n.x + 0.12, 3.48, 1.74, 0.34, { align: 'center', fontSize: 15, bold: true, color: n.c });
    addText(s, n.cn, n.x + 0.12, 3.88, 1.74, 0.34, { align: 'center', fontSize: 20, bold: true });
    addText(s, n.q, n.x + 0.2, 4.5, 1.58, 0.34, { align: 'center', fontSize: 13, color: C.graphite });
  });
  addText(s, 'Property 随 Entity 声明；其 supply 指向 SourceBinding、Logic 或 Relation，说明值的来历。', 1.1, 5.82, 11.1, 0.5, { align: 'center', fontSize: 17, bold: true, color: C.ink });
  addText(s, '引擎不含行业知识，领域知识以声明和 Release 进入平台。', 2.1, 6.42, 9.1, 0.34, { align: 'center', fontSize: 14, color: C.muted });
}

// P8: 是什么 - Logic vs Action 必须分开
{
  const s = pptx.addSlide();
  addHeader(s, 8, '是什么', 'Logic 与 Action 必须分开：判断正确，不等于可以执行');
  rect(s, 0.8, 2.0, 5.65, 4.2, C.paleViolet, C.paleViolet);
  rect(s, 6.88, 2.0, 5.65, 4.2, C.paleRed, C.paleRed);
  addText(s, 'Logic · 如何判断', 1.18, 2.32, 4.9, 0.52, { align: 'center', fontSize: 23, bold: true, color: C.violet });
  addBullets(s, ['intent（判断什么）', 'reads / evidence', 'resolution（结论结构）', 'output schema', 'failure policy / tests'], 1.55, 3.15, 4.2, 2.1, { fontSize: 17, color: C.graphite });
  addText(s, 'Action · 允许做什么', 7.25, 2.32, 4.9, 0.52, { align: 'center', fontSize: 23, bold: true, color: C.red });
  addBullets(s, ['actor / permission', 'parameters', 'approval（审批链）', 'idempotency（幂等）', 'executor / receipt'], 7.62, 3.15, 4.2, 2.1, { fontSize: 17, color: C.graphite });
  circle(s, 6.14, 3.58, 1.05, C.ink, '≠', C.white, 27);
  addText(s, 'Logic 可以输出 Action proposal；最终执行权来自 Action 契约和业务责任。', 1.25, 6.45, 10.85, 0.38, { align: 'center', fontSize: 17, bold: true, color: C.ink });
}

// P9: 为什么 - 从系统视角到业务视角
{
  const s = pptx.addSlide();
  addHeader(s, 9, '为什么', '从系统视角到业务视角：不是换一张图，而是换一套操作语言');
  const stages = [
    { t: '表与字段', d: 'order_tbl.customer_id', c: C.muted },
    { t: '对象与关系', d: 'Customer placed Order', c: C.blue },
    { t: '判断与依据', d: '该订单是否异常？为什么？', c: C.violet },
    { t: '行动与责任', d: '谁可以冻结？谁批准？', c: C.red },
  ];
  stages.forEach((st, i) => {
    const x = 0.72 + i * 3.12;
    roundRect(s, x, 2.15, 2.45, 2.7, i === 0 ? C.fog : C.white, C.line, { shadow: i > 0 });
    addText(s, `0${i + 1}`, x + 0.2, 2.36, 0.42, 0.34, { fontSize: 12, bold: true, color: st.c });
    addText(s, st.t, x + 0.2, 2.9, 2.05, 0.45, { fontSize: 21, bold: true, color: st.c, align: 'center' });
    addText(s, st.d, x + 0.25, 3.66, 1.95, 0.74, { fontSize: 14, color: C.graphite, align: 'center' });
    if (i < 3) arrow(s, x + 2.48, 3.48, x + 2.95, 3.48, C.teal, 2.1);
  });
  rect(s, 0.72, 5.5, 11.88, 0.72, C.mint, C.mint);
  addText(s, '真正的跃迁：让业务用户、AI 与系统都用同一组对象、判断和行动契约。', 1.0, 5.5, 11.3, 0.72, { align: 'center', fontSize: 19, bold: true, color: C.teal });
}

// P10: 为什么 - 现在重新需要 Ontology
{
  const s = pptx.addSlide();
  addHeader(s, 10, '为什么', '为什么现在重新需要 Ontology？机器第一次被要求理解并行动');
  const cols = [
    { t: '过去的信息系统', d: '人理解语义\n系统保存和计算', c: C.muted, fill: C.fog },
    { t: '今天的认知系统', d: '机器需要理解\n推理、解释和建议', c: C.blue, fill: C.paleBlue },
    { t: '生产环境要求', d: '高确定性\n可重复、稳定、可审计', c: C.red, fill: C.paleRed },
  ];
  cols.forEach((c, i) => {
    const x = 0.82 + i * 4.15;
    roundRect(s, x, 2.0, 3.65, 3.85, c.fill, c.fill);
    circle(s, x + 1.4, 2.35, 0.82, c.c, String(i + 1), C.white, 18);
    addText(s, c.t, x + 0.3, 3.45, 3.05, 0.45, { align: 'center', fontSize: 20, bold: true, color: c.c });
    addText(s, c.d, x + 0.42, 4.25, 2.82, 0.9, { align: 'center', fontSize: 18, color: C.graphite });
  });
  addText(s, 'Ontology 不是为了让图更漂亮，而是给机器一套不会随 Prompt 漂移的业务边界。', 1.2, 6.25, 10.9, 0.45, { align: 'center', fontSize: 18, bold: true, color: C.teal });
}

// P11: 价值 - 采购审批例子（回答 P4 问题 1）
{
  const s = pptx.addSlide();
  addHeader(s, 11, '价值', '回答 P4 问题 1：approval_level=2 到底是什么？');
  roundRect(s, 0.85, 2.0, 5.5, 4.35, C.paleBlue, C.blue, { lineWidth: 1.3 });
  addText(s, '痛点回顾', 1.15, 2.32, 4.9, 0.4, { align: 'center', fontSize: 20, bold: true, color: C.blue });
  addText(s, 'approval_level=2\n在数据库里只是一个数字\n没人知道 2 是什么意思', 1.45, 3.05, 4.3, 1.45, { align: 'center', fontSize: 18, color: C.graphite });
  
  arrow(s, 6.5, 4.15, 7.3, 4.15, C.teal, 2.5);
  
  roundRect(s, 7.45, 2.0, 5.0, 4.35, C.mint, C.teal, { lineWidth: 1.3 });
  addText(s, 'Ontology 答案', 7.75, 2.32, 4.4, 0.4, { align: 'center', fontSize: 20, bold: true, color: C.teal });
  addBullets(s, [
    'approval_level 是 PurchaseOrder 的 Property',
    '2 对应「部门经理审批」（Link 关系）',
    'Logic 规则判定：金额 > 5 万 → approval_level=3 → 总监批',
    'Action 契约：submit_for_approval(order_id, approver_org)',
  ], 7.85, 3.05, 4.5, 2.65, { fontSize: 15, color: C.graphite });
  
  rect(s, 0.85, 6.65, 11.65, 0.52, C.ink, C.ink);
  addText(s, 'approval_level 不再是「神秘数字」，而是有类型、有关系、有规则、有权限的业务概念', 1.15, 6.65, 11.05, 0.52, { align: 'center', fontSize: 16, bold: true, color: C.white });
}

// P12: 价值 - 采购审批例子（回答 P4 问题 2）
{
  const s = pptx.addSlide();
  addHeader(s, 12, '价值', '回答 P4 问题 2：采购 380 家 vs 财务 210 家，为什么 join 出 195 家？');
  roundRect(s, 0.85, 2.0, 5.5, 4.35, C.paleBlue, C.blue, { lineWidth: 1.3 });
  addText(s, '痛点回顾', 1.15, 2.32, 4.9, 0.4, { align: 'center', fontSize: 20, bold: true, color: C.blue });
  addText(s, '采购系统 380 家供应商\n财务系统 210 家供应商\njoin 出 195 家\n\n为什么不是 210？', 1.45, 3.05, 4.3, 2.15, { align: 'center', fontSize: 18, color: C.graphite });
  
  arrow(s, 6.5, 4.15, 7.3, 4.15, C.teal, 2.5);
  
  roundRect(s, 7.45, 2.0, 5.0, 4.35, C.mint, C.teal, { lineWidth: 1.3 });
  addText(s, 'Ontology 答案', 7.75, 2.32, 4.4, 0.4, { align: 'center', fontSize: 20, bold: true, color: C.teal });
  addBullets(s, [
    'Supplier Entity 有唯一身份（unified_id）',
    'SourceBinding 记录来源：采购系统 supplier_code / 财务系统 vendor_id',
    '15 家在财务系统里重复录入（同名不同 id）',
    'identity resolution 靠 name + tax_id 去重',
    '可追溯：每个 Supplier 记录来源证据和置信度',
  ], 7.85, 3.05, 4.5, 2.65, { fontSize: 14.5, color: C.graphite });
  
  rect(s, 0.85, 6.65, 11.65, 0.52, C.ink, C.ink);
  addText(s, '不是「猜」哪个系统对，而是把身份、来源、证据和冲突解决规则写成契约', 1.15, 6.65, 11.05, 0.52, { align: 'center', fontSize: 16, bold: true, color: C.white });
}

// P13: 价值 - 采购审批例子（回答 P4 问题 3）
{
  const s = pptx.addSlide();
  addHeader(s, 13, '价值', '回答 P4 问题 3：阈值写在 if-else，改一次要等发版');
  roundRect(s, 0.85, 2.0, 5.5, 4.35, C.paleBlue, C.blue, { lineWidth: 1.3 });
  addText(s, '痛点回顾', 1.15, 2.32, 4.9, 0.4, { align: 'center', fontSize: 20, bold: true, color: C.blue });
  addText(s, 'if (amount > 50000) {\n  approval_level = 3;\n}\n\n改阈值 = 改代码 = 等发版', 1.65, 3.05, 3.9, 2.15, { fontSize: 17, color: C.graphite, fontFace: 'Courier New' });
  
  arrow(s, 6.5, 4.15, 7.3, 4.15, C.teal, 2.5);
  
  roundRect(s, 7.45, 2.0, 5.0, 4.35, C.mint, C.teal, { lineWidth: 1.3 });
  addText(s, 'Ontology 答案', 7.75, 2.32, 4.4, 0.4, { align: 'center', fontSize: 20, bold: true, color: C.teal });
  addBullets(s, [
    'Logic：determine_approval_level',
    'reads: PurchaseOrder.amount',
    'resolution: if amount > threshold → level',
    'threshold 是 Logic 的参数，可以热更新',
    'Logic 有版本、有测试、有审计日志',
  ], 7.85, 3.05, 4.5, 2.65, { fontSize: 15, color: C.graphite });
  
  rect(s, 0.85, 6.65, 11.65, 0.52, C.ink, C.ink);
  addText(s, '规则不再藏在代码里，而是版本化、可测试、可审计的 Logic 对象', 1.15, 6.65, 11.05, 0.52, { align: 'center', fontSize: 16, bold: true, color: C.white });
}

// P14: 架构 - Cognitive 平台总览（从附录提前到正文）
{
  const s = pptx.addSlide();
  addHeader(s, 14, '架构', 'Cognitive 平台：把 Ontology 变成可执行的知识基础设施');
  roundRect(s, 1.0, 2.0, 11.35, 1.15, C.mint, C.teal, { lineWidth: 1.4 });
  addText(s, 'Cognitive Ontology Platform', 1.35, 2.0, 10.65, 1.15, { align: 'center', fontSize: 28, bold: true, color: C.teal });
  
  const modules = [
    { x: 0.85, y: 3.5, t: 'Entity\nRelation', c: C.blue },
    { x: 3.25, y: 3.5, t: 'Logic\nAction', c: C.violet },
    { x: 5.65, y: 3.5, t: 'Source\nBinding', c: C.amber },
    { x: 8.05, y: 3.5, t: 'Registry\n& Graph', c: C.teal },
    { x: 10.45, y: 3.5, t: 'OAG\nQuery', c: C.red },
  ];
  modules.forEach((m, i) => {
    roundRect(s, m.x, m.y, 2.0, 1.35, C.white, m.c, { lineWidth: 1.2, shadow: true });
    addText(s, m.t, m.x + 0.15, m.y, 1.7, 1.35, { align: 'center', fontSize: 16, bold: true, color: m.c });
  });
  
  const capabilities = [
    '建模与版本管理', '可信事实摄入（TrustGate）', 'Logic Skill 编译与执行',
    'Action 权限与审批', '证据链与溯源', '评测与 Gap 管理',
  ];
  const y0 = 5.2;
  capabilities.forEach((cap, i) => {
    const x = i < 3 ? 0.95 : 6.75;
    const y = y0 + (i % 3) * 0.52;
    addText(s, `✓ ${cap}`, x, y, 5.3, 0.38, { fontSize: 14, bold: true, color: C.graphite });
  });
}

// P15: 架构 - 四原语（Entity/Relation/Logic/Action）
{
  const s = pptx.addSlide();
  addHeader(s, 15, '架构', 'Cognitive 四原语：从对象到行动的完整链路');
  const primitives = [
    { n: '1', t: 'Entity', d: 'Property / identity / lifecycle', ex: 'PurchaseOrder, Supplier', c: C.blue },
    { n: '2', t: 'Relation', d: 'source / target / cardinality', ex: 'Order.supplier → Supplier', c: C.teal },
    { n: '3', t: 'Logic', d: 'reads / resolution / evidence / tests', ex: 'determine_approval_level', c: C.violet },
    { n: '4', t: 'Action', d: 'actor / permission / approval / receipt', ex: 'submit_for_approval', c: C.red },
  ];
  primitives.forEach((p, i) => {
    const y = 2.0 + i * 1.22;
    circle(s, 0.95, y + 0.2, 0.55, p.c, p.n, C.white, 16);
    roundRect(s, 1.85, y, 10.65, 0.95, C.white, p.c, { lineWidth: 1.2, shadow: true });
    addText(s, p.t, 2.15, y + 0.08, 1.8, 0.38, { fontSize: 20, bold: true, color: p.c });
    addText(s, p.d, 4.05, y + 0.08, 4.2, 0.38, { fontSize: 14, color: C.graphite });
    addText(s, `例：${p.ex}`, 8.35, y + 0.08, 3.85, 0.38, { fontSize: 13, color: C.muted, align: 'right' });
  });
  rect(s, 0.85, 6.95, 11.65, 0.52, C.mint, C.mint);
  addText(s, '这四类原语构成「理解→判断→行动」闭环，是 Cognitive 的核心建模能力', 1.15, 6.95, 11.05, 0.52, { align: 'center', fontSize: 17, bold: true, color: C.teal });
}

// P16: 架构 - 福田拟办实战（政务场景）
{
  const s = pptx.addSlide();
  addHeader(s, 16, '架构', '实战案例：福田来文拟办（政务场景）');
  addText(s, '这是本对话正在做的福田拟办项目——用 Ontology 把来文办理变成可治理知识链', 0.85, 1.85, 11.65, 0.38, { fontSize: 15, color: C.graphite });
  
  const steps = [
    { n: '1', t: '来文对象化', d: 'IncomingDocument\n→ WorkItem', c: C.blue },
    { n: '2', t: '责任研判', d: 'Logic: determine\n_responsible_org', c: C.violet },
    { n: '3', t: '拟办建议', d: 'DraftingDecision\n+ evidence refs', c: C.teal },
    { n: '4', t: '人审签发', d: 'Action: submit\n_drafting_proposal', c: C.red },
  ];
  steps.forEach((st, i) => {
    const x = 0.85 + i * 3.12;
    roundRect(s, x, 2.65, 2.65, 2.35, C.white, st.c, { lineWidth: 1.3, shadow: true });
    circle(s, x + 0.98, 2.98, 0.65, st.c, st.n, C.white, 16);
    addText(s, st.t, x + 0.15, 3.88, 2.35, 0.38, { align: 'center', fontSize: 18, bold: true, color: st.c });
    addText(s, st.d, x + 0.22, 4.42, 2.2, 0.72, { align: 'center', fontSize: 13, color: C.graphite });
    if (i < 3) arrow(s, x + 2.68, 3.8, x + 3.04, 3.8, C.line, 1.7);
  });
  
  addCard(s, 0.95, 5.45, 3.55, 1.32, '可治理', 'Logic / Action 有版本、有审计、可回退', C.teal, C.white);
  addCard(s, 4.88, 5.45, 3.55, 1.32, '可重放', '固定输入引用与所有 revision 后，结论能重新生成', C.violet, C.white);
  addCard(s, 8.82, 5.45, 3.55, 1.32, '可评测', 'ActionLog 记录执行回执，Gap 驱动改进', C.amber, C.white);
}

// P17: 架构 - Cognitive 与 Claw 边界
{
  const s = pptx.addSlide();
  addHeader(s, 17, '架构', 'Cognitive 不托管唯一 Runtime：知识可移植，执行端可替换');
  const top = [
    { t: 'Cognitive', d: 'Ontology / Logic / Action\n编译 · 版本 · 发布 · Eval', c: C.teal, fill: C.mint },
    { t: 'Logic Skill', d: 'manifest / DAG / MCP\nI/O / refs / capability', c: C.violet, fill: C.paleViolet },
    { t: 'Claw', d: 'Agent loop / 模型\n工具执行 / DAG 门控', c: C.red, fill: C.paleRed },
  ];
  top.forEach((b, i) => {
    const x = 0.8 + i * 4.18;
    roundRect(s, x, 2.05, 3.55, 2.3, b.fill, b.c, { lineWidth: 1.3 });
    addText(s, b.t, x + 0.3, 2.38, 2.95, 0.42, { align: 'center', fontSize: 22, bold: true, color: b.c });
    addText(s, b.d, x + 0.35, 3.14, 2.85, 0.78, { align: 'center', fontSize: 14.5, color: C.graphite });
    if (i < 2) arrow(s, x + 3.6, 3.18, x + 4.05, 3.18, C.ink, 2.0);
  });
  
  addText(s, 'ActionLog / CaseRun / Tool Receipt', 4.1, 4.52, 5.35, 0.36, { align: 'center', fontSize: 16.5, bold: true, color: C.amber });
  line(s, 2.15, 5.0, 8.85, 0, C.amber, 2.3);
  
  addCard(s, 1.0, 5.35, 3.35, 1.05, '跨 Claw 一致性', '同一 Gold、同一 Skill 契约、同一受治理结果', C.teal, C.white);
  addCard(s, 4.98, 5.35, 3.35, 1.05, '日志边界', '平台收业务回执；原始 debug log 可留执行域', C.amber, C.white);
  addCard(s, 8.95, 5.35, 3.35, 1.05, '知识回流', '失败报告→Gap→ChangeProposal→新 Release', C.red, C.white);
}

// P18: 工程 - AI 辅助建模路径
{
  const s = pptx.addSlide();
  addHeader(s, 18, '工程', 'AI 辅助建模的唯一正式路径：提案，不是直接写入');
  const steps = ['DesignTask', 'AI Cards', 'ChangeProposal', 'Validation', 'WorkingCopy', 'Human Review', 'Release'];
  steps.forEach((st, i) => {
    const x = 0.5 + i * 1.83;
    const c = i < 2 ? C.blue : i < 4 ? C.amber : i < 6 ? C.violet : C.teal;
    roundRect(s, x, 2.35, 1.48, 1.1, i === 6 ? C.mint : C.white, c, { lineWidth: 1.3, shadow: true });
    addText(s, st, x + 0.08, 2.35, 1.32, 1.1, { align: 'center', fontSize: 13, bold: true, color: c });
    if (i < steps.length - 1) arrow(s, x + 1.5, 2.9, x + 1.77, 2.9, C.line, 1.5);
  });
  
  addCard(s, 0.9, 4.25, 3.55, 1.62, 'AI 可以做', '读取授权资源、生成候选、解释 diff、补测试、提出影响范围', C.blue, C.paleBlue);
  addCard(s, 4.9, 4.25, 3.55, 1.62, '平台必须做', 'schema/引用校验、权限、版本、不可变 Release、审计与回退', C.amber, C.paleAmber);
  addCard(s, 8.9, 4.25, 3.55, 1.62, '人必须负责', '语义裁决、破坏性变更、高风险 Action 与正式发布', C.red, C.paleRed);
  
  addText(s, 'AI-first 的含义：入口更简单；不是治理更松。', 2.5, 6.38, 8.35, 0.4, { align: 'center', fontSize: 19, bold: true, color: C.teal });
}

// P19: 工程 - 存储边界
{
  const s = pptx.addSlide();
  addHeader(s, 19, '工程', '存储边界：一个权威写入口，多个可重建读模型');
  roundRect(s, 4.18, 1.95, 4.95, 1.15, C.ink, C.ink);
  addText(s, 'Definition Registry + Fact Registry', 4.45, 1.95, 4.4, 1.15, { align: 'center', fontSize: 21, bold: true, color: C.white });
  
  const projections = [
    { t: 'Graph', d: '关系遍历', c: C.teal },
    { t: 'Search', d: '关键词/筛选', c: C.blue },
    { t: 'Vector', d: '语义召回', c: C.violet },
    { t: 'Warehouse', d: '聚合分析', c: C.amber },
  ];
  projections.forEach((p, i) => {
    const x = 0.78 + i * 3.12;
    line(s, Math.min(6.65, x + 1.15), 3.15, Math.abs(x + 1.15 - 6.65), 0.9, C.line, 1.5);
    roundRect(s, x, 4.12, 2.35, 1.55, C.white, p.c, { lineWidth: 1.2, shadow: true });
    addText(s, p.t, x + 0.2, 4.4, 1.95, 0.38, { align: 'center', fontSize: 20, bold: true, color: p.c });
    addText(s, p.d, x + 0.25, 4.95, 1.85, 0.34, { align: 'center', fontSize: 14, color: C.graphite });
  });
  
  addText(s, '任何读模型都可以删除并从 Registry + changelog 重建；禁止在投影中直接修正式事实。', 1.05, 6.25, 11.25, 0.42, { align: 'center', fontSize: 17, bold: true, color: C.red });
}

// P20: 工程 - Ontology != 图数据库
{
  const s = pptx.addSlide();
  addHeader(s, 20, '工程', '关键校正：Ontology 不等于图数据库');
  rect(s, 0.72, 1.95, 5.6, 4.62, C.paleRed, C.paleRed);
  rect(s, 7.0, 1.95, 5.6, 4.62, C.mint, C.mint);
  
  addText(s, '常见误解', 1.05, 2.22, 4.95, 0.45, { fontSize: 22, bold: true, color: C.red, align: 'center' });
  addBullets(s, [
    '节点=对象，边=关系，所以已经完成本体',
    '图中可以直接修改事实',
    '图数据库是唯一权威存储',
    '连边越多，知识越丰富',
  ], 1.15, 2.95, 4.65, 2.8, { fontSize: 16, color: C.graphite });
  
  addText(s, '正确边界', 7.35, 2.22, 4.9, 0.45, { fontSize: 22, bold: true, color: C.teal, align: 'center' });
  addBullets(s, [
    'Ontology 是语义与运行契约',
    'Registry 是权威写入口',
    'Graph/Search/Vector 是可重建读模型',
    '价值来自可判断、可行动、可追溯',
  ], 7.45, 2.95, 4.6, 2.8, { fontSize: 16, color: C.graphite });
  
  addText(s, '图技术非常适合承载关系遍历，但不能替代语义所有权、版本和治理。', 2.05, 6.22, 9.2, 0.42, { align: 'center', fontSize: 17, bold: true, color: C.ink });
}

// P21: 工程 - 落地路线
{
  const s = pptx.addSlide();
  addHeader(s, 21, '工程', '企业落地路线：不要从「全企业图谱」开始，从一个业务判断开始');
  const phases = [
    { n: '01', t: '最小决策链', d: '1 个判断\n3–5 个对象\n2–3 个来源\n1 组 Gold', c: C.teal },
    { n: '02', t: '可信事实链', d: 'SourceBinding\nCandidate/TrustGate\nEvidence/Review', c: C.blue },
    { n: '03', t: '可移植运行', d: 'Logic Skill\nOAG / Action\nActionLog', c: C.violet },
    { n: '04', t: '知识飞轮', d: '失败报告\nGap / Proposal\n回归与新 Release', c: C.amber },
  ];
  phases.forEach((p, i) => {
    const x = 0.72 + i * 3.12;
    roundRect(s, x, 2.0, 2.58, 3.72, C.white, p.c, { lineWidth: 1.3, shadow: true });
    addText(s, p.n, x + 0.18, 2.24, 0.55, 0.35, { fontSize: 14, bold: true, color: p.c });
    addText(s, p.t, x + 0.2, 2.92, 2.18, 0.45, { align: 'center', fontSize: 20, bold: true, color: p.c });
    addText(s, p.d, x + 0.32, 3.8, 1.94, 1.22, { align: 'center', fontSize: 16, color: C.graphite });
    if (i < 3) arrow(s, x + 2.62, 3.82, x + 3.02, 3.82, C.line, 1.7);
  });
  
  addText(s, '每一阶段都有可验收产物；不要用「图有多少节点」当成进度。', 1.65, 6.18, 10.05, 0.42, { align: 'center', fontSize: 18, bold: true, color: C.red });
}

// P22: 工程 - 需求评估
{
  const s = pptx.addSlide();
  addHeader(s, 22, '工程', '哪些企业应优先做 Ontology？命中三项以上，再选一个决策试点');
  const checks = [
    { t: '跨系统重复对象', d: '客户/企业/事项在多个系统重复出现', c: C.teal },
    { t: '强监管与可解释', d: '结论必须说明责任、规则和证据', c: C.blue },
    { t: '复杂运营网络', d: '上下游、事件、规则持续耦合', c: C.violet },
    { t: '高异构知识', d: '结构化数据、文档、事件、规则并存', c: C.amber },
    { t: '高人工推理成本', d: '人能理解，系统反复拼档案', c: C.red },
  ];
  checks.forEach((c, i) => {
    const x = i < 3 ? 0.75 + i * 4.15 : 2.82 + (i - 3) * 4.15;
    const y = i < 3 ? 2.0 : 4.18;
    addCard(s, x, y, 3.7, 1.62, c.t, c.d, c.c, C.white);
  });
  
  addText(s, '命中条件只说明「值得尝试」，不意味着要先做全企业本体。', 2.3, 6.22, 8.7, 0.38, { align: 'center', fontSize: 18, bold: true, color: C.ink });
}

// P23: 致谢
{
  const s = pptx.addSlide();
  s.background = { color: C.dark };
  label(s, '结课', 0.72, 0.55, 1.05, C.teal, C.mint);
  addText(s, '带走五条判断', 0.78, 1.25, 5.4, 0.65, { fontSize: 31, bold: true, color: C.white });
  
  const truths = [
    { n: '1', t: 'Ontology 是业务语义与运行契约，不是图数据库别名。', c: C.teal },
    { n: '2', t: '对象和关系之外，还需要 Logic、Action 与 SourceBinding。', c: C.blue },
    { n: '3', t: 'AI 生成 Candidate 和 Proposal；正式知识必须校验、评审、发布。', c: C.violet },
    { n: '4', t: '一个权威 Registry，多种可重建读模型；图用于查询和解释。', c: C.amber },
    { n: '5', t: '从一个可评测业务判断开始，用 ActionLog 把失败变成知识。', c: C.red },
  ];
  truths.forEach((t, i) => {
    const y = 2.05 + i * 0.78;
    circle(s, 0.85, y, 0.48, t.c, t.n, C.white, 12);
    addText(s, t.t, 1.58, y - 0.02, 10.65, 0.52, { fontSize: 17, bold: i === 4, color: C.white });
  });
  
  addText(s, 'v1.1 改版重点', 0.85, 6.0, 2.2, 0.28, { fontSize: 11, bold: true, color: C.amber });
  addText(s, '主线闭环：采购审批例子贯穿痛点→价值；架构提前：Cognitive 平台从附录提到正文', 2.0, 6.0, 10.2, 0.28, { fontSize: 10.5, color: 'BCC7C1' });
  
  addText(s, '课程来源', 0.85, 6.5, 1.2, 0.3, { fontSize: 11, bold: true, color: C.amber });
  addText(s, 'OSCHINA / NebulaGraph：Palantir 本体论爆火后，图数据库正在成为工程实践的最佳技术（2026-04-24）', 2.0, 6.5, 10.2, 0.3, { fontSize: 10.5, color: 'BCC7C1' });
  addText(s, 'https://my.oschina.net/u/4169309/blog/19595645', 2.0, 6.87, 10.2, 0.28, { fontSize: 9.5, color: '89BDB2' });
}

pptx.writeFile({ fileName: OUT }).then(() => console.log(`✓ Generated: ${OUT}`));

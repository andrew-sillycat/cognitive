const pptxgen = require('pptxgenjs');

const pptx = new pptxgen();
pptx.defineLayout({ name: 'WIDE_CUSTOM', width: 13.333, height: 7.5 });
pptx.layout = 'WIDE_CUSTOM';
pptx.author = 'Cognitive Architecture Team';
pptx.company = 'Cognitive';
pptx.subject = 'Enterprise Ontology training';
pptx.title = '从数据到知识：Ontology 企业工程培训';
pptx.lang = 'zh-CN';
pptx.theme = {
  headFontFace: 'PingFang SC',
  bodyFontFace: 'PingFang SC',
  lang: 'zh-CN',
};

const OUT = '/Users/andredw/workspace/cognitive/cognitive-document/90-调研报告/2026-08-06-Ontology企业培训/Ontology企业工程培训-v1.0.pptx';
const SOURCE_URL = 'https://my.oschina.net/u/4169309/blog/19595645';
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

function richBullets(items, fontSize = 16, color = C.ink) {
  const runs = [];
  items.forEach((item, idx) => {
    runs.push({ text: item, options: { bullet: true, breakLine: idx < items.length - 1, paraSpaceAfterPt: 9 } });
  });
  return { runs, opts: { fontSize, color, breakLine: false, valign: 'top', margin: 0.04 } };
}

function addBullets(slide, items, x, y, w, h, opts = {}) {
  const b = richBullets(items, opts.fontSize || 16, opts.color || C.ink);
  slide.addText(b.runs, { x, y, w, h, fontFace: FONT, fit: 'shrink', ...b.opts, ...opts });
}

function addHeader(slide, page, section, title, kicker = '') {
  slide.background = { color: C.paper };
  label(slide, section, 0.62, 0.38, 1.35, C.teal, C.mint);
  addText(slide, String(page).padStart(2, '0'), 11.92, 0.32, 0.65, 0.36, { align: 'right', fontSize: 14, bold: true, color: C.muted });
  addText(slide, title, 0.62, 0.88, 11.55, 0.62, { fontSize: 28, bold: true, color: C.ink });
  if (kicker) addText(slide, kicker, 0.62, 1.5, 11.6, 0.34, { fontSize: 13, color: C.muted });
  addText(slide, 'FROM DATA TO KNOWLEDGE', 0.62, 7.12, 3.6, 0.18, { fontSize: 8.5, bold: true, color: C.muted, charSpacing: 1.2 });
  addText(slide, 'Cognitive · Ontology Training', 10.1, 7.1, 2.6, 0.2, { fontSize: 9, color: C.muted, align: 'right' });
}

function addNotes(slide, lines) {
  slide.addNotes(lines.map(v => String(v)));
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

// 1. Cover
{
  const s = pptx.addSlide();
  s.background = { color: C.dark };
  rect(s, 0, 0, 0.18, H, C.teal, C.teal);
  circle(s, 9.6, 0.7, 2.2, C.teal);
  circle(s, 10.45, 2.05, 1.35, C.amber);
  circle(s, 8.7, 2.55, 0.78, C.red);
  line(s, 9.1, 3.1, 2.4, -1.1, C.white, 1.2);
  line(s, 10.5, 1.8, -1.25, 1.0, C.white, 1.2);
  addText(s, '从数据到知识', 0.85, 1.2, 7.7, 0.7, { fontSize: 36, bold: true, color: C.white });
  addText(s, 'Ontology 企业工程培训', 0.85, 2.02, 7.7, 0.78, { fontSize: 31, bold: true, color: 'A8D6CC' });
  addText(s, '建模 · 治理 · 运行 · 评测', 0.87, 3.05, 5.5, 0.42, { fontSize: 17, color: 'D4DDD8', charSpacing: 1.1 });
  addText(s, '120 MIN WORKSHOP', 0.87, 5.86, 2.75, 0.34, { fontSize: 12, bold: true, color: C.amber, charSpacing: 1.4 });
  addText(s, 'Cognitive · 2026-08-06', 0.87, 6.36, 4.0, 0.32, { fontSize: 13, color: 'AAB5AF' });
  addNotes(s, ['开场：这不是图数据库产品课。结课标准是学员能设计一条可治理、可重放的业务知识链。']);
}

// 2. Course promise
{
  const s = pptx.addSlide(); addHeader(s, 2, '课程地图', '两小时后，你应该能完成什么？');
  const xs = [0.72, 3.18, 5.64, 8.1, 10.56];
  const colors = [C.teal, C.blue, C.violet, C.amber, C.red];
  const titles = ['看见问题', '识别对象', '定义判断', '约束行动', '验证闭环'];
  const bodies = ['发现数据碎片、弱语义、歧义和隐藏知识', '区分 Entity、Relation、实例与视图', '把经验写成可版本化 LogicDef', '用 Action 契约管权限、审批和回执', '用证据、CaseRun 与 ActionLog 复盘'];
  xs.forEach((x, i) => {
    circle(s, x + 0.62, 2.18, 0.78, colors[i], String(i + 1), C.white, 18);
    addText(s, titles[i], x, 3.18, 2.0, 0.36, { align: 'center', fontSize: 18, bold: true, color: colors[i] });
    addText(s, bodies[i], x, 3.75, 2.0, 1.3, { align: 'center', fontSize: 13.5, color: C.graphite, valign: 'top' });
    if (i < 4) arrow(s, x + 1.48, 2.57, xs[i + 1] + 0.52, 2.57, C.line, 1.6);
  });
  rect(s, 0.72, 5.55, 11.9, 0.8, C.ink, C.ink);
  addText(s, '结课作品：一条“来源 → 对象 → 判断 → 建议 → 回执 → 复盘”的最小 Ontology 链', 0.98, 5.55, 11.35, 0.8, { fontSize: 20, bold: true, color: C.white, align: 'center' });
  addNotes(s, ['讲清结课作品，不把课程目标表述为记住术语。']);
}

// 3. Pre-test
{
  const s = pptx.addSlide(); addHeader(s, 3, '开场', '先别急着定义：你会怎么回答这三个问题？', '现场举手或小组快速讨论，课程结束时再回答一次');
  addCard(s, 0.78, 2.1, 3.65, 3.45, '问题 1', '企业已经有数据仓库、知识库和搜索，为什么 Agent 仍然需要人解释字段与业务口径？', C.teal, C.white);
  addCard(s, 4.84, 2.1, 3.65, 3.45, '问题 2', '把表映射成节点、把外键画成边，是否就已经拥有 Ontology？', C.amber, C.white);
  addCard(s, 8.9, 2.1, 3.65, 3.45, '问题 3', 'AI 从 SOP 中抽出规则后，能否直接发布并驱动业务系统执行？', C.red, C.white);
  addText(s, '先保留直觉。真正的答案藏在“语义、权威、证据、版本和行动责任”里。', 1.3, 6.03, 10.75, 0.45, { align: 'center', bold: true, fontSize: 18, color: C.ink });
  addNotes(s, ['不要立即纠正学员。记录不同答案，第 28 页复盘。']);
}

// 4. Data is not knowledge
{
  const s = pptx.addSlide(); addHeader(s, 4, '01 · 为什么', '数据可以独占，但“被正确理解”才会形成护城河');
  const levels = [
    { y: 5.25, w: 10.8, x: 1.25, fill: C.fog, title: '原始数据', body: '表、文档、事件、媒体、API' },
    { y: 4.25, w: 8.9, x: 2.2, fill: C.paleBlue, title: '有语义的事实', body: '对象身份、关系、来源、时间与证据' },
    { y: 3.25, w: 7.0, x: 3.15, fill: C.mint, title: '可复用判断', body: 'Logic、适用条件、版本与失败策略' },
    { y: 2.25, w: 5.1, x: 4.1, fill: C.paleAmber, title: '可信行动', body: 'Action、权限、审批、回执与评测' },
  ];
  levels.forEach(l => {
    rect(s, l.x, l.y, l.w, 0.76, l.fill, C.line);
    addText(s, l.title, l.x + 0.25, l.y, 2.0, 0.76, { bold: true, fontSize: 18 });
    addText(s, l.body, l.x + 2.2, l.y, l.w - 2.45, 0.76, { fontSize: 14, color: C.graphite, align: 'right' });
  });
  addText(s, '数据的价值不会自动向上生长', 4.35, 1.83, 4.65, 0.34, { align: 'center', bold: true, fontSize: 18, color: C.red });
  addNotes(s, ['文章强调私有数据的独占性、累积性和反馈性。课程补充：没有语义、治理和运行闭环，数据仍只是原料。']);
}

// 5. Five symptoms
{
  const s = pptx.addSlide(); addHeader(s, 5, '01 · 为什么', '企业拥有数据，却没有共同业务语言：五个症状');
  const items = [
    ['碎片化', '同一对象散落在多个系统', C.teal], ['弱语义', '字段只能靠人解释', C.blue],
    ['歧义', '同一词有不同口径', C.violet], ['随意命名', 'customer_id / user_id / id', C.amber],
    ['知识不显性', '判断藏在人脑、SOP 与代码里', C.red],
  ];
  items.forEach((it, i) => {
    const y = 2.0 + i * 0.88;
    rect(s, 0.85, y, 0.13, 0.62, it[2], it[2]);
    addText(s, it[0], 1.18, y, 2.0, 0.62, { fontSize: 20, bold: true, color: it[2] });
    addText(s, it[1], 3.05, y, 4.6, 0.62, { fontSize: 15, color: C.graphite });
    line(s, 7.4, y + 0.31, 1.0, 0, C.line, 1.3);
  });
  roundRect(s, 8.45, 2.05, 3.9, 4.1, C.ink, C.ink);
  addText(s, '共同结果', 8.83, 2.38, 3.1, 0.4, { fontSize: 15, bold: true, color: C.amber, align: 'center' });
  addText(s, '机器看到的是字段\n人理解的是业务\n每次应用都重新翻译', 8.85, 3.12, 3.1, 1.58, { fontSize: 24, bold: true, color: C.white, align: 'center' });
  addText(s, 'Ontology 的任务：把翻译结果变成共享、明确、可验证的业务契约。', 8.82, 5.15, 3.2, 0.62, { fontSize: 14, color: 'D9E3DE', align: 'center' });
  addNotes(s, ['可让学员补充自己企业的同义词与多义词案例。']);
}

// 6. Perspective shift
{
  const s = pptx.addSlide(); addHeader(s, 6, '01 · 为什么', '从系统视角到业务视角：不是换一张图，而是换一套操作语言');
  const stages = [
    ['表与字段', 'order_tbl.customer_id', C.muted], ['对象与关系', 'Customer placed Order', C.blue],
    ['判断与依据', '该订单是否异常？为什么？', C.violet], ['行动与责任', '谁可以冻结？谁批准？', C.red],
  ];
  stages.forEach((st, i) => {
    const x = 0.72 + i * 3.12;
    roundRect(s, x, 2.15, 2.45, 2.7, i === 0 ? C.fog : C.white, C.line, { shadow: i > 0 });
    addText(s, `0${i + 1}`, x + 0.2, 2.36, 0.42, 0.34, { fontSize: 12, bold: true, color: st[2] });
    addText(s, st[0], x + 0.2, 2.9, 2.05, 0.45, { fontSize: 21, bold: true, color: st[2], align: 'center' });
    addText(s, st[1], x + 0.25, 3.66, 1.95, 0.74, { fontSize: 14, color: C.graphite, align: 'center' });
    if (i < 3) arrow(s, x + 2.48, 3.48, x + 2.95, 3.48, C.teal, 2.1);
  });
  rect(s, 0.72, 5.5, 11.88, 0.72, C.mint, C.mint);
  addText(s, '真正的跃迁：让业务用户、AI 与系统都用同一组对象、判断和行动契约。', 1.0, 5.5, 11.3, 0.72, { align: 'center', fontSize: 19, bold: true, color: C.teal });
  addNotes(s, ['文章中的 Palantir 操作本体论强调“理解+操作”。这里把它展开为四层操作语言。']);
}

// 7. Definition
{
  const s = pptx.addSlide(); addHeader(s, 7, '01 · 为什么', 'Ontology 的工程定义：共享概念模型的形式化、明确化描述');
  const words = [
    ['共享', '不是某个系统的私有字段表，而是跨角色可对齐的业务语言', C.teal],
    ['概念模型', '描述业务世界中的对象、关系、判断和行动', C.blue],
    ['形式化', '机器可以校验、查询、编译和执行', C.violet],
    ['明确化', '身份、方向、基数、证据、版本与权威不靠猜', C.amber],
  ];
  words.forEach((w, i) => {
    const x = i % 2 === 0 ? 0.85 : 6.82;
    const y = i < 2 ? 2.05 : 4.22;
    addCard(s, x, y, 5.65, 1.72, w[0], w[1], w[2], C.white);
  });
  addText(s, '注意：它描述的不只是“事实是什么”，还描述“值从哪来、如何判断、允许做什么”。', 1.0, 6.22, 11.3, 0.46, { align: 'center', fontSize: 17, bold: true, color: C.red });
  addNotes(s, ['Tom Gruber 的经典定义来自文章引用。本页用工程语言拆开四个关键词。']);
}

// 8. Ontology != graph DB
{
  const s = pptx.addSlide(); addHeader(s, 8, '01 · 为什么', '关键校正：Ontology 不等于图数据库');
  rect(s, 0.72, 1.95, 5.6, 4.62, C.paleRed, C.paleRed);
  rect(s, 7.0, 1.95, 5.6, 4.62, C.mint, C.mint);
  addText(s, '常见误解', 1.05, 2.22, 4.95, 0.45, { fontSize: 22, bold: true, color: C.red, align: 'center' });
  addBullets(s, ['节点=对象，边=关系，所以已经完成本体', '图中可以直接修改事实', '图数据库是唯一权威存储', '连边越多，知识越丰富'], 1.15, 2.95, 4.65, 2.8, { fontSize: 16, color: C.graphite });
  addText(s, '正确边界', 7.35, 2.22, 4.9, 0.45, { fontSize: 22, bold: true, color: C.teal, align: 'center' });
  addBullets(s, ['Ontology 是语义与运行契约', 'Registry 是权威写入口', 'Graph/Search/Vector 是可重建读模型', '价值来自可判断、可行动、可追溯'], 7.45, 2.95, 4.6, 2.8, { fontSize: 16, color: C.graphite });
  addText(s, '图技术非常适合承载关系遍历，但不能替代语义所有权、版本和治理。', 2.05, 6.22, 9.2, 0.42, { align: 'center', fontSize: 17, bold: true, color: C.ink });
  addNotes(s, ['这是对原文“本体就是图模型”的必要工程校正。']);
}

// 9. Why now
{
  const s = pptx.addSlide(); addHeader(s, 9, '01 · 为什么', '为什么现在重新需要 Ontology？机器第一次被要求理解并行动');
  const cols = [
    ['过去的信息系统', '人理解语义\n系统保存和计算', C.muted, C.fog],
    ['今天的认知系统', '机器需要理解\n推理、解释和建议', C.blue, C.paleBlue],
    ['生产环境要求', '高确定性\n可重复、稳定、可审计', C.red, C.paleRed],
  ];
  cols.forEach((c, i) => {
    const x = 0.82 + i * 4.15;
    roundRect(s, x, 2.0, 3.65, 3.85, c[3], c[3]);
    circle(s, x + 1.4, 2.35, 0.82, c[2], String(i + 1), C.white, 18);
    addText(s, c[0], x + 0.3, 3.45, 3.05, 0.45, { align: 'center', fontSize: 20, bold: true, color: c[2] });
    addText(s, c[1], x + 0.42, 4.25, 2.82, 0.9, { align: 'center', fontSize: 18, color: C.graphite });
  });
  addText(s, 'Ontology 不是为了让图更漂亮，而是给机器一套不会随 Prompt 漂移的业务边界。', 1.2, 6.25, 10.9, 0.45, { align: 'center', fontSize: 18, bold: true, color: C.teal });
  addNotes(s, ['文章把变化概括为从信息系统到认知系统。本页增加生产系统的确定性要求。']);
}

// 10. Five first-class objects
{
  const s = pptx.addSlide(); addHeader(s, 10, '02 · 建模', '五类核心对象：谁、怎么连、如何判断、允许做什么、值从哪来');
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
  addNotes(s, ['原文提到对象、关系、操作动作和 AI 接入。本课程补上 Logic 与 SourceBinding。']);
}

// 11. Definition vs instance
{
  const s = pptx.addSlide(); addHeader(s, 11, '02 · 建模', '定义不是数据，实例不是模型：先把四层分清');
  const layers = [
    ['L0', '平台 DSL', '语法、语义与执行模型；极低频变化', C.ink],
    ['L1', 'Domain Release', '领域对象、关系、Logic、Action 与契约', C.teal],
    ['L2', 'Tenant Overlay', '客户增量属性、绑定和参数；不能破坏 L1', C.amber],
    ['L3', 'Instance Data', '运行中的具体对象、关系、状态与证据', C.blue],
  ];
  layers.forEach((l, i) => {
    const y = 1.95 + i * 1.12;
    rect(s, 1.05, y, 1.0, 0.78, l[3], l[3]);
    addText(s, l[0], 1.05, y, 1.0, 0.78, { align: 'center', bold: true, fontSize: 20, color: C.white });
    rect(s, 2.05, y, 3.0, 0.78, C.white, C.line);
    addText(s, l[1], 2.3, y, 2.5, 0.78, { bold: true, fontSize: 18, color: l[3] });
    rect(s, 5.05, y, 7.15, 0.78, i === 3 ? C.paleBlue : C.fog, C.line);
    addText(s, l[2], 5.35, y, 6.55, 0.78, { fontSize: 15, color: C.graphite });
  });
  addText(s, '最常见错误：把某个客户的一行实例数据，写进 L0/L1 的通用定义。', 1.1, 6.48, 11.0, 0.4, { align: 'center', fontSize: 17, bold: true, color: C.red });
  addNotes(s, ['强调 Domain 是语义所有权边界，ModelPack/Solution 是交付组合，不取得语义所有权。']);
}

// 12. SourceBinding
{
  const s = pptx.addSlide(); addHeader(s, 12, '02 · 建模', 'SourceBinding：连接源系统与业务语义的“翻译对象”');
  const boxes = [
    ['源记录', 'document_no\nsource revision', C.fog, C.muted],
    ['SourceBinding', '字段映射\n权威/刷新/权限', C.paleAmber, C.amber],
    ['Candidate', '对象/关系候选\n置信度+证据', C.paleBlue, C.blue],
    ['正式事实', 'quality_state\nschema_revision', C.mint, C.teal],
  ];
  boxes.forEach((b, i) => {
    const x = 0.75 + i * 3.12;
    roundRect(s, x, 2.12, 2.55, 2.35, b[2], b[2]);
    addText(s, b[0], x + 0.18, 2.48, 2.2, 0.4, { align: 'center', fontSize: 20, bold: true, color: b[3] });
    addText(s, b[1], x + 0.28, 3.2, 2.0, 0.72, { align: 'center', fontSize: 14, color: C.graphite });
    if (i < 3) arrow(s, x + 2.6, 3.28, x + 3.02, 3.28, C.teal, 2.0);
  });
  rect(s, 2.0, 5.16, 9.3, 0.82, C.ink, C.ink);
  addText(s, 'evidence anchor 贯穿全链：页码/段落、记录主键、时间区间、内容哈希', 2.3, 5.16, 8.7, 0.82, { align: 'center', fontSize: 18, bold: true, color: C.white });
  addText(s, '没有 SourceBinding，字段值只是“从某处来的”；有了它，平台知道谁有变更权威。', 1.2, 6.32, 10.9, 0.42, { align: 'center', fontSize: 16, color: C.graphite });
  addNotes(s, ['文章谈打破数据孤岛。本页说明不必全部搬迁：可通过绑定、引用和必要快照形成事实链。']);
}

// 13. Logic vs Action
{
  const s = pptx.addSlide(); addHeader(s, 13, '02 · 建模', 'Logic 与 Action 必须分开：判断正确，不等于可以执行');
  rect(s, 0.8, 2.0, 5.65, 4.2, C.paleViolet, C.paleViolet);
  rect(s, 6.88, 2.0, 5.65, 4.2, C.paleRed, C.paleRed);
  addText(s, 'Logic · 如何判断', 1.18, 2.32, 4.9, 0.52, { align: 'center', fontSize: 23, bold: true, color: C.violet });
  addText(s, 'intent\nreads / evidence\nresolution\noutput schema\nfailure policy / tests', 1.55, 3.15, 4.2, 2.1, { align: 'center', fontSize: 19, color: C.graphite });
  addText(s, 'Action · 允许做什么', 7.25, 2.32, 4.9, 0.52, { align: 'center', fontSize: 23, bold: true, color: C.red });
  addText(s, 'actor / permission\nparameters\napproval\nidempotency\nexecutor / receipt', 7.62, 3.15, 4.2, 2.1, { align: 'center', fontSize: 19, color: C.graphite });
  circle(s, 6.14, 3.58, 1.05, C.ink, '≠', C.white, 27);
  addText(s, 'Logic 可以输出 Action proposal；最终执行权来自 Action 契约和业务责任。', 1.25, 6.45, 10.85, 0.38, { align: 'center', fontSize: 17, bold: true, color: C.ink });
  addNotes(s, ['用这页纠正“流程编排=业务逻辑”的误解。流程回答顺序，Logic 回答判断，Action 回答权限与执行。']);
}

// 14. Fact, knowledge, inference
{
  const s = pptx.addSlide(); addHeader(s, 14, '02 · 建模', '事实、知识、推理结果：不要混在同一张图里');
  const rows = [
    ['事实 Fact', '发生了什么', '源记录+证据+时间+质量状态', C.blue],
    ['知识 Knowledge', '如何理解与判断', 'Ontology/Logic/Policy+版本+所有者', C.teal],
    ['推理结果 Result', '本次得出什么', '输入引用+Logic/model/tool revision+receipt', C.violet],
    ['分析视图 View', '围绕什么问题观察', 'ViewSpec+as_of+局部图/报告', C.amber],
  ];
  rows.forEach((r, i) => {
    const y = 1.95 + i * 1.05;
    rect(s, 0.8, y, 2.15, 0.76, r[3], r[3]);
    addText(s, r[0], 0.8, y, 2.15, 0.76, { align: 'center', bold: true, fontSize: 17, color: C.white });
    rect(s, 2.95, y, 2.45, 0.76, C.white, C.line);
    addText(s, r[1], 3.15, y, 2.05, 0.76, { fontSize: 15, bold: true });
    rect(s, 5.4, y, 6.95, 0.76, i % 2 ? C.fog : C.paper, C.line);
    addText(s, r[2], 5.7, y, 6.35, 0.76, { fontSize: 14.5, color: C.graphite });
  });
  addText(s, 'AI 生成的解释默认是 Result 或 Candidate；没有评审与发布，不得冒充正式 Knowledge。', 1.05, 6.42, 11.25, 0.42, { align: 'center', fontSize: 17, bold: true, color: C.red });
  addNotes(s, ['重点强调图谱可视化中不同节点类型的权威状态。']);
}

// 15. Operational ontology loop
{
  const s = pptx.addSlide(); addHeader(s, 15, '02 · 建模', '操作型 Ontology：理解与行动组成闭环');
  const nodes = [
    { x: 0.75, t: '连接', b: 'SourceBinding\nRawEvidence', c: C.blue },
    { x: 3.2, t: '对象化', b: 'Entity / Relation\n可信事实', c: C.teal },
    { x: 5.65, t: '判断', b: 'Logic\n理由+证据', c: C.violet },
    { x: 8.1, t: '行动', b: 'Action proposal\n人审/执行', c: C.red },
    { x: 10.55, t: '复盘', b: 'ActionLog / Eval\nGap / Proposal', c: C.amber },
  ];
  nodes.forEach((n, i) => {
    circle(s, n.x + 0.68, 2.18, 0.78, n.c, String(i + 1), C.white, 17);
    addText(s, n.t, n.x, 3.15, 2.15, 0.38, { align: 'center', fontSize: 20, bold: true, color: n.c });
    addText(s, n.b, n.x + 0.08, 3.76, 2.0, 0.72, { align: 'center', fontSize: 13.5, color: C.graphite });
    if (i < 4) arrow(s, n.x + 1.55, 2.57, nodes[i + 1].x + 0.57, 2.57, C.line, 1.7);
  });
  line(s, 1.62, 4.78, 10.03, 0, C.amber, 2.2);
  addText(s, '返回知识改进', 5.12, 4.58, 3.08, 0.34, { align: 'center', fontSize: 12.5, bold: true, color: C.amber, fill: C.paper });
  addText(s, '失败不是终点：只有转成证据化 Gap、ChangeProposal 和回归用例，才会形成知识飞轮。', 1.2, 5.43, 10.9, 0.78, { align: 'center', fontSize: 18, bold: true, color: C.ink });
  addNotes(s, ['文章强调理解+操作。本课程补上回执、评测与变更治理，闭环才可持续。']);
}

// 16. Change lifecycle
{
  const s = pptx.addSlide(); addHeader(s, 16, '03 · 工程', 'AI 辅助建模的唯一正式路径：提案，不是直接写入');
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
  addNotes(s, ['呼应 Cognitive AI Knowledge Design：对话是入口，ChangeProposal 是正式接缝。']);
}

// 17. Fact ingestion
{
  const s = pptx.addSlide(); addHeader(s, 17, '03 · 工程', '模型输出如何成为事实：Candidate Ledger + TrustGate');
  const steps = [
    ['RawEvidence', '原文/源记录', C.muted], ['Candidate', '模型或规则提议', C.blue],
    ['TrustGate', 'schema/identity/conflict', C.amber], ['ReviewDecision', '人做语义裁决', C.red],
    ['Fact Registry', '正式事实+provenance', C.teal],
  ];
  steps.forEach((st, i) => {
    const x = 0.75 + i * 2.48;
    roundRect(s, x, 2.15, 2.0, 2.2, C.white, st[2], { lineWidth: 1.4, shadow: true });
    addText(s, st[0], x + 0.15, 2.55, 1.7, 0.38, { align: 'center', fontSize: 16, bold: true, color: st[2] });
    addText(s, st[1], x + 0.2, 3.25, 1.6, 0.58, { align: 'center', fontSize: 13, color: C.graphite });
    if (i < 4) arrow(s, x + 2.02, 3.22, x + 2.38, 3.22, C.line, 1.7);
  });
  rect(s, 1.05, 5.1, 11.2, 0.95, C.ink, C.ink);
  addText(s, 'Skill 可以判断“像不像”，但 candidate_state、identity、conflict、quality_state 与 provenance 必须由平台统一控制。', 1.35, 5.1, 10.6, 0.95, { align: 'center', fontSize: 17, bold: true, color: C.white });
  addText(s, '结构合法 ≠ 事实可信', 4.95, 6.35, 3.5, 0.35, { align: 'center', fontSize: 18, bold: true, color: C.red });
  addNotes(s, ['用一个错误抽取例子说明：JSON 合规只证明结构，不证明事实。']);
}

// 18. OAG
{
  const s = pptx.addSlide(); addHeader(s, 18, '03 · 工程', 'OAG：让应用和 Agent 读取有权限、有时间、有证据的对象图');
  roundRect(s, 0.78, 2.05, 2.55, 3.65, C.ink, C.ink);
  addText(s, '调用方', 1.15, 2.4, 1.8, 0.4, { align: 'center', fontSize: 18, bold: true, color: C.amber });
  addText(s, '业务应用\n分析视图\nCodex / Claw\n外部系统', 1.2, 3.18, 1.7, 1.65, { align: 'center', fontSize: 18, color: C.white });
  arrow(s, 3.4, 3.86, 4.25, 3.86, C.teal, 2.5);
  roundRect(s, 4.35, 2.05, 4.58, 3.65, C.mint, C.teal, { lineWidth: 1.4 });
  addText(s, 'OAG Query Contract', 4.78, 2.42, 3.7, 0.42, { align: 'center', fontSize: 22, bold: true, color: C.teal });
  addText(s, 'type / relation depth\nas_of / quality_state\nRBAC / quantity / timeout\nevidence refs', 5.05, 3.18, 3.15, 1.78, { align: 'center', fontSize: 18, color: C.graphite });
  arrow(s, 9.02, 3.86, 9.9, 3.86, C.teal, 2.5);
  roundRect(s, 10.0, 2.05, 2.55, 3.65, C.white, C.line, { shadow: true });
  addText(s, '返回', 10.38, 2.4, 1.8, 0.4, { align: 'center', fontSize: 18, bold: true, color: C.blue });
  addText(s, '对象与关系\n质量状态\n版本与时间\n证据摘要', 10.42, 3.18, 1.7, 1.65, { align: 'center', fontSize: 18, color: C.graphite });
  addText(s, 'Graph 是 OAG 的一种查询投影；OAG 的责任是边界、权限、时间和证据。', 1.25, 6.25, 10.85, 0.42, { align: 'center', fontSize: 17, bold: true, color: C.ink });
  addNotes(s, ['强调 OAG 不是任意图遍历。所有查询都必须有深度、数量、时间与权限边界。']);
}

// 19. Runtime boundary
{
  const s = pptx.addSlide(); addHeader(s, 19, '03 · 工程', 'Cognitive 不托管唯一 Runtime：知识可移植，执行端可替换');
  const top = [
    ['Cognitive', 'Ontology / Logic / Action\n编译 · 版本 · 发布 · Eval', C.teal, C.mint],
    ['Logic Skill', 'manifest / DAG / MCP\nI/O / refs / capability', C.violet, C.paleViolet],
    ['Claw', 'Agent loop / 模型\n工具执行 / DAG 门控', C.red, C.paleRed],
  ];
  top.forEach((b, i) => {
    const x = 0.8 + i * 4.18;
    roundRect(s, x, 2.05, 3.55, 2.3, b[3], b[2], { lineWidth: 1.3 });
    addText(s, b[0], x + 0.3, 2.38, 2.95, 0.42, { align: 'center', fontSize: 22, bold: true, color: b[2] });
    addText(s, b[1], x + 0.35, 3.14, 2.85, 0.78, { align: 'center', fontSize: 14.5, color: C.graphite });
    if (i < 2) arrow(s, x + 3.6, 3.18, x + 4.05, 3.18, C.ink, 2.0);
  });
  addText(s, 'ActionLog / CaseRun / Tool Receipt', 4.1, 4.52, 5.35, 0.36, { align: 'center', fontSize: 16.5, bold: true, color: C.amber });
  line(s, 2.15, 5.0, 8.85, 0, C.amber, 2.3);
  addCard(s, 1.0, 5.35, 3.35, 1.05, '跨 Claw 一致性', '同一 Gold、同一 Skill 契约、同一受治理结果', C.teal, C.white);
  addCard(s, 4.98, 5.35, 3.35, 1.05, '日志边界', '平台收业务回执；原始 debug log 可留执行域', C.amber, C.white);
  addCard(s, 8.95, 5.35, 3.35, 1.05, '知识回流', '失败报告→Gap→ChangeProposal→新 Release', C.red, C.white);
  addNotes(s, ['以 Codex 为首个 Claw 示例。兼容不是声明出来的，而是用相同 Evaluation Kit 测出来的。']);
}

// 20. Storage boundary
{
  const s = pptx.addSlide(); addHeader(s, 20, '03 · 工程', '存储边界：一个权威写入口，多个可重建读模型');
  roundRect(s, 4.18, 1.95, 4.95, 1.15, C.ink, C.ink);
  addText(s, 'Definition Registry + Fact Registry', 4.45, 1.95, 4.4, 1.15, { align: 'center', fontSize: 21, bold: true, color: C.white });
  const projections = [
    ['Graph', '关系遍历', C.teal], ['Search', '关键词/筛选', C.blue], ['Vector', '语义召回', C.violet], ['Warehouse', '聚合分析', C.amber],
  ];
  projections.forEach((p, i) => {
    const x = 0.78 + i * 3.12;
    line(s, Math.min(6.65, x + 1.15), 3.15, Math.abs(x + 1.15 - 6.65), 0.9, C.line, 1.5);
    roundRect(s, x, 4.12, 2.35, 1.55, C.white, p[2], { lineWidth: 1.2, shadow: true });
    addText(s, p[0], x + 0.2, 4.4, 1.95, 0.38, { align: 'center', fontSize: 20, bold: true, color: p[2] });
    addText(s, p[1], x + 0.25, 4.95, 1.85, 0.34, { align: 'center', fontSize: 14, color: C.graphite });
  });
  addText(s, '任何读模型都可以删除并从 Registry + changelog 重建；禁止在投影中直接修正式事实。', 1.05, 6.25, 11.25, 0.42, { align: 'center', fontSize: 17, bold: true, color: C.red });
  addNotes(s, ['这是对“图数据库是本体最佳存储”观点的边界化表达：图适合读取，不必成为唯一权威。']);
}

// 21. Need assessment
{
  const s = pptx.addSlide(); addHeader(s, 21, '03 · 工程', '哪些企业应优先做 Ontology？命中三项以上，再选一个决策试点');
  const checks = [
    ['跨系统重复对象', '客户/企业/事项在多个系统重复出现'],
    ['强监管与可解释', '结论必须说明责任、规则和证据'],
    ['复杂运营网络', '上下游、事件、规则持续耦合'],
    ['高异构知识', '结构化数据、文档、事件、规则并存'],
    ['高人工推理成本', '人能理解，系统反复拼档案'],
  ];
  checks.forEach((c, i) => {
    const x = i < 3 ? 0.75 + i * 4.15 : 2.82 + (i - 3) * 4.15;
    const y = i < 3 ? 2.0 : 4.18;
    addCard(s, x, y, 3.7, 1.62, c[0], c[1], [C.teal, C.blue, C.violet, C.amber, C.red][i], C.white);
  });
  addText(s, '命中条件只说明“值得尝试”，不意味着要先做全企业本体。', 2.3, 6.22, 8.7, 0.38, { align: 'center', fontSize: 18, bold: true, color: C.ink });
  addNotes(s, ['文章给出五类适用企业。本课程把它转成试点筛选条件。']);
}

// 22. Roadmap
{
  const s = pptx.addSlide(); addHeader(s, 22, '03 · 工程', '企业落地路线：不要从“全企业图谱”开始，从一个业务判断开始');
  const phases = [
    ['01', '最小决策链', '1 个判断\n3–5 个对象\n2–3 个来源\n1 组 Gold', C.teal],
    ['02', '可信事实链', 'SourceBinding\nCandidate/TrustGate\nEvidence/Review', C.blue],
    ['03', '可移植运行', 'Logic Skill\nOAG / Action\nActionLog', C.violet],
    ['04', '知识飞轮', '失败报告\nGap / Proposal\n回归与新 Release', C.amber],
  ];
  phases.forEach((p, i) => {
    const x = 0.72 + i * 3.12;
    roundRect(s, x, 2.0, 2.58, 3.72, C.white, p[3], { lineWidth: 1.3, shadow: true });
    addText(s, p[0], x + 0.18, 2.24, 0.55, 0.35, { fontSize: 14, bold: true, color: p[3] });
    addText(s, p[1], x + 0.2, 2.92, 2.18, 0.45, { align: 'center', fontSize: 20, bold: true, color: p[3] });
    addText(s, p[2], x + 0.32, 3.8, 1.94, 1.22, { align: 'center', fontSize: 16, color: C.graphite });
    if (i < 3) arrow(s, x + 2.62, 3.82, x + 3.02, 3.82, C.line, 1.7);
  });
  addText(s, '每一阶段都有可验收产物；不要用“图有多少节点”当成进度。', 1.65, 6.18, 10.05, 0.42, { align: 'center', fontSize: 18, bold: true, color: C.red });
  addNotes(s, ['文章的四阶段被改写为可验收工程路径。']);
}

// 23. Workshop intro
{
  const s = pptx.addSlide(); s.background = { color: C.ink };
  label(s, '04 · 工作坊', 0.72, 0.55, 1.5, C.amber, C.paleAmber);
  addText(s, 'EventRouting：把一次拟办变成可治理知识链', 0.78, 1.35, 8.7, 0.72, { fontSize: 31, bold: true, color: C.white });
  addText(s, '案例范围：一份来文中的一个 WorkItem', 0.8, 2.25, 6.8, 0.4, { fontSize: 17, color: 'C8D5CF' });
  const steps = ['识别事项', '找到职责证据', '判断责任单位', '生成拟办建议', '人审与签发', '失败复盘'];
  steps.forEach((st, i) => {
    const x = 0.75 + i * 2.05;
    circle(s, x, 3.4, 0.58, [C.blue, C.teal, C.violet, C.red, C.amber, C.green][i], String(i + 1), C.white, 13);
    addText(s, st, x - 0.35, 4.15, 1.28, 0.54, { align: 'center', fontSize: 14, bold: true, color: C.white });
    if (i < 5) arrow(s, x + 0.65, 3.69, x + 1.85, 3.69, '7D8982', 1.5);
  });
  rect(s, 0.78, 5.45, 11.78, 0.84, C.teal, C.teal);
  addText(s, '目标不是画完整业务流程，而是让每个结论都能回答：基于什么、谁判断、谁批准、谁执行、结果如何。', 1.08, 5.45, 11.18, 0.84, { align: 'center', fontSize: 18, bold: true, color: C.white });
  addNotes(s, ['分组：每组 3–5 人。发放学员练习单。']);
}

// 24. Exercise 1
{
  const s = pptx.addSlide(); addHeader(s, 24, '04 · 工作坊', '练习一：把案例拆成五类核心对象', '10 分钟小组设计 + 5 分钟互评');
  const cols = [
    ['Entity', '有身份和生命周期的业务事物', C.teal], ['Relation', '对象之间有方向和语义的连接', C.blue],
    ['Logic', '一个稳定业务判断', C.violet], ['Action', '受权限治理的外部行动', C.red],
    ['SourceBinding', '来源到业务字段的受控翻译', C.amber],
  ];
  cols.forEach((c, i) => {
    const x = 0.58 + i * 2.55;
    roundRect(s, x, 2.1, 2.15, 3.35, C.white, c[2], { lineWidth: 1.1 });
    addText(s, c[0], x + 0.12, 2.4, 1.91, 0.38, { align: 'center', fontSize: 15, bold: true, color: c[2] });
    addText(s, c[1], x + 0.22, 3.12, 1.71, 0.72, { align: 'center', fontSize: 13, color: C.graphite });
    line(s, x + 0.28, 4.25, 1.58, 0, C.line, 1.0);
    line(s, x + 0.28, 4.65, 1.58, 0, C.line, 1.0);
    line(s, x + 0.28, 5.05, 1.58, 0, C.line, 1.0);
  });
  addText(s, '互评问题：有没有把表、页面、报告或流程步骤误当成 Entity？', 1.35, 6.15, 10.65, 0.42, { align: 'center', fontSize: 18, bold: true, color: C.red });
  addNotes(s, ['讲师只提醒身份与生命周期，不立即给参考答案。']);
}

// 25. Exercise 2
{
  const s = pptx.addSlide(); addHeader(s, 25, '04 · 工作坊', '练习二：把一句业务经验写成 LogicDef', '15 分钟；重点不是语法，而是判断边界');
  rect(s, 0.78, 1.98, 4.25, 4.55, C.ink, C.ink);
  addText(s, '业务经验', 1.12, 2.28, 3.55, 0.4, { align: 'center', fontSize: 18, bold: true, color: C.amber });
  addText(s, '“跨部门事项应按每个 WorkItem 分别判断主责；必须引用职责条款。找不到依据时，不得强行给出正式主办结论。”', 1.2, 3.05, 3.42, 2.35, { align: 'center', fontSize: 18, color: C.white });
  const fields = ['intent', 'reads', 'resolution.kind', 'evidence_requirements', 'output_schema', 'failure_policy', 'owner', 'tests'];
  fields.forEach((f, i) => {
    const x = i < 4 ? 5.55 : 9.1;
    const y = 2.0 + (i % 4) * 1.06;
    addText(s, f, x, y, 2.9, 0.32, { fontSize: 13.5, bold: true, color: i < 4 ? C.violet : C.teal });
    line(s, x, y + 0.62, 2.85, 0, C.line, 1.1);
  });
  addText(s, '检查：这是一个“判断”，还是把整段办理流程写成了 Prompt？', 5.55, 6.28, 6.35, 0.38, { align: 'center', fontSize: 17, bold: true, color: C.red });
  addNotes(s, ['要求每组必须写 failure_policy。证据不足时输出 needs_review，而不是猜答案。']);
}

// 26. Exercise 3
{
  const s = pptx.addSlide(); addHeader(s, 26, '04 · 工作坊', '练习三：AI、平台和人，分别负责什么？');
  const cols = [
    ['AI 可起草', C.blue, C.paleBlue, ['对象/关系候选', 'Logic 草案', 'diff 与影响说明', '失败用例建议']],
    ['平台确定性执行', C.amber, C.paleAmber, ['schema/引用校验', 'identity/conflict', '状态机与幂等', '版本、审计、ActionLog']],
    ['必须人审', C.red, C.paleRed, ['语义争议', '破坏性变更', '正式 Release', '高风险 Action']],
  ];
  cols.forEach((c, i) => {
    const x = 0.8 + i * 4.18;
    rect(s, x, 2.0, 3.62, 4.05, c[2], c[2]);
    addText(s, c[0], x + 0.3, 2.32, 3.02, 0.46, { align: 'center', fontSize: 22, bold: true, color: c[1] });
    addBullets(s, c[3], x + 0.52, 3.16, 2.65, 2.05, { fontSize: 16, color: C.graphite });
  });
  addText(s, '红线：AI 不得自改、自批、自发布，也不得绕过 Action 契约直接写业务系统。', 1.05, 6.42, 11.25, 0.42, { align: 'center', fontSize: 17, bold: true, color: C.red });
  addNotes(s, ['让学员先分类练习单中的八项动作，再展示本页。']);
}

// 27. Reference model
{
  const s = pptx.addSlide(); addHeader(s, 27, '04 · 工作坊', '参考模型：一条最小可重放的拟办知识链');
  const ents = [
    { x: 0.7, t: 'IncomingDocument', c: C.blue }, { x: 3.18, t: 'WorkItem', c: C.teal },
    { x: 5.66, t: 'Responsibility\nClause', c: C.amber }, { x: 8.14, t: 'Organization', c: C.violet },
    { x: 10.62, t: 'DraftingDecision', c: C.red },
  ];
  ents.forEach((e, i) => {
    roundRect(s, e.x, 2.0, 1.98, 1.0, C.white, e.c, { lineWidth: 1.2 });
    addText(s, e.t, e.x + 0.08, 2.0, 1.82, 1.0, { align: 'center', fontSize: 13.5, bold: true, color: e.c });
    if (i < 4) arrow(s, e.x + 2.0, 2.5, ents[i + 1].x - 0.08, 2.5, C.line, 1.5);
  });
  roundRect(s, 3.15, 3.75, 3.2, 1.25, C.paleViolet, C.violet);
  addText(s, 'Logic\ndetermine_responsible_org', 3.35, 3.75, 2.8, 1.25, { align: 'center', fontSize: 14.5, bold: true, color: C.violet });
  roundRect(s, 7.0, 3.75, 3.2, 1.25, C.paleRed, C.red);
  addText(s, 'Action\nsubmit_drafting_proposal', 7.2, 3.75, 2.8, 1.25, { align: 'center', fontSize: 15.5, bold: true, color: C.red });
  arrow(s, 6.38, 4.38, 6.92, 4.38, C.ink, 2.0);
  addText(s, 'evidence refs', 1.15, 5.55, 2.2, 0.34, { align: 'center', fontSize: 14, bold: true, color: C.amber });
  arrow(s, 3.45, 5.72, 9.88, 5.72, C.amber, 2.0);
  addText(s, 'ActionLog：case / skill / ontology / model / tool / approver / executor / result', 3.4, 5.43, 6.55, 0.55, { align: 'center', fontSize: 14.5, bold: true, color: C.ink });
  rect(s, 1.1, 6.28, 11.1, 0.45, C.mint, C.mint);
  addText(s, '可重放标准：固定输入引用与所有 revision 后，结论、证据和执行回执能够重新生成并解释差异。', 1.35, 6.28, 10.6, 0.45, { align: 'center', fontSize: 15.5, bold: true, color: C.teal });
  addNotes(s, ['对照练习单参考答案。说明关系名称与基数也需要正式定义。']);
}

// 28. Summary and source
{
  const s = pptx.addSlide(); s.background = { color: C.dark };
  label(s, '结课', 0.72, 0.55, 1.05, C.teal, C.mint);
  addText(s, '带走五条判断', 0.78, 1.25, 5.4, 0.65, { fontSize: 31, bold: true, color: C.white });
  const truths = [
    ['1', 'Ontology 是业务语义与运行契约，不是图数据库别名。', C.teal],
    ['2', '对象和关系之外，还需要 Logic、Action 与 SourceBinding。', C.blue],
    ['3', 'AI 生成 Candidate 和 Proposal；正式知识必须校验、评审、发布。', C.violet],
    ['4', '一个权威 Registry，多种可重建读模型；图用于查询和解释。', C.amber],
    ['5', '从一个可评测业务判断开始，用 ActionLog 把失败变成知识。', C.red],
  ];
  truths.forEach((t, i) => {
    const y = 2.05 + i * 0.78;
    circle(s, 0.85, y, 0.48, t[2], t[0], C.white, 12);
    addText(s, t[1], 1.58, y - 0.02, 10.65, 0.52, { fontSize: 17, bold: i === 4, color: C.white });
  });
  addText(s, '课程来源', 0.85, 6.2, 1.2, 0.3, { fontSize: 11, bold: true, color: C.amber });
  addText(s, 'OSCHINA / NebulaGraph：Palantir 本体论爆火后，图数据库正在成为工程实践的最佳技术（2026-04-24）', 2.0, 6.2, 10.2, 0.3, { fontSize: 10.5, color: 'BCC7C1' });
  addText(s, SOURCE_URL, 2.0, 6.57, 10.2, 0.28, { fontSize: 9.5, color: '89BDB2', hyperlink: { url: SOURCE_URL } });
  addText(s, '注：课程为重组与工程校正，不沿用原文市场数字或产品实现主张。', 0.85, 6.95, 11.3, 0.25, { fontSize: 9.5, color: '8F9B95' });
  addNotes(s, ['回到第 3 页三个问题，让学员重新回答。']);
}

// 29. Visual reference: moat
{
  const s = pptx.addSlide(); s.background = { color: C.paper };
  label(s, '附录 · 视觉化', 0.72, 0.5, 1.45, C.teal, C.mint);
  addText(s, '企业的 AI 护城河：资源不是终点，理解与反馈才会累积', 0.78, 1.15, 11.7, 0.62, { fontSize: 27, bold: true, color: C.ink });
  roundRect(s, 0.72, 2.0, 6.42, 3.48, C.white, C.line, { lineWidth: 1.2, shadow: true });
  s.addImage({
    path: '/var/folders/49/5lxf2g513cq2lcprn124ycy80000gn/T/codex-clipboard-5c5d1b37-d5a7-422e-af7a-362baaf7805e.png',
    x: 0.83, y: 2.1, w: 6.2, h: 3.28,
    altText: '企业 AI 护城河参考图：数据、模型、算力与持续领先',
  });
  addText(s, '参考图：把护城河拆成数据、模型、算力三类资源', 0.82, 5.62, 6.22, 0.3, { fontSize: 10.5, color: C.muted, align: 'center' });

  const cards = [
    ['数据 / 知识', '私有、稀缺、持续累积；只有被对象化、绑定来源，才可复用。', C.blue, C.paleBlue],
    ['模型 / 能力', '可以替换与迁移；模型本身不是业务语义的所有者。', C.violet, C.paleViolet],
    ['算力 / 执行', '带来成本与稳定性优势；真正的业务壁垒来自反馈后的判断闭环。', C.amber, C.paleAmber],
  ];
  cards.forEach((c, i) => {
    const y = 2.0 + i * 1.18;
    roundRect(s, 7.55, y, 5.0, 0.92, c[3], c[2], { lineWidth: 1.1 });
    circle(s, 7.82, y + 0.2, 0.5, c[2], String(i + 1), C.white, 13);
    addText(s, c[0], 8.52, y + 0.16, 1.5, 0.3, { fontSize: 16, bold: true, color: c[2] });
    addText(s, c[1], 10.05, y + 0.12, 2.2, 0.52, { fontSize: 12.2, color: C.graphite, valign: 'mid' });
  });
  rect(s, 7.55, 5.78, 5.0, 0.72, C.ink, C.ink);
  addText(s, '课程判断：护城河 = 可累积的业务知识 × 可解释的运行反馈', 7.78, 5.78, 4.55, 0.72, { fontSize: 15.2, bold: true, color: C.white, align: 'center' });
  addText(s, 'FROM DATA TO KNOWLEDGE', 0.72, 7.12, 3.6, 0.18, { fontSize: 8.5, bold: true, color: C.muted, charSpacing: 1.2 });
  addText(s, 'Cognitive · Ontology Training', 10.1, 7.1, 2.6, 0.2, { fontSize: 9, color: C.muted, align: 'right' });
  addNotes(s, ['这页用用户提供的图片做视觉引子。讲解重点：数据、模型、算力都只是资源，Ontology 把资源变成可复用的业务语义与运行契约。', '原图中的比例数字不作为本课程结论。']);
}

// 30. Cognitive moat loop
{
  const s = pptx.addSlide(); s.background = { color: C.dark };
  label(s, '附录 · 视觉化', 0.72, 0.5, 1.45, C.teal, C.mint);
  addText(s, '从资源护城河，到知识护城河', 0.78, 1.15, 8.2, 0.62, { fontSize: 31, bold: true, color: C.white });
  addText(s, 'Cognitive 不占有客户的执行端，而是让每次运行都能沉淀为下一次更好的判断。', 0.8, 1.9, 10.8, 0.36, { fontSize: 15, color: 'C4D1CA' });

  const left = [
    ['数据', '原文 · 事件 · API', C.blue],
    ['模型', '可替换的推理能力', C.violet],
    ['算力', '成本 · 稳定性 · 执行', C.amber],
  ];
  left.forEach((v, i) => {
    const y = 2.7 + i * 1.08;
    roundRect(s, 0.9, y, 2.3, 0.72, v[2], v[2]);
    addText(s, v[0], 1.08, y + 0.12, 0.72, 0.32, { fontSize: 19, bold: true, color: C.white });
    addText(s, v[1], 1.82, y + 0.14, 1.15, 0.28, { fontSize: 11.5, color: C.white, align: 'right' });
    arrow(s, 3.35, y + 0.36, 4.32, y + 0.36, '7BAE9E', 1.7);
  });
  roundRect(s, 4.4, 2.65, 3.25, 3.12, C.mint, C.teal, { lineWidth: 1.6, shadow: true });
  addText(s, 'Ontology', 4.75, 3.0, 2.55, 0.5, { fontSize: 28, bold: true, color: C.teal, align: 'center' });
  addText(s, 'Entity · Relation\nLogic · Action\nSourceBinding · Evidence', 4.78, 3.83, 2.48, 1.2, { fontSize: 18, bold: true, color: C.graphite, align: 'center' });
  addText(s, '把资源变成共同的业务语言', 4.78, 5.18, 2.48, 0.3, { fontSize: 12.5, color: C.teal, align: 'center' });
  arrow(s, 7.82, 4.2, 8.7, 4.2, '7BAE9E', 2.0);
  roundRect(s, 8.82, 2.65, 3.55, 3.12, C.white, C.white, { shadow: true });
  addText(s, '判断与行动闭环', 9.18, 2.98, 2.85, 0.45, { fontSize: 22, bold: true, color: C.red, align: 'center' });
  addText(s, 'Logic 解释为什么\nAction 约束怎么做\nActionLog 留下回执\nEval 找出下一条 Gap', 9.28, 3.78, 2.65, 1.28, { fontSize: 17, color: C.graphite, align: 'center' });
  line(s, 10.58, 5.92, 0, 0.42, C.amber, 2.3);
  line(s, 3.6, 6.34, 6.98, 0, C.amber, 2.3);
  addText(s, '反馈让知识越用越好，而不是让模型越堆越大', 3.65, 6.36, 6.05, 0.3, { fontSize: 14.5, bold: true, color: C.amber, align: 'center' });
  addText(s, 'FROM DATA TO KNOWLEDGE', 0.72, 7.12, 3.6, 0.18, { fontSize: 8.5, bold: true, color: '8FA39A', charSpacing: 1.2 });
  addText(s, 'Cognitive · Ontology Training', 10.1, 7.1, 2.6, 0.2, { fontSize: 9, color: '8FA39A', align: 'right' });
  addNotes(s, ['用这页把“企业护城河”连接到 Cognitive 的产品定位：平台不绑定某个模型或 Claw，而是治理可迁移的语义、判断、行动和反馈。']);
}

pptx.writeFile({ fileName: OUT }).then(() => console.log(OUT));

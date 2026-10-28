const pptxgen = require('pptxgenjs');

const pptx = new pptxgen();
pptx.defineLayout({ name: 'WIDE_CUSTOM', width: 13.333, height: 7.5 });
pptx.layout = 'WIDE_CUSTOM';
pptx.author = 'Cognitive Architecture Team';
pptx.company = 'Cognitive';
pptx.subject = 'Behavior-first Ontology training';
pptx.title = '本体不是关系图：从静态数据到业务行为';
pptx.lang = 'zh-CN';
pptx.theme = { headFontFace: 'PingFang SC', bodyFontFace: 'PingFang SC', lang: 'zh-CN' };

const OUT = '/Users/andredw/workspace/cognitive/cognitive-document/90-调研报告/2026-08-06-Ontology企业培训/Ontology企业工程培训-v2-行为本体视觉版.pptx';
const SOURCE_URL = 'https://cloud.tencent.com/developer/article/2609557';
const FONT = 'PingFang SC';
const W = 13.333;
const H = 7.5;

const C = {
  paper: 'F6F0E5', cream: 'FFF9EE', ink: '2E2B27', muted: '766F65', line: 'C9BFAF',
  teal: '4D8C82', paleTeal: 'DCEBE5', blue: '5D809D', paleBlue: 'E0EAF0',
  orange: 'C58B3C', paleOrange: 'F2E3C8', coral: 'C76D5F', paleCoral: 'F2DDD8',
  lavender: '81749A', paleLavender: 'E9E2EE', dark: '1D2723', white: 'FFFFFF',
  green: '71947C', paleGreen: 'E4EEE5', red: 'B9534D', paleRed: 'F5DFDC',
};

function addText(slide, text, x, y, w, h, opts = {}) {
  slide.addText(text, { x, y, w, h, fontFace: FONT, fontSize: 17, color: C.ink, margin: 0, valign: 'mid', fit: 'shrink', breakLine: false, ...opts });
}
function rect(slide, x, y, w, h, fill, line = fill, opts = {}) {
  slide.addShape(pptx.ShapeType.rect, { x, y, w, h, fill: { color: fill }, line: { color: line, width: opts.lineWidth || 0.8 }, ...(opts.shadow ? { shadow: { type: 'outer', color: '4A443B', blur: 1.5, angle: 45, distance: 1, opacity: 0.13 } } : {}) });
}
function roundRect(slide, x, y, w, h, fill, line = fill, opts = {}) {
  slide.addShape(pptx.ShapeType.roundRect, { x, y, w, h, rectRadius: 0.08, fill: { color: fill }, line: { color: line, width: opts.lineWidth || 0.8 }, ...(opts.shadow ? { shadow: { type: 'outer', color: '4A443B', blur: 1.5, angle: 45, distance: 1, opacity: 0.13 } } : {}) });
}
function line(slide, x, y, w, h, color = C.line, width = 1.2, endArrowType) {
  slide.addShape(pptx.ShapeType.line, { x, y, w, h, line: { color, width, endArrowType } });
}
function arrow(slide, x1, y1, x2, y2, color = C.teal, width = 1.8) {
  line(slide, x1, y1, x2 - x1, y2 - y1, color, width, 'triangle');
}
function circle(slide, x, y, d, fill, text = '', color = C.white, fontSize = 16, opts = {}) {
  slide.addShape(pptx.ShapeType.ellipse, { x, y, w: d, h: d, fill: { color: fill }, line: { color: opts.line || fill, width: opts.lineWidth || 0.8 } });
  if (text) addText(slide, text, x, y, d, d, { align: 'center', bold: true, fontSize, color });
}
function label(slide, text, x, y, w, color = C.teal, fill = C.paleTeal) {
  roundRect(slide, x, y, w, 0.32, fill, fill);
  addText(slide, text, x, y, w, 0.32, { align: 'center', fontSize: 11, bold: true, color });
}
function header(slide, page, section, title, kicker = '') {
  slide.background = { color: C.paper };
  label(slide, section, 0.66, 0.4, 1.55, C.teal, C.paleTeal);
  addText(slide, String(page).padStart(2, '0'), 11.95, 0.35, 0.6, 0.3, { fontSize: 13, color: C.muted, bold: true, align: 'right' });
  addText(slide, title, 0.66, 0.88, 11.5, 0.58, { fontSize: 28, bold: true, color: C.ink });
  if (kicker) addText(slide, kicker, 0.66, 1.5, 11.4, 0.3, { fontSize: 13, color: C.muted });
  addText(slide, 'BEHAVIOR-FIRST ONTOLOGY', 0.66, 7.12, 3.7, 0.18, { fontSize: 8.5, bold: true, color: C.muted, charSpacing: 1.2 });
  addText(slide, 'Cognitive · 2026-08-06', 10.05, 7.1, 2.65, 0.2, { fontSize: 9, color: C.muted, align: 'right' });
}
function note(slide, lines) { slide.addNotes(lines.map(String)); }
function card(slide, x, y, w, h, title, body, accent, fill = C.cream) {
  roundRect(slide, x, y, w, h, fill, C.line, { shadow: true });
  rect(slide, x, y, 0.08, h, accent, accent);
  addText(slide, title, x + 0.22, y + 0.18, w - 0.38, 0.34, { fontSize: 17, bold: true, color: accent });
  addText(slide, body, x + 0.22, y + 0.65, w - 0.4, h - 0.83, { fontSize: 13.5, color: C.ink, valign: 'top' });
}
function iconDocument(slide, x, y, s, color = C.orange) {
  rect(slide, x, y, s * 0.72, s, C.cream, color, { lineWidth: 1.4 });
  line(slide, x + s * 0.16, y + s * 0.28, s * 0.4, 0, color, 1);
  line(slide, x + s * 0.16, y + s * 0.46, s * 0.42, 0, color, 1);
  line(slide, x + s * 0.16, y + s * 0.64, s * 0.32, 0, color, 1);
}
function iconDatabase(slide, x, y, s, color = C.blue) {
  slide.addShape(pptx.ShapeType.arc, { x, y, w: s, h: s * 0.32, adjustPoint: 0.25, fill: { color: C.paleBlue }, line: { color, width: 1.3 } });
  rect(slide, x, y + s * 0.14, s, s * 0.45, C.paleBlue, color, { lineWidth: 1.3 });
  slide.addShape(pptx.ShapeType.arc, { x, y: y + s * 0.42, w: s, h: s * 0.32, adjustPoint: 0.25, fill: { color: C.paleBlue }, line: { color, width: 1.3 } });
}
function iconGear(slide, x, y, s, color = C.orange) {
  slide.addShape(pptx.ShapeType.sun, { x, y, w: s, h: s, fill: { color: C.paleOrange }, line: { color, width: 1.3 } });
  circle(slide, x + s * 0.34, y + s * 0.34, s * 0.32, C.cream, '', color, 12, { line: color, lineWidth: 1.2 });
}
function iconShield(slide, x, y, s, color = C.teal) {
  slide.addShape(pptx.ShapeType.homePlate, { x, y, w: s * 0.78, h: s, rotate: 90, fill: { color: C.paleTeal }, line: { color, width: 1.3 } });
  line(slide, x + s * 0.34, y + s * 0.28, 0, s * 0.36, color, 1.8);
  line(slide, x + s * 0.2, y + s * 0.45, s * 0.28, 0, color, 1.8);
}
function iconClock(slide, x, y, s, color = C.lavender) {
  circle(slide, x, y, s, C.paleLavender, '', color, 12, { line: color, lineWidth: 1.4 });
  line(slide, x + s * 0.5, y + s * 0.5, 0, -s * 0.22, color, 1.5);
  line(slide, x + s * 0.5, y + s * 0.5, s * 0.2, s * 0.14, color, 1.5);
}
function drawBridge(slide, x, y, w, h) {
  line(slide, x + w * 0.04, y + h * 0.84, w * 0.92, 0, C.orange, 3.2);
  line(slide, x + w * 0.16, y + h * 0.47, 0, h * 0.37, C.orange, 2.4);
  line(slide, x + w * 0.84, y + h * 0.47, 0, h * 0.37, C.orange, 2.4);
  line(slide, x + w * 0.16, y + h * 0.47, w * 0.68, 0, C.orange, 2.4);
  line(slide, x + w * 0.16, y + h * 0.47, w * 0.34, h * 0.37, C.orange, 1.2);
  line(slide, x + w * 0.5, y + h * 0.47, w * 0.34, h * 0.37, C.orange, 1.2);
  line(slide, x + w * 0.16, y + h * 0.47, w * 0.68, h * 0.37, C.orange, 1.2);
}

// 1. Cover
{
  const s = pptx.addSlide(); s.background = { color: C.dark };
  rect(s, 0, 0, 0.18, H, C.teal, C.teal);
  addText(s, '本体不是关系图', 0.82, 1.15, 7.4, 0.72, { fontSize: 38, bold: true, color: C.white });
  addText(s, '从静态数据到业务行为', 0.85, 2.04, 7.5, 0.58, { fontSize: 29, bold: true, color: 'B8DCD0' });
  addText(s, 'Ontology 企业工程培训 · 行为建模视觉版', 0.86, 2.98, 7.5, 0.42, { fontSize: 17, color: 'D7E0DB' });
  // A hand-drawn-style bridge/flow made from vector shapes, not a cutout image.
  iconDatabase(s, 8.55, 1.22, 0.9, C.blue);
  iconGear(s, 10.15, 1.28, 0.8, C.orange);
  iconShield(s, 11.6, 1.25, 0.82, C.teal);
  line(s, 9.45, 1.65, 0.5, 0, C.line, 1.6, 'triangle');
  line(s, 10.95, 1.65, 0.5, 0, C.line, 1.6, 'triangle');
  drawBridge(s, 8.15, 2.36, 4.0, 2.2);
  addText(s, '对象 · 规则 · 行动', 8.25, 4.62, 3.8, 0.36, { fontSize: 21, bold: true, color: C.amber, align: 'center' });
  addText(s, '让数字世界能够解释并推动现实业务', 7.9, 5.36, 4.65, 0.58, { fontSize: 17, color: C.white, align: 'center' });
  addText(s, '行为建模 · 时间演化 · 证据回执 · 可治理发布', 0.87, 6.35, 7.0, 0.32, { fontSize: 13, color: 'AAB8B0', charSpacing: 0.7 });
  note(s, ['开场先给判断：本体的增量不只是关系，而是把驱动结果产生的行为规则显性化。']);
}

// 2. Thesis
{
  const s = pptx.addSlide(); header(s, 2, '总论', '本体的核心增量：把“结果”还原成“过程”');
  roundRect(s, 0.82, 2.05, 3.05, 3.65, C.cream, C.line, { shadow: true });
  iconDocument(s, 1.95, 2.52, 0.82, C.blue);
  addText(s, '传统数据模型', 1.18, 3.5, 2.35, 0.4, { fontSize: 22, bold: true, color: C.blue, align: 'center' });
  addText(s, '看见结果\n订单、库存、指标\n但看不见为什么产生', 1.2, 4.18, 2.3, 1.0, { fontSize: 17, color: C.ink, align: 'center' });
  arrow(s, 4.15, 3.82, 5.28, 3.82, C.orange, 2.2);
  addText(s, '范式转移', 4.18, 3.28, 1.1, 0.3, { fontSize: 12, bold: true, color: C.orange, align: 'center' });
  roundRect(s, 5.46, 1.8, 3.75, 4.15, C.paleTeal, C.teal, { lineWidth: 1.4, shadow: true });
  iconGear(s, 6.82, 2.28, 0.9, C.orange);
  addText(s, '行为本体', 6.08, 3.42, 2.5, 0.42, { fontSize: 24, bold: true, color: C.teal, align: 'center' });
  addText(s, '谁在什么条件下\n做了什么动作\n产生什么结果\n为什么这样判断', 6.05, 4.08, 2.58, 1.3, { fontSize: 18, color: C.ink, align: 'center' });
  arrow(s, 9.48, 3.82, 10.62, 3.82, C.teal, 2.2);
  roundRect(s, 10.78, 2.05, 1.7, 3.65, C.paleOrange, C.orange, { shadow: true });
  iconShield(s, 11.23, 2.53, 0.8, C.teal);
  addText(s, '可解释\n可执行\n可复盘', 11.02, 3.72, 1.2, 1.25, { fontSize: 18, bold: true, color: C.ink, align: 'center' });
  addText(s, 'Ontology 让 AI 从“读数据”进入“理解并操作业务”。', 1.08, 6.28, 11.0, 0.42, { fontSize: 19, bold: true, color: C.teal, align: 'center' });
  note(s, ['文章的第一主张是行为建模。本页用左右对照把静态结果与动态过程分开。']);
}

// 3. Bridge
{
  const s = pptx.addSlide(); header(s, 3, '总论', 'Ontology 是一座桥：连接数字资产与现实业务');
  const cloud = (x, y, w, h, fill) => { roundRect(s, x, y, w, h, fill, fill); circle(s, x + w * 0.1, y + h * 0.34, h * 0.45, fill); circle(s, x + w * 0.7, y + h * 0.25, h * 0.56, fill); };
  cloud(0.82, 2.3, 3.0, 1.35, C.paleBlue);
  iconDatabase(s, 1.5, 2.58, 0.7, C.blue);
  addText(s, '数字资产', 2.02, 2.76, 1.25, 0.34, { fontSize: 21, bold: true, color: C.blue });
  addText(s, '数据 · 模型 · API', 1.38, 3.42, 1.85, 0.28, { fontSize: 12.5, color: C.ink, align: 'center' });
  cloud(9.45, 2.3, 3.0, 1.35, C.paleOrange);
  iconGear(s, 10.15, 2.58, 0.7, C.orange);
  addText(s, '现实业务', 10.65, 2.76, 1.25, 0.34, { fontSize: 21, bold: true, color: C.orange });
  addText(s, '人 · 组织 · 责任 · 目标', 9.92, 3.42, 2.1, 0.28, { fontSize: 12.5, color: C.ink, align: 'center' });
  drawBridge(s, 3.75, 2.35, 5.6, 2.45);
  roundRect(s, 4.62, 3.32, 3.86, 0.92, C.paleTeal, C.teal, { lineWidth: 1.4 });
  addText(s, 'Ontology / 操作层', 5.02, 3.56, 3.1, 0.34, { fontSize: 22, bold: true, color: C.teal, align: 'center' });
  addText(s, '给 AI 一套统一的语义与行动框架', 3.65, 5.28, 6.0, 0.4, { fontSize: 19, bold: true, color: C.ink, align: 'center' });
  const pills = [['对象', C.blue], ['关系', C.teal], ['规则', C.lavender], ['行动', C.coral]];
  pills.forEach((p, i) => { roundRect(s, 2.25 + i * 2.2, 6.08, 1.6, 0.46, C.cream, p[1], { lineWidth: 1.1 }); addText(s, p[0], 2.25 + i * 2.2, 6.08, 1.6, 0.46, { fontSize: 15, bold: true, color: p[1], align: 'center' }); });
  note(s, ['参考文章用桥表达“数字资产与现实业务的连接”。本页保留这一叙事，但改用 Cognitive 的对象、规则与行动。']);
}

// 4. Three layers
{
  const s = pptx.addSlide(); header(s, 4, '结构', '三层本体：语义层、动力层、治理层');
  const layers = [
    ['语义层', '世界是什么', 'Entity · Relation · Property', C.teal, C.paleTeal, '对象和关系'],
    ['动力层', '我们能做什么', 'Logic · Action · Writeback', C.orange, C.paleOrange, '规则和行为'],
    ['治理层', '如何保持可控', 'Evidence · Permission · Revision', C.blue, C.paleBlue, '证据和版本'],
  ];
  layers.forEach((l, i) => {
    const x = 0.85 + i * 4.15;
    roundRect(s, x, 2.05, 3.55, 3.85, C.cream, l[3], { lineWidth: 1.4, shadow: true });
    rect(s, x, 2.05, 3.55, 0.7, l[5] === '对象和关系' ? l[4] : l[4], l[4]);
    addText(s, l[0], x + 0.25, 2.15, 3.05, 0.36, { fontSize: 21, bold: true, color: l[3], align: 'center' });
    if (i === 0) { circle(s, x + 1.32, 3.15, 0.78, l[3], 'E', C.white, 17); circle(s, x + 2.0, 3.55, 0.55, C.blue, 'R', C.white, 12); line(s, x + 1.68, 3.48, 0.36, 0.25, l[3], 1.6); }
    if (i === 1) { iconGear(s, x + 1.32, 3.16, 0.9, l[3]); arrow(s, x + 1.3, 4.33, x + 2.25, 4.33, l[3], 2.0); arrow(s, x + 2.25, 4.33, x + 1.3, 4.33, l[3], 2.0); }
    if (i === 2) { iconShield(s, x + 1.35, 3.15, 0.9, l[3]); iconClock(s, x + 2.2, 3.85, 0.55, l[3]); }
    addText(s, l[1], x + 0.3, 4.62, 2.95, 0.36, { fontSize: 20, bold: true, color: C.ink, align: 'center' });
    addText(s, l[2], x + 0.3, 5.18, 2.95, 0.4, { fontSize: 14.5, color: C.muted, align: 'center' });
  });
  addText(s, '静态语义是地基；动力层让本体能运行；治理层让它可持续。', 1.18, 6.45, 10.85, 0.38, { fontSize: 19, bold: true, color: C.teal, align: 'center' });
  note(s, ['文章将语义、动力、治理作为核心元素。本页用三张卡片与图标表达，不直接复刻文章配图。']);
}

// 5. Static vs behavior
{
  const s = pptx.addSlide(); header(s, 5, '结构', '核心洞察：静态关系只是故事的一半');
  roundRect(s, 0.82, 2.0, 5.35, 3.9, C.paleBlue, C.blue, { lineWidth: 1.3 });
  addText(s, '静态关系', 1.18, 2.28, 4.65, 0.4, { fontSize: 23, bold: true, color: C.blue, align: 'center' });
  const staticNodes = [['订单', 1.6, 3.45], ['客户', 3.72, 3.45], ['物料', 2.65, 4.9]];
  staticNodes.forEach(n => { circle(s, n[1], n[2], 0.72, C.white, n[0], C.blue, 14, { line: C.blue, lineWidth: 1.3 }); });
  line(s, 2.3, 3.81, 1.42, 0, C.blue, 1.5);
  line(s, 2.1, 4.1, 0.9, 0.9, C.blue, 1.5);
  line(s, 4.05, 4.1, -0.9, 0.9, C.blue, 1.5);
  addText(s, '知道“谁和谁有关”\n却不知道“为什么这样做”', 1.25, 5.35, 4.5, 0.45, { fontSize: 16.5, color: C.ink, align: 'center' });
  arrow(s, 6.52, 3.85, 7.35, 3.85, C.orange, 2.3);
  roundRect(s, 7.72, 2.0, 4.8, 3.9, C.paleOrange, C.orange, { lineWidth: 1.3 });
  addText(s, '动态行为', 8.05, 2.28, 4.15, 0.4, { fontSize: 23, bold: true, color: C.orange, align: 'center' });
  circle(s, 8.25, 3.48, 0.72, C.white, '订单', C.orange, 13, { line: C.orange, lineWidth: 1.3 });
  iconGear(s, 10.02, 3.36, 0.92, C.orange);
  circle(s, 11.55, 3.48, 0.72, C.white, '结果', C.orange, 13, { line: C.orange, lineWidth: 1.3 });
  arrow(s, 9.05, 3.84, 9.94, 3.84, C.orange, 2.0);
  arrow(s, 10.98, 3.84, 11.45, 3.84, C.orange, 2.0);
  addText(s, '条件、动作、约束、回执', 8.42, 4.76, 3.45, 0.3, { fontSize: 16, bold: true, color: C.orange, align: 'center' });
  addText(s, 'Ontology 要把形成结果的行为规则也建模出来。', 8.28, 5.35, 3.7, 0.45, { fontSize: 16.5, color: C.ink, align: 'center' });
  note(s, ['用这页强调“本体不是增强版知识图谱”。关系说明结构，行为解释运行。']);
}

// 6. Behavior levels
{
  const s = pptx.addSlide(); header(s, 6, '行为', '行为建模的三个层次：执行、决策、适应');
  const levels = [
    ['操作层', '做什么', '提交、审批、分配、回写', C.teal, C.paleTeal],
    ['决策层', '何时做', '条件、优先级、冲突、约束', C.orange, C.paleOrange],
    ['适应层', '如何变好', '效果、偏差、规则演化', C.lavender, C.paleLavender],
  ];
  levels.forEach((l, i) => {
    const x = 0.86 + i * 4.15;
    roundRect(s, x, 2.08, 3.55, 3.7, l[4], l[3], { lineWidth: 1.3, shadow: true });
    circle(s, x + 1.33, 2.42, 0.88, l[3], String(i + 1), C.white, 18);
    addText(s, l[0], x + 0.28, 3.52, 3.0, 0.38, { fontSize: 23, bold: true, color: l[3], align: 'center' });
    addText(s, l[1], x + 0.4, 4.12, 2.75, 0.32, { fontSize: 19, bold: true, color: C.ink, align: 'center' });
    addText(s, l[2], x + 0.38, 4.76, 2.8, 0.5, { fontSize: 15, color: C.muted, align: 'center' });
    if (i < 2) arrow(s, x + 3.68, 3.78, x + 4.02, 3.78, C.line, 1.7);
  });
  addText(s, '一个只会执行的流程，不等于一个会学习的业务系统。', 1.45, 6.35, 10.3, 0.38, { fontSize: 19, bold: true, color: C.red, align: 'center' });
  note(s, ['文章明确提出操作层、决策层、适应层。本页把它映射为 Logic、Action 和 Eval/Proposal。']);
}

// 7. Time
{
  const s = pptx.addSlide(); header(s, 7, '行为', '时间不是属性：它决定行为是否成立');
  const events = [
    ['08:00', '物料到货', C.blue], ['09:30', '生产开始', C.teal], ['12:10', '设备告警', C.coral], ['13:00', '调整排程', C.orange], ['16:40', '复盘规则', C.lavender],
  ];
  line(s, 1.12, 3.75, 10.75, 0, C.line, 3);
  events.forEach((e, i) => { const x = 1.22 + i * 2.55; circle(s, x, 3.4, 0.7, e[2], '', C.white, 12); addText(s, e[0], x - 0.05, 2.65, 0.8, 0.3, { fontSize: 14, bold: true, color: e[2], align: 'center' }); addText(s, e[1], x - 0.45, 4.35, 1.65, 0.34, { fontSize: 15, bold: true, color: C.ink, align: 'center' }); if (i < 4) arrow(s, x + 0.7, 3.75, x + 1.85, 3.75, C.line, 1.5); });
  iconClock(s, 1.05, 1.85, 0.8, C.lavender);
  addText(s, '行为的时序、频率、有效期和演化轨迹，都需要成为可查询的知识。', 2.12, 1.95, 9.85, 0.42, { fontSize: 19, bold: true, color: C.lavender });
  card(s, 1.0, 5.28, 3.5, 0.92, '时序依赖', '先到货，才能排产；先质检，才能入库。', C.blue, C.cream);
  card(s, 4.9, 5.28, 3.5, 0.92, '频率模式', '旺季每天补货，淡季每周补货。', C.teal, C.cream);
  card(s, 8.8, 5.28, 3.5, 0.92, '规则演化', '每次变更都带着原因、效果和 revision。', C.orange, C.cream);
  note(s, ['文章强调时间的时序、频率和演化。本页把时间从字段提升为行为成立的条件。']);
}

// 8. Production case
{
  const s = pptx.addSlide(); header(s, 8, '案例', '生产排产：规则藏在结果背后');
  const stages = [
    ['订单', '交付期 / 客户 / 数量', C.blue], ['物料', '到货 / 缓冲 / 替代', C.teal], ['设备', '瓶颈 / 利用率 / 状态', C.orange], ['人员', '技能 / 班次 / 可用性', C.lavender],
  ];
  stages.forEach((v, i) => { const x = 0.85 + i * 3.1; roundRect(s, x, 2.1, 2.5, 1.35, C.cream, v[2], { lineWidth: 1.2 }); addText(s, v[0], x + 0.2, 2.34, 2.1, 0.32, { fontSize: 20, bold: true, color: v[2], align: 'center' }); addText(s, v[1], x + 0.25, 2.88, 2.0, 0.3, { fontSize: 12.5, color: C.muted, align: 'center' }); if (i < 3) arrow(s, x + 2.58, 2.78, x + 3.0, 2.78, C.line, 1.6); });
  roundRect(s, 2.1, 4.25, 9.1, 1.25, C.paleOrange, C.orange, { lineWidth: 1.4 });
  iconGear(s, 2.62, 4.51, 0.7, C.orange);
  addText(s, '排产 Logic', 3.58, 4.48, 1.75, 0.35, { fontSize: 20, bold: true, color: C.orange });
  addText(s, '紧急订单优先  ·  减少换线  ·  瓶颈设备最大化  ·  物料到货约束  ·  技能匹配', 5.12, 4.52, 5.45, 0.42, { fontSize: 14.5, color: C.ink, align: 'center' });
  arrow(s, 6.65, 5.7, 6.65, 6.17, C.teal, 1.8);
  addText(s, 'Action：生成排程建议 → 人审 → 写回工单 → 记录 ActionLog', 2.0, 6.27, 9.35, 0.34, { fontSize: 17, bold: true, color: C.teal, align: 'center' });
  note(s, ['文章用生产排产说明隐藏规则如何决定结果。本页改写为 Cognitive 的 Logic 与 Action 链。']);
}

// 9. OLAP vs OLTP
{
  const s = pptx.addSlide(); header(s, 9, '案例', '从纵向决策到横向运营：本体把“看”连接到“做”');
  roundRect(s, 0.88, 2.0, 4.8, 3.7, C.paleBlue, C.blue, { lineWidth: 1.2 });
  addText(s, 'OLAP · 纵向看', 1.3, 2.35, 3.95, 0.38, { fontSize: 23, bold: true, color: C.blue, align: 'center' });
  const bars = [0.55, 0.9, 1.35, 1.0, 1.62]; bars.forEach((v, i) => rect(s, 1.55 + i * 0.56, 4.85 - v, 0.34, v, C.blue, C.blue)); line(s, 1.4, 4.85, 3.15, 0, C.blue, 1.3); addText(s, '聚合指标 · 事后分析 · 解释波动', 1.25, 5.18, 4.0, 0.34, { fontSize: 15.5, color: C.ink, align: 'center' });
  arrow(s, 6.0, 3.85, 7.0, 3.85, C.orange, 2.3);
  roundRect(s, 7.3, 2.0, 5.1, 3.7, C.paleOrange, C.orange, { lineWidth: 1.2 });
  addText(s, 'OLTP · 横向做', 7.8, 2.35, 4.1, 0.38, { fontSize: 23, bold: true, color: C.orange, align: 'center' });
  const flow = [['新订单', C.blue], ['判断', C.lavender], ['排程', C.orange], ['执行', C.teal]];
  flow.forEach((v, i) => { const x = 7.7 + i * 1.1; circle(s, x, 3.55, 0.58, v[1], v[0], C.white, 10.5); if (i < 3) arrow(s, x + 0.62, 3.84, x + 1.04, 3.84, C.orange, 1.5); });
  addText(s, '事前预测 · 约束执行 · 反馈学习', 7.85, 5.18, 4.0, 0.34, { fontSize: 15.5, color: C.ink, align: 'center' });
  addText(s, '数据关系形成链路，行为规则推动链路上的运营。', 1.55, 6.35, 10.25, 0.38, { fontSize: 19, bold: true, color: C.teal, align: 'center' });
  note(s, ['文章将本体的价值概括为从纵向决策到横向运营。本页用图表和流程并置。']);
}

// 10. Feedback loop
{
  const s = pptx.addSlide(); header(s, 10, '闭环', '完整数字化：事物、关系、行为、反馈');
  const nodes = [
    ['事物', 'Entity', C.blue], ['关系', 'Relation', C.teal], ['行为', 'Logic / Action', C.orange], ['反馈', 'ActionLog / Eval', C.lavender],
  ];
  nodes.forEach((v, i) => { const x = 1.2 + i * 3.05; circle(s, x, 2.6, 1.0, v[2], String(i + 1), C.white, 19); addText(s, v[0], x - 0.35, 3.82, 1.7, 0.34, { fontSize: 21, bold: true, color: v[2], align: 'center' }); addText(s, v[1], x - 0.55, 4.35, 2.1, 0.3, { fontSize: 13.5, color: C.muted, align: 'center' }); if (i < 3) arrow(s, x + 1.12, 3.1, x + 2.55, 3.1, C.line, 1.7); });
  line(s, 2.3, 5.35, 8.45, 0, C.orange, 2.4);
  addText(s, '现实变化 → 新证据 → 规则调整 → 下一轮运行', 3.03, 5.55, 7.35, 0.38, { fontSize: 18, bold: true, color: C.orange, align: 'center' });
  addText(s, '没有反馈，数字世界只是静态镜像；有反馈，才会成为可演化的业务模型。', 1.15, 6.38, 11.0, 0.38, { fontSize: 18, bold: true, color: C.teal, align: 'center' });
  note(s, ['本页把文章的“适应层”连接到 Cognitive 的 ActionLog、Eval 和 ChangeProposal。']);
}

// 11. EventRouting ontology
{
  const s = pptx.addSlide(); header(s, 11, '映射', 'EventRouting：把一份来文变成可追溯的拟办知识链');
  const chain = [
    ['来文', 'IncomingDocument', C.blue], ['事项', 'WorkItem', C.teal], ['责任条款', 'ResponsibilityClause', C.orange], ['组织', 'Organization', C.lavender], ['拟办', 'DraftingDecision', C.coral],
  ];
  chain.forEach((v, i) => { const x = 0.6 + i * 2.55; roundRect(s, x, 2.2, 2.0, 1.2, C.cream, v[2], { lineWidth: 1.2, shadow: true }); addText(s, v[0], x + 0.16, 2.46, 1.68, 0.34, { fontSize: 20, bold: true, color: v[2], align: 'center' }); addText(s, v[1], x + 0.12, 3.0, 1.76, 0.24, { fontSize: 10.5, color: C.muted, align: 'center' }); if (i < 4) arrow(s, x + 2.06, 2.8, x + 2.46, 2.8, C.line, 1.6); });
  roundRect(s, 3.2, 4.35, 3.3, 1.05, C.paleLavender, C.lavender, { lineWidth: 1.2 });
  addText(s, 'Logic / responsible_org', 3.45, 4.66, 2.8, 0.35, { fontSize: 13.5, bold: true, color: C.lavender, align: 'center' });
  roundRect(s, 6.95, 4.35, 3.3, 1.05, C.paleCoral, C.coral, { lineWidth: 1.2 });
  addText(s, 'Action / submit_proposal', 7.2, 4.66, 2.8, 0.35, { fontSize: 13.5, bold: true, color: C.coral, align: 'center' });
  arrow(s, 6.55, 4.88, 6.88, 4.88, C.ink, 1.9);
  line(s, 1.75, 6.05, 9.65, 0, C.orange, 2.3);
  addText(s, '证据锚点 + schema_revision + ActionLog = 可重放', 3.06, 6.16, 7.0, 0.34, { fontSize: 17, bold: true, color: C.orange, align: 'center' });
  note(s, ['用 EventRouting 作为纵向案例，让学员看到本体不是抽象图，而是一条可以回到原文证据和执行回执的业务链。']);
}

// 12. Five objects
{
  const s = pptx.addSlide(); header(s, 12, '建模', '五类核心对象：从“是什么”到“允许做什么”');
  const objs = [['Entity', '是谁', C.blue], ['Relation', '怎么连', C.teal], ['Logic', '怎么判断', C.lavender], ['Action', '允许做什么', C.coral], ['SourceBinding', '值从哪来', C.orange]];
  objs.forEach((v, i) => { const x = 0.74 + i * 2.5; roundRect(s, x, 2.05, 2.05, 3.25, C.cream, v[2], { lineWidth: 1.2, shadow: true }); circle(s, x + 0.72, 2.42, 0.62, v[2], String(i + 1), C.white, 14); addText(s, v[0], x + 0.15, 3.35, 1.75, 0.34, { fontSize: 15, bold: true, color: v[2], align: 'center' }); addText(s, v[1], x + 0.2, 4.02, 1.65, 0.34, { fontSize: 20, bold: true, color: C.ink, align: 'center' }); addText(s, ['身份+生命周期', '方向+基数+有效期', '条件+证据+失败策略', '权限+审批+回执', '映射+权威+刷新'][i], x + 0.18, 4.7, 1.7, 0.36, { fontSize: 12, color: C.muted, align: 'center' }); });
  addText(s, 'Property 不再只是字段：它必须能回答来源、时间、质量和变更权威。', 1.35, 6.38, 10.4, 0.38, { fontSize: 18, bold: true, color: C.teal, align: 'center' });
  note(s, ['五类对象来自 Cognitive 的工程元模型。保持 GUI 平铺简单，但底层要把这些边界写进契约。']);
}

// 13. Logic and Action
{
  const s = pptx.addSlide(); header(s, 13, '建模', 'Logic 与 Action：判断和执行必须分离');
  roundRect(s, 0.9, 2.0, 5.3, 3.7, C.paleLavender, C.lavender, { lineWidth: 1.2 });
  iconGear(s, 1.42, 2.55, 0.78, C.lavender);
  addText(s, 'Logic · 判断', 2.45, 2.63, 2.8, 0.38, { fontSize: 23, bold: true, color: C.lavender });
  addText(s, 'intent\nreads / evidence\nresolution / output\nfailure policy / tests', 1.55, 3.55, 3.9, 1.25, { fontSize: 18, color: C.ink, align: 'center' });
  circle(s, 6.16, 3.1, 0.9, C.ink, '≠', C.white, 23);
  roundRect(s, 6.98, 2.0, 5.3, 3.7, C.paleCoral, C.coral, { lineWidth: 1.2 });
  iconShield(s, 7.5, 2.55, 0.78, C.coral);
  addText(s, 'Action · 执行', 8.55, 2.63, 2.8, 0.38, { fontSize: 23, bold: true, color: C.coral });
  addText(s, 'actor / permission\nparameters / approval\nidempotency / executor\nreceipt / writeback', 7.65, 3.55, 3.9, 1.25, { fontSize: 18, color: C.ink, align: 'center' });
  addText(s, 'Logic 可以提出 Action proposal，但最终执行权来自 Action 契约。', 1.0, 6.35, 11.25, 0.38, { fontSize: 18, bold: true, color: C.red, align: 'center' });
  note(s, ['文章强调行为建模，但 Cognitive 必须加上治理边界：判断不自动获得写回权限。']);
}

// 14. Rule matrix
{
  const s = pptx.addSlide(); header(s, 14, '建模', '一条业务规则至少要有五个面');
  const rows = [
    ['触发', '什么时候开始', '事件、状态变化、时间窗', C.blue],
    ['读取', '依据什么判断', '对象、关系、证据、权威来源', C.teal],
    ['约束', '什么不能违反', '权限、顺序、资源、阈值、例外', C.orange],
    ['结果', '产生什么输出', '结论、建议、状态变化、Action proposal', C.lavender],
    ['反馈', '如何知道有效', '回执、指标、偏差、人工评论、Eval', C.coral],
  ];
  rows.forEach((r, i) => { const y = 1.95 + i * 0.88; rect(s, 0.9, y, 1.35, 0.62, r[3], r[3]); addText(s, r[0], 0.9, y, 1.35, 0.62, { fontSize: 18, bold: true, color: C.white, align: 'center' }); rect(s, 2.25, y, 2.5, 0.62, C.cream, C.line); addText(s, r[1], 2.5, y, 2.0, 0.62, { fontSize: 16, bold: true, color: r[3] }); rect(s, 4.75, y, 7.5, 0.62, C.white, C.line); addText(s, r[2], 5.05, y, 6.9, 0.62, { fontSize: 14.5, color: C.ink }); });
  addText(s, '缺任何一面，AI 都可能给出“像是合理”但无法落地的建议。', 1.15, 6.55, 10.95, 0.38, { fontSize: 18, bold: true, color: C.red, align: 'center' });
  note(s, ['将文章中的“规则”变成可落地的 LogicDef 检查表。']);
}

// 15. Source binding
{
  const s = pptx.addSlide(); header(s, 15, '证据', 'SourceBinding：让语义有来源，而不是凭空生成');
  const stages = [['原始记录', '文档 / API / 表', C.blue], ['绑定', '字段、版本、权限、刷新', C.orange], ['候选', '对象 / 关系 / 置信度', C.lavender], ['正式事实', '质量状态 + provenance', C.teal]];
  stages.forEach((v, i) => { const x = 0.9 + i * 3.05; roundRect(s, x, 2.25, 2.35, 1.55, i === 3 ? C.paleTeal : C.cream, v[2], { lineWidth: 1.2, shadow: true }); if (i === 0) iconDocument(s, x + 0.83, 2.52, 0.65, v[2]); if (i === 1) iconDatabase(s, x + 0.83, 2.52, 0.65, v[2]); if (i === 2) circle(s, x + 0.85, 2.5, 0.68, v[2], '?', C.white, 17); if (i === 3) iconShield(s, x + 0.85, 2.5, 0.7, v[2]); addText(s, v[0], x + 0.18, 3.2, 1.98, 0.28, { fontSize: 17, bold: true, color: v[2], align: 'center' }); addText(s, v[1], x + 0.18, 3.55, 1.98, 0.24, { fontSize: 11.5, color: C.muted, align: 'center' }); if (i < 3) arrow(s, x + 2.43, 3.0, x + 2.96, 3.0, C.line, 1.7); });
  rect(s, 1.22, 4.72, 10.9, 0.88, C.dark, C.dark);
  addText(s, 'evidence anchor：页码 / 段落 / 主键 / 时间区间 / 内容哈希', 1.55, 4.72, 10.25, 0.88, { fontSize: 19, bold: true, color: C.white, align: 'center' });
  addText(s, 'AI 可以抽取候选，但平台负责身份、冲突、质量状态、版本和变更权威。', 1.3, 6.24, 10.7, 0.42, { fontSize: 17.5, bold: true, color: C.teal, align: 'center' });
  note(s, ['SourceBinding 是把文章的“数字资产”连接到业务语义的工程接缝。']);
}

// 16. ActionLog
{
  const s = pptx.addSlide(); header(s, 16, '闭环', 'ActionLog：行为建模没有回执，就没有适应层');
  const fields = [['case', C.blue], ['skill', C.lavender], ['ontology_revision', C.teal], ['model / tool', C.orange], ['approver / executor', C.coral], ['result / evidence', C.green]];
  fields.forEach((v, i) => { const x = 0.82 + (i % 3) * 4.05; const y = 2.15 + Math.floor(i / 3) * 1.35; roundRect(s, x, y, 3.25, 0.88, C.cream, v[1], { lineWidth: 1.2 }); circle(s, x + 0.22, y + 0.22, 0.42, v[1], String(i + 1), C.white, 11); addText(s, v[0], x + 0.82, y + 0.22, 2.1, 0.36, { fontSize: 16, bold: true, color: v[1] }); });
  line(s, 2.0, 5.35, 9.15, 0, C.orange, 2.3);
  addText(s, '一次运行 → 一条回执 → 一次评测 → 一条 Gap → 一个 ChangeProposal', 1.5, 5.57, 10.2, 0.38, { fontSize: 18, bold: true, color: C.orange, align: 'center' });
  addText(s, '日志不是垃圾桶；它是规则适应和跨 Claw 一致性回归的输入。', 1.5, 6.38, 10.2, 0.36, { fontSize: 18, bold: true, color: C.teal, align: 'center' });
  note(s, ['将文章的“适应层”落成可审计的 ActionLog，而不是只保留模型 debug log。']);
}

// 17. AI modeling
{
  const s = pptx.addSlide(); header(s, 17, '工程', 'AI 辅助建模：对话入口，治理流程收口');
  roundRect(s, 0.85, 2.0, 3.15, 3.85, C.paleBlue, C.blue, { lineWidth: 1.3 });
  addText(s, 'AI 对话', 1.23, 2.36, 2.4, 0.38, { fontSize: 23, bold: true, color: C.blue, align: 'center' });
  addText(s, '读取授权资源\n识别对象 / 关系\n草拟 Logic / Action\n解释影响范围', 1.3, 3.25, 2.2, 1.25, { fontSize: 18, color: C.ink, align: 'center' });
  arrow(s, 4.28, 3.84, 5.18, 3.84, C.orange, 2.2);
  roundRect(s, 5.35, 2.0, 3.15, 3.85, C.paleOrange, C.orange, { lineWidth: 1.3 });
  addText(s, 'ChangeProposal', 5.68, 2.36, 2.5, 0.38, { fontSize: 21, bold: true, color: C.orange, align: 'center' });
  addText(s, 'candidate / diff\n证据 / 冲突\n测试 / 影响\n待评审', 5.9, 3.25, 2.05, 1.25, { fontSize: 18, color: C.ink, align: 'center' });
  arrow(s, 8.78, 3.84, 9.68, 3.84, C.teal, 2.2);
  roundRect(s, 9.85, 2.0, 2.55, 3.85, C.paleTeal, C.teal, { lineWidth: 1.3 });
  addText(s, '平台 + 人', 10.2, 2.36, 1.85, 0.38, { fontSize: 22, bold: true, color: C.teal, align: 'center' });
  addText(s, '校验\nWorkingCopy\n审批\nRelease', 10.3, 3.25, 1.65, 1.25, { fontSize: 18, color: C.ink, align: 'center' });
  addText(s, 'AI-first 只意味着入口简单，不意味着知识直接写入。', 1.35, 6.42, 10.7, 0.36, { fontSize: 18, bold: true, color: C.red, align: 'center' });
  note(s, ['本页承接 Cognitive 的 AI Knowledge Design：AI 生成 Candidate / Proposal，平台和人负责正式性。']);
}

// 18. Portable runtime
{
  const s = pptx.addSlide(); header(s, 18, '工程', '本体发布的是可移植契约，不是绑死某个 Runtime');
  roundRect(s, 0.85, 2.05, 3.25, 3.6, C.paleTeal, C.teal, { lineWidth: 1.3 });
  addText(s, 'Cognitive', 1.32, 2.45, 2.3, 0.4, { fontSize: 24, bold: true, color: C.teal, align: 'center' });
  addText(s, 'Ontology / Logic / Action\n版本 · 编译 · 发布 · Eval', 1.2, 3.35, 2.55, 1.1, { fontSize: 18, color: C.ink, align: 'center' });
  arrow(s, 4.35, 3.85, 5.18, 3.85, C.orange, 2.2);
  roundRect(s, 5.35, 2.05, 3.25, 3.6, C.paleOrange, C.orange, { lineWidth: 1.3 });
  addText(s, 'Logic Skill', 5.86, 2.45, 2.25, 0.4, { fontSize: 24, bold: true, color: C.orange, align: 'center' });
  addText(s, 'manifest / DAG / MCP\nI/O 契约 · capability\nontology refs', 5.68, 3.35, 2.6, 1.1, { fontSize: 18, color: C.ink, align: 'center' });
  arrow(s, 8.85, 3.85, 9.68, 3.85, C.teal, 2.2);
  roundRect(s, 9.85, 2.05, 2.55, 3.6, C.paleBlue, C.blue, { lineWidth: 1.3 });
  addText(s, 'Claw', 10.3, 2.45, 1.65, 0.4, { fontSize: 24, bold: true, color: C.blue, align: 'center' });
  addText(s, 'Agent loop\n模型 / MCP 工具\nDAG 门控\nActionLog', 10.28, 3.35, 1.7, 1.1, { fontSize: 18, color: C.ink, align: 'center' });
  addText(s, '知识可迁移，执行端可替换；兼容性由同一套回归评测验证。', 1.3, 6.4, 10.75, 0.38, { fontSize: 18, bold: true, color: C.teal, align: 'center' });
  note(s, ['这是对文章“操作层”的平台化边界：Cognitive 只负责设计、编译、版本、发布，执行交给 Claw。']);
}

// 19. OAG
{
  const s = pptx.addSlide(); header(s, 19, '工程', 'OAG：把本体读成有权限、有时间、有证据的业务上下文');
  roundRect(s, 0.82, 2.15, 2.7, 3.4, C.paleBlue, C.blue, { lineWidth: 1.2 });
  iconDatabase(s, 1.78, 2.58, 0.85, C.blue);
  addText(s, 'Registry', 1.35, 3.7, 1.65, 0.35, { fontSize: 22, bold: true, color: C.blue, align: 'center' });
  addText(s, '对象 · 事实\n定义 · revision', 1.25, 4.3, 1.85, 0.78, { fontSize: 17, color: C.ink, align: 'center' });
  arrow(s, 3.78, 3.85, 4.7, 3.85, C.teal, 2.2);
  roundRect(s, 4.87, 2.15, 3.65, 3.4, C.paleTeal, C.teal, { lineWidth: 1.2 });
  iconShield(s, 6.3, 2.58, 0.85, C.teal);
  addText(s, 'OAG Query Contract', 5.2, 3.7, 3.0, 0.35, { fontSize: 22, bold: true, color: C.teal, align: 'center' });
  addText(s, 'depth · as_of · RBAC\nquantity · quality · evidence', 5.25, 4.3, 2.9, 0.78, { fontSize: 17, color: C.ink, align: 'center' });
  arrow(s, 8.78, 3.85, 9.7, 3.85, C.orange, 2.2);
  roundRect(s, 9.87, 2.15, 2.55, 3.4, C.paleOrange, C.orange, { lineWidth: 1.2 });
  iconGear(s, 10.75, 2.58, 0.85, C.orange);
  addText(s, '业务应用', 10.2, 3.7, 1.85, 0.35, { fontSize: 22, bold: true, color: C.orange, align: 'center' });
  addText(s, '分析视图\nAgent / Claw\n决策工作台', 10.25, 4.3, 1.75, 0.78, { fontSize: 17, color: C.ink, align: 'center' });
  addText(s, 'Graph 是读模型；OAG 才是权限、时间、证据和查询边界。', 1.28, 6.34, 10.8, 0.38, { fontSize: 18, bold: true, color: C.red, align: 'center' });
  note(s, ['本体要支持 OLAP 和 OLTP，必须提供统一上下文读取，而不是让每个应用自己遍历图。']);
}

// 20. Governance
{
  const s = pptx.addSlide(); header(s, 20, '治理', '业务规则不是 Prompt：它要能被审查、发布、回退');
  const steps = [['AI 草拟', C.blue], ['Proposal', C.orange], ['Validation', C.lavender], ['Review', C.coral], ['Release', C.teal]];
  steps.forEach((v, i) => { const x = 0.92 + i * 2.42; circle(s, x, 2.55, 0.85, v[1], String(i + 1), C.white, 17); addText(s, v[0], x - 0.35, 3.65, 1.55, 0.35, { fontSize: 18, bold: true, color: v[1], align: 'center' }); if (i < 4) arrow(s, x + 1.0, 2.97, x + 2.1, 2.97, C.line, 1.7); });
  rect(s, 1.2, 4.75, 10.7, 0.9, C.cream, C.line);
  addText(s, '人裁决语义与风险 · 平台裁决 schema、权限、revision 与不可变发布 · AI 裁决候选与解释', 1.52, 4.75, 10.05, 0.9, { fontSize: 17, color: C.ink, align: 'center' });
  addText(s, '可治理，才可成为企业知识；可回放，才可成为业务基础设施。', 1.25, 6.35, 10.85, 0.38, { fontSize: 18, bold: true, color: C.teal, align: 'center' });
  note(s, ['把文章对治理层的表达转为 Cognitive 的 ChangeProposal -> validation -> WorkingCopy -> review -> Release。']);
}

// 21. Workshop
{
  const s = pptx.addSlide(); header(s, 21, '工作坊', '练习：从一条业务判断开始建本体');
  roundRect(s, 0.9, 2.0, 5.0, 3.65, C.dark, C.dark, { shadow: true });
  addText(s, '“跨部门事项应按每个 WorkItem\n分别判断主责；必须引用职责条款。\n找不到依据时，不得强行给出正式主办结论。”', 1.3, 2.65, 4.2, 1.45, { fontSize: 22, bold: true, color: C.white, align: 'center' });
  addText(s, '来自 EventRouting 的抽象业务经验', 1.3, 4.78, 4.2, 0.3, { fontSize: 13, color: 'B8DCD0', align: 'center' });
  arrow(s, 6.2, 3.85, 7.05, 3.85, C.orange, 2.2);
  const questions = [['对象', '谁？'], ['关系', '怎么连？'], ['Logic', '怎么判断？'], ['Action', '允许做什么？']];
  questions.forEach((v, i) => { const y = 2.0 + i * 0.95; roundRect(s, 7.35, y, 4.6, 0.65, C.cream, [C.blue, C.teal, C.lavender, C.coral][i], { lineWidth: 1.1 }); addText(s, v[0], 7.65, y + 0.15, 1.35, 0.3, { fontSize: 17, bold: true, color: [C.blue, C.teal, C.lavender, C.coral][i] }); addText(s, v[1], 9.45, y + 0.15, 1.8, 0.3, { fontSize: 16, color: C.ink, align: 'right' }); });
  addText(s, '目标不是画一张漂亮的图，而是写出一条可验证、可复盘的判断链。', 1.08, 6.35, 11.05, 0.38, { fontSize: 18, bold: true, color: C.red, align: 'center' });
  note(s, ['工作坊保持简单：不让学员从大图开始，而是从一个 WorkItem 的责任判断开始。']);
}

// 22. Minimal LogicDef
{
  const s = pptx.addSlide(); header(s, 22, '工作坊', '把一句经验写成最小 LogicDef');
  roundRect(s, 0.86, 2.0, 5.15, 3.8, C.dark, C.dark, { shadow: true });
  addText(s, '业务经验', 1.25, 2.35, 4.35, 0.32, { fontSize: 18, bold: true, color: C.orange, align: 'center' });
  addText(s, '跨部门事项按 WorkItem 分别判断主责；\n必须引用职责条款；无依据则升级人工确认。', 1.28, 3.22, 4.3, 1.05, { fontSize: 21, bold: true, color: C.white, align: 'center' });
  roundRect(s, 6.52, 2.0, 5.7, 3.8, C.cream, C.orange, { lineWidth: 1.2 });
  const spec = [['intent', 'determine_responsible_org'], ['reads', 'WorkItem + ResponsibilityClause'], ['resolution.kind', 'evidence_first'], ['failure_policy', 'human_review'], ['tests', 'gold cases + replay']];
  spec.forEach((r, i) => { const y = 2.38 + i * 0.55; addText(s, r[0], 6.85, y, 1.55, 0.26, { fontSize: 13.5, bold: true, color: C.lavender }); addText(s, r[1], 8.65, y, 3.05, 0.26, { fontSize: 13.5, color: C.ink }); line(s, 6.85, y + 0.34, 4.55, 0, C.line, 0.9); });
  addText(s, '检查：这是一个判断，而不是把整段办理流程写进 Prompt。', 1.0, 6.35, 11.2, 0.38, { fontSize: 18, bold: true, color: C.red, align: 'center' });
  note(s, ['让学员把文章中的“规则”翻译成可版本化的 LogicDef。']);
}

// 23. Evaluation
{
  const s = pptx.addSlide(); header(s, 23, '工作坊', '评测不是最后一步：它是适应层的输入');
  const loop = [['运行', 'CaseRun', C.blue], ['回执', 'ActionLog', C.teal], ['复盘', 'Gap / Report', C.orange], ['修正', 'ChangeProposal', C.lavender], ['发布', 'Release', C.coral]];
  loop.forEach((v, i) => { const x = 0.95 + i * 2.45; circle(s, x, 2.5, 0.82, v[2], String(i + 1), C.white, 17); addText(s, v[0], x - 0.25, 3.58, 1.3, 0.3, { fontSize: 18, bold: true, color: v[2], align: 'center' }); addText(s, v[1], x - 0.45, 4.05, 1.7, 0.27, { fontSize: 12.5, color: C.muted, align: 'center' }); if (i < 4) arrow(s, x + 0.95, 2.91, x + 2.08, 2.91, C.line, 1.7); });
  line(s, 2.08, 5.0, 8.8, 0, C.orange, 2.2);
  addText(s, '同一 Gold · 同一 Skill · 不同 Claw，必须得到同一受治理结果', 1.45, 5.26, 10.4, 0.38, { fontSize: 18, bold: true, color: C.orange, align: 'center' });
  addText(s, 'ActionLog 是平台运行的核心对象，也是规则变好的唯一证据入口。', 1.3, 6.35, 10.7, 0.38, { fontSize: 18, bold: true, color: C.teal, align: 'center' });
  note(s, ['把适应层落到可操作的 Evaluation Kit：金标准、回放、回执和变更建议。']);
}

// 24. Closing
{
  const s = pptx.addSlide(); s.background = { color: C.dark };
  label(s, '结课', 0.72, 0.5, 1.1, C.teal, C.paleTeal);
  addText(s, '五条带走的判断', 0.82, 1.22, 6.0, 0.55, { fontSize: 32, bold: true, color: C.white });
  const truths = [
    ['1', 'Ontology 不等于图数据库；它是语义与运行契约。', C.teal],
    ['2', '本体的增量是行为建模：条件、动作、约束、反馈。', C.orange],
    ['3', 'AI 可以草拟，正式知识必须经过治理发布。', C.blue],
    ['4', '时间、证据、版本决定规则是否真正可用。', C.lavender],
    ['5', '从一个 WorkItem 开始，让 ActionLog 把失败变成知识。', C.coral],
  ];
  truths.forEach((t, i) => { const y = 2.05 + i * 0.78; circle(s, 0.88, y, 0.48, t[2], t[0], C.white, 12); addText(s, t[1], 1.62, y, 10.35, 0.46, { fontSize: 18, bold: i === 4, color: C.white }); });
  addText(s, '参考文章：腾讯云开发者社区《再谈 Palantir 本体论：规则和行为建模才是核心》', 0.88, 6.42, 11.2, 0.25, { fontSize: 10.5, color: 'AAB8B0' });
  addText(s, SOURCE_URL, 0.88, 6.72, 11.2, 0.22, { fontSize: 9.5, color: '8CC8B8', hyperlink: { url: SOURCE_URL } });
  note(s, ['回到开场问题：本体的核心不在于多画节点，而在于让现实业务的行为规则可见、可审、可执行、可学习。']);
}

pptx.writeFile({ fileName: OUT }).then(() => console.log(OUT));

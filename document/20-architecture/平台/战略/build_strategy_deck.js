const pptxgen = require('pptxgenjs');

const pptx = new pptxgen();
pptx.layout = 'LAYOUT_WIDE';
pptx.author = 'Cognitive Architecture Team';
pptx.company = 'DinTal';
pptx.subject = 'Ontology + AIP strategic plan';
pptx.title = 'Cognitive Ontology + AIP 战略规划';
pptx.lang = 'zh-CN';
pptx.theme = {
  headFontFace: 'PingFang SC',
  bodyFontFace: 'PingFang SC',
  lang: 'zh-CN',
};
pptx.defineLayout({ name: 'WIDE_CUSTOM', width: 13.333, height: 7.5 });
pptx.layout = 'WIDE_CUSTOM';

const C = {
  ink: '17211B',
  dark: '111914',
  paper: 'F5F6F2',
  white: 'FFFFFF',
  fog: 'E7EAE5',
  line: 'C9CEC8',
  muted: '5E6861',
  green: '0F766E',
  mint: 'DCEBE6',
  gold: 'C58E20',
  paleGold: 'F3E7C8',
  blue: '3E6795',
  paleBlue: 'DFE8F2',
  red: 'B54B45',
  paleRed: 'F3DEDA',
  violet: '6C5B7B',
  paleViolet: 'E9E3ED',
};

const FONT = 'PingFang SC';
const W = 13.333;
const H = 7.5;
const makeShadow = () => ({ type: 'outer', color: '000000', blur: 1.5, angle: 45, distance: 1, opacity: 0.12 });

function addText(slide, text, x, y, w, h, opts = {}) {
  slide.addText(text, {
    x, y, w, h,
    fontFace: FONT,
    fontSize: 18,
    color: C.ink,
    margin: 0,
    breakLine: false,
    valign: 'mid',
    fit: 'shrink',
    charSpacing: 0,
    ...opts,
  });
}

function rect(slide, x, y, w, h, fill, line = fill, radius = false, opts = {}) {
  slide.addShape(radius ? pptx.ShapeType.roundRect : pptx.ShapeType.rect, {
    x, y, w, h,
    fill: { color: fill },
    line: { color: line, width: opts.lineWidth || 0.8 },
    radius: radius ? 0.04 : undefined,
    ...opts,
  });
}

function line(slide, x, y, w, h, color = C.line, width = 1, endArrowType) {
  slide.addShape(pptx.ShapeType.line, {
    x, y, w, h,
    line: { color, width, endArrowType },
  });
}

function circle(slide, x, y, d, fill, text, color = C.white, fontSize = 16) {
  slide.addShape(pptx.ShapeType.ellipse, {
    x, y, w: d, h: d,
    fill: { color: fill },
    line: { color: fill },
  });
  addText(slide, text, x, y, d, d, { align: 'center', bold: true, color, fontSize });
}

function baseSlide(section, title, subtitle, page, dark = false) {
  const slide = pptx.addSlide();
  const actualPage = pptx._slides.length;
  slide.background = { color: dark ? C.dark : C.paper };
  const fg = dark ? C.white : C.ink;
  const muted = dark ? 'BFC8C1' : C.muted;
  addText(slide, section.toUpperCase(), 0.66, 0.28, 3.5, 0.24, {
    fontSize: 10, bold: true, color: dark ? '78C8BC' : C.green,
  });
  addText(slide, title, 0.66, 0.62, 12.0, 0.64, { fontSize: 28, bold: true, color: fg });
  if (subtitle) addText(slide, subtitle, 0.68, 1.28, 11.8, 0.38, { fontSize: 13, color: muted });
  addText(slide, String(actualPage).padStart(2, '0'), 12.05, 7.08, 0.6, 0.2, {
    fontSize: 10, color: muted, align: 'right',
  });
  addText(slide, 'Cognitive · Ontology + AIP Strategy · 2026–2027', 0.68, 7.08, 5.5, 0.2, {
    fontSize: 9, color: muted,
  });
  return slide;
}

function addCard(slide, x, y, w, h, title, body, accent = C.green, opts = {}) {
  rect(slide, x, y, w, h, opts.fill || C.white, opts.line || C.line, false, { shadow: opts.shadow ? makeShadow() : undefined });
  rect(slide, x, y, 0.07, h, accent, accent);
  addText(slide, title, x + 0.24, y + 0.18, w - 0.42, 0.35, {
    fontSize: opts.titleSize || 16, bold: true, color: opts.titleColor || C.ink,
  });
  addText(slide, body, x + 0.24, y + 0.62, w - 0.42, h - 0.78, {
    fontSize: opts.bodySize || 12, color: opts.bodyColor || C.muted, valign: 'top', breakLine: true,
  });
}

function addStatement(slide, text, x, y, w, h, accent = C.green, dark = false) {
  rect(slide, x, y, w, h, dark ? '1C2922' : C.white, dark ? '294438' : C.line, false, { shadow: makeShadow() });
  rect(slide, x, y, 0.11, h, accent, accent);
  addText(slide, text, x + 0.35, y + 0.15, w - 0.6, h - 0.3, {
    fontSize: 20, bold: true, color: dark ? C.white : C.ink, valign: 'mid', breakLine: true,
  });
}

function addSectionBadge(slide, n, label, x, y, color = C.green) {
  circle(slide, x, y, 0.42, color, String(n), C.white, 13);
  addText(slide, label, x + 0.55, y - 0.01, 2.5, 0.44, { fontSize: 13, bold: true });
}

function addFlow(slide, items, x, y, totalW, colors, opts = {}) {
  const gap = opts.gap || 0.16;
  const w = (totalW - gap * (items.length - 1)) / items.length;
  items.forEach((item, i) => {
    const xi = x + i * (w + gap);
    rect(slide, xi, y, w, opts.h || 0.78, colors[i % colors.length], colors[i % colors.length], false);
    addText(slide, item, xi + 0.08, y + 0.06, w - 0.16, (opts.h || 0.78) - 0.12, {
      fontSize: opts.fontSize || 13, bold: true, align: 'center', color: opts.textColor || C.ink,
    });
    if (i < items.length - 1) {
      line(slide, xi + w, y + (opts.h || 0.78) / 2, gap, 0, C.muted, 1.2, 'triangle');
    }
  });
}

function addQuote(slide, quote, note, x, y, w) {
  addText(slide, '“', x, y - 0.05, 0.45, 0.6, { fontSize: 48, bold: true, color: C.green });
  addText(slide, quote, x + 0.48, y, w - 0.48, 0.92, { fontSize: 21, bold: true, breakLine: true, valign: 'top' });
  addText(slide, note, x + 0.5, y + 1.05, w - 0.5, 0.36, { fontSize: 11, color: C.muted });
}

// 01 Cover
{
  const s = pptx.addSlide();
  s.background = { color: C.dark };
  rect(s, 0, 0, 0.2, H, C.green, C.green);
  circle(s, 10.65, 0.7, 1.1, C.green, 'O', C.white, 28);
  circle(s, 11.55, 1.55, 0.72, C.gold, 'A', C.dark, 20);
  line(s, 10.1, 2.85, 2.45, -1.75, '517A69', 1.5);
  line(s, 10.1, 2.85, 1.75, -0.96, '517A69', 1.5);
  line(s, 10.1, 2.85, 2.45, 0.1, '517A69', 1.5);
  circle(s, 9.78, 2.53, 0.64, C.blue, 'K', C.white, 17);
  circle(s, 11.85, 2.65, 0.64, C.red, 'E', C.white, 17);
  addText(s, 'Cognitive', 0.9, 1.15, 7.8, 0.7, { fontSize: 40, bold: true, color: C.white });
  addText(s, 'Ontology + AIP 战略规划', 0.9, 1.88, 9.0, 0.85, { fontSize: 32, bold: true, color: C.white });
  addText(s, '一个知识控制面，支撑 N 个可移植解决方案', 0.93, 3.0, 7.7, 0.5, { fontSize: 19, color: 'A9D8CF' });
  addText(s, '战略周期 2026Q3–2027Q4', 0.93, 5.9, 4.5, 0.3, { fontSize: 13, color: 'BFC8C1' });
  addText(s, '基于现有架构与 AIP 洞察的原创重构', 0.93, 6.28, 5.5, 0.3, { fontSize: 11, color: '7F8C84' });
  addText(s, '01', 12.05, 7.08, 0.6, 0.2, { fontSize: 10, color: '7F8C84', align: 'right' });
}

// 02 Executive thesis
{
  const s = baseSlide('01 · 战略结论', 'Cognitive 不应成为另一个 Agent 平台', '长期价值在知识控制面，而不是绑定某一种执行端', 2, true);
  addStatement(s, '把散落在文档、数据、系统和运行记录中的业务知识，转成可治理、可执行、可评测、可移植、可持续校准的企业资产。', 0.75, 2.05, 11.8, 1.25, C.green, true);
  const items = [
    ['设计', '问题与材料\n→ 知识提案'],
    ['治理', '版本、证据\n→ 人审发布'],
    ['编译', 'Ontology Release\n→ Logic Skill'],
    ['执行', '多种 Claw\n→ 标准 Trace'],
    ['校准', '失败与评论\n→ 新知识'],
  ];
  items.forEach((it, i) => {
    const x = 0.78 + i * 2.42;
    circle(s, x, 4.0, 0.52, [C.green, C.gold, C.blue, C.violet, C.red][i], String(i + 1), C.white, 14);
    addText(s, it[0], x + 0.68, 3.96, 1.35, 0.32, { fontSize: 16, bold: true, color: C.white });
    addText(s, it[1], x + 0.68, 4.35, 1.55, 0.82, { fontSize: 12, color: 'BFC8C1', breakLine: true, valign: 'top' });
  });
}

// 03 Why now
{
  const s = baseSlide('01 · 战略结论', '应用越来越轻，企业知识反而越来越重', 'Codex/Claw 加速开发，但不会自动解决组织语义、证据、权限与一致性', 3);
  addCard(s, 0.72, 2.0, 3.72, 3.55, '越来越容易生成', '页面\nPrompt\n流程胶水\nAgent 循环\n单次场景代码', C.blue, { bodySize: 17, fill: C.paleBlue });
  addText(s, '价值迁移', 5.0, 3.0, 2.0, 0.45, { fontSize: 20, bold: true, align: 'center', color: C.green });
  line(s, 4.65, 3.62, 2.65, 0, C.green, 3, 'triangle');
  addCard(s, 7.8, 2.0, 4.8, 3.55, '越来越需要长期治理', '业务对象与关系\n正式规则与适用域\n证据与版本\nAction 权限与责任\n跨模型 / 跨 Claw 稳定性\n失败如何反哺知识', C.green, { bodySize: 16, fill: C.mint });
  addStatement(s, '护城河不是“能不能生成应用”，而是“企业知识能否被持续复用且经得住追责”。', 1.55, 5.9, 10.3, 0.68, C.gold);
}

// 04 Strategic fork
{
  const s = baseSlide('01 · 战略结论', '战略分叉：重做运行时，还是占据知识控制面', '两条路都会产出功能，但只有一条与 Cognitive 的已有资产形成复利', 4);
  addCard(s, 0.75, 2.0, 5.65, 3.7, '路径 A · 重型一体化平台', '自建 Agent Studio / Runtime\n自建流程与工具编排\n自建模型与算力管理\n逐场景复制应用逻辑\n\n结果：投入大、替换慢、被执行栈绑定', C.red, { bodySize: 15, fill: C.paleRed });
  addCard(s, 6.93, 2.0, 5.65, 3.7, '路径 B · 知识控制面', '统一 Ontology / Fact / Evidence\nAI 起草、确定性校验、人审发布\n编译 Logic Skill，执行端可替换\nTrace / Eval 回流形成知识飞轮\n\n结果：知识复用、执行开放、治理不漂移', C.green, { bodySize: 15, fill: C.mint });
  addText(s, '选择 B', 10.7, 5.28, 1.25, 0.42, { fontSize: 18, bold: true, align: 'center', color: C.white, fill: { color: C.green } });
}

// 05 North star
{
  const s = baseSlide('01 · 战略结论', '北极星：让企业知识从“写过”走到“可验证复用”', '五个结果共同成立，才叫知识操作系统', 5);
  const data = [
    ['01', '可定义', 'AI 从问题和材料形成结构化提案'],
    ['02', '可追溯', '结论回到事实、证据、版本与责任人'],
    ['03', '可移植', '同一 Skill 被不同 Claw 加载'],
    ['04', '可证明', '固定 Gold、重复运行、方差与回归'],
    ['05', '可复用', '第二项目复用六件套并可计量'],
  ];
  data.forEach((d, i) => {
    const y = 1.9 + i * 0.94;
    circle(s, 0.85, y, 0.48, [C.green, C.blue, C.gold, C.red, C.violet][i], d[0], C.white, 11);
    addText(s, d[1], 1.58, y - 0.02, 1.45, 0.5, { fontSize: 18, bold: true });
    rect(s, 3.15, y - 0.05, 8.95, 0.6, C.white, C.line);
    addText(s, d[2], 3.42, y + 0.02, 8.4, 0.45, { fontSize: 14, color: C.muted });
  });
}

// 06 Non-goals
{
  const s = baseSlide('01 · 战略结论', '边界比功能清单更重要：六件事明确不做', '避免 Cognitive 被重新拖成数据湖、低代码或统一 Runtime', 6, true);
  const items = [
    ['不建基座模型', '模型部署与算力归 AI Infra'],
    ['不做集中主库', '源系统仍是业务事实权威'],
    ['不替代 Claw', 'Codex、私有 Agent、信创执行栈可并存'],
    ['不让 AI 直改正式知识', 'AI 只有起草权'],
    ['不把图当主建模器', '图服务解释、追溯和影响分析'],
    ['不把 Demo 当评测', '发布必须有证据与重复运行'],
  ];
  items.forEach((it, i) => {
    const col = i % 3; const row = Math.floor(i / 3);
    addCard(s, 0.75 + col * 4.1, 1.95 + row * 2.15, 3.72, 1.72, it[0], it[1], [C.red, C.gold, C.blue][col], {
      fill: '1A251F', line: '33463B', titleColor: C.white, bodyColor: 'BFC8C1', bodySize: 12,
    });
  });
}

// 07 AIP fusion
{
  const s = baseSlide('02 · 原创重构', '融合 AIP 的方法：保留机制，重构边界', '不是换行业名词，而是把洞察转成 Cognitive 自己的战略语言', 7);
  const rows = [
    ['一个平台支撑 N 场景', '一个知识控制面支撑 N 个可移植解决方案'],
    ['接入即纳管', '登记来源、权限、版本与证据；不强制搬迁全部数据'],
    ['Agent 起草、人签字', 'ChangeProposal → 校验 → 人审 → Release'],
    ['Ontology + Logic + Action', '跨场景、跨 Claw 的稳定业务契约'],
    ['运行反馈反哺本体', 'Trace / Eval / 评论 → Gap → 新知识版本'],
  ];
  addText(s, '值得保留的模式', 0.8, 1.85, 3.7, 0.35, { fontSize: 15, bold: true, color: C.muted });
  addText(s, 'Cognitive 的原创重构', 6.0, 1.85, 5.7, 0.35, { fontSize: 15, bold: true, color: C.green });
  rows.forEach((r, i) => {
    const y = 2.3 + i * 0.82;
    rect(s, 0.78, y, 4.45, 0.58, i % 2 ? C.fog : C.white, C.line);
    addText(s, r[0], 1.0, y + 0.04, 4.0, 0.46, { fontSize: 13, bold: true });
    line(s, 5.35, y + 0.29, 0.46, 0, C.green, 1.7, 'triangle');
    rect(s, 5.95, y, 6.55, 0.58, i % 2 ? C.mint : C.white, C.line);
    addText(s, r[1], 6.18, y + 0.04, 6.1, 0.46, { fontSize: 13 });
  });
  addStatement(s, '放弃：大平台拥有全部 Runtime · 先集成全量数据再做场景 · 功能目录等于战略', 1.25, 6.45, 10.8, 0.5, C.red);
}

// 08 Strategy model overview
{
  const s = baseSlide('02 · 原创重构', '当前证据基线：把“已经有”与“准备做”分开', '战略路线从真实能力出发，页面、接通、设计与运行证明不是同一件事', 8);
  const rows = [
    ['本体四原语、校验、存储接口', 'Implemented', '已有代码与测试；规模和迁移仍需验证', C.green, C.mint],
    ['资源、定义库、知识项目、Pipeline', 'Implemented / Designed', '页面与部分 API 已有；持久化待补齐', C.blue, C.paleBlue],
    ['政务评测与 ActionLog 投影', 'Connected', '只读接入外部结果；不代表平台执行或准确率达标', C.gold, C.paleGold],
    ['AI 起草、校验、人审合并', 'Designed', '流程与对象已定义；缺真实采纳率和审阅数据', C.violet, C.paleViolet],
    ['Skill compiler、双 Claw、银行样板', 'Planned', '需要运行、回归与跨行业证据', C.red, C.paleRed],
  ];
  rows.forEach((r,i)=>{
    const y=1.85+i*0.94;
    rect(s,0.78,y,11.78,0.72,r[4],r[3]);
    addText(s,r[0],1.02,y+0.1,3.75,0.5,{fontSize:13,bold:true});
    addText(s,r[1],4.95,y+0.1,2.1,0.5,{fontSize:12,bold:true,color:r[3],align:'center'});
    addText(s,r[2],7.3,y+0.1,4.95,0.5,{fontSize:11,color:C.muted});
  });
  addStatement(s,'状态升级必须有接口、测试、评测报告或运行证据；只有文档和页面不能升级状态。',1.15,6.45,11.0,0.45,C.red);
}

// 09 Strategy model overview
{
  const s = baseSlide('02 · 原创重构', '战略模型：四张图、双闭环、五支柱', '所有产品投资都必须能落到这个模型中', 8, true);
  addText(s, '四张图', 0.85, 2.0, 2.0, 0.4, { fontSize: 20, bold: true, color: C.white });
  addFlow(s, ['本体图', '事实图', '运行图', '分析视图'], 0.85, 2.55, 5.4, [C.green, C.blue, C.violet, C.gold], { h: 0.72, textColor: C.white });
  addText(s, '双闭环', 7.0, 2.0, 2.0, 0.4, { fontSize: 20, bold: true, color: C.white });
  addFlow(s, ['执行闭环', '知识闭环'], 7.0, 2.55, 5.2, [C.blue, C.red], { h: 0.72, textColor: C.white });
  line(s, 6.65, 1.95, 0, 3.9, '3A4B41', 1.2);
  addText(s, '五大产品支柱', 0.85, 4.25, 3.0, 0.4, { fontSize: 20, bold: true, color: C.white });
  addFlow(s, ['AI 设计', '本体与事实', 'Skill / Action', 'Trace / Eval', '领域包'], 0.85, 4.82, 11.35, [C.green, C.blue, C.violet, C.red, C.gold], { h: 0.78, textColor: C.white, fontSize: 12 });
}

// 09 Four graphs overview
{
  const s = baseSlide('03 · 四张图', '四张图分责，避免所有东西都塞进“知识图谱”', '每张图有不同权威、生命周期和使用者', 9);
  const cards = [
    ['本体图', '应该如何理解世界', '类型 · 关系 · Logic · Action', C.green, C.mint],
    ['事实图', '当前已知世界是什么', '实例 · 状态 · 来源 · 证据', C.blue, C.paleBlue],
    ['运行图', '某次应用做了什么', '步骤 · 工具 · ActionLog · 错误', C.violet, C.paleViolet],
    ['分析视图', '围绕问题此刻看什么', '有界投影 · 归因 · 评论 · 结论', C.gold, C.paleGold],
  ];
  cards.forEach((c, i) => {
    const x = 0.75 + (i % 2) * 6.05; const y = 1.95 + Math.floor(i / 2) * 2.15;
    rect(s, x, y, 5.55, 1.72, c[4], c[3]);
    circle(s, x + 0.28, y + 0.25, 0.58, c[3], String(i + 1), C.white, 16);
    addText(s, c[0], x + 1.02, y + 0.2, 1.7, 0.42, { fontSize: 18, bold: true });
    addText(s, c[1], x + 2.65, y + 0.2, 2.55, 0.42, { fontSize: 13, bold: true, color: c[3], align: 'right' });
    addText(s, c[2], x + 1.02, y + 0.85, 4.1, 0.42, { fontSize: 13, color: C.muted });
  });
  addStatement(s, '分析视图不是第四套事实源：它只投影前三张图；可复用结论必须经提案晋升。', 1.25, 6.35, 10.8, 0.52, C.gold);
}

// 10 Ontology graph
{
  const s = baseSlide('03 · 四张图', '本体图：组织对业务世界的正式承诺', '不是行业百科，而是可版本化、可校验、可发布的业务契约', 10);
  const centerX = 6.25, centerY = 3.45;
  circle(s, centerX - 0.55, centerY - 0.55, 1.1, C.green, 'Release', C.white, 14);
  const nodes = [
    [2.0, 2.0, 'EntityType', C.blue], [4.0, 1.8, 'Relation', C.gold], [8.2, 1.8, 'Logic', C.violet],
    [10.2, 2.0, 'Action', C.red], [2.2, 4.8, 'Term', C.green], [4.2, 5.05, 'Policy', C.blue],
    [8.0, 5.05, 'Evidence', C.gold], [10.0, 4.8, 'Permission', C.red],
  ];
  nodes.forEach(([x,y,t,c]) => {
    line(s, centerX, centerY, x + 0.6 - centerX, y + 0.35 - centerY, C.line, 1.2);
    rect(s, x, y, 1.35, 0.68, C.white, c);
    addText(s, t, x + 0.08, y + 0.08, 1.19, 0.52, { fontSize: 12, bold: true, align: 'center', color: c });
  });
  addText(s, 'AI 可起草', 0.9, 6.0, 2.0, 0.32, { fontSize: 13, bold: true, color: C.green });
  addText(s, '确定性校验', 3.25, 6.0, 2.0, 0.32, { fontSize: 13, bold: true, color: C.blue });
  addText(s, '自然人签字', 5.6, 6.0, 2.0, 0.32, { fontSize: 13, bold: true, color: C.gold });
  addText(s, '不可变版本', 7.95, 6.0, 2.0, 0.32, { fontSize: 13, bold: true, color: C.violet });
  addText(s, '影响可回放', 10.3, 6.0, 2.0, 0.32, { fontSize: 13, bold: true, color: C.red });
}

// 11 Fact graph
{
  const s = baseSlide('03 · 四张图', '事实图：数据只有绑定来源、时间与证据后才可被推理', '不要求先建大数据湖；按问题接入，按证据治理', 11);
  addFlow(s, ['业务系统', '文档 / API / 表', 'SourceBinding', '对象与关系事实', 'OAG 查询'], 0.85, 2.05, 11.65, [C.fog, C.paleBlue, C.paleGold, C.mint, C.paleViolet], { h: 0.86, fontSize: 13 });
  const checks = [
    ['来源', '从哪里来，谁有变更权威'],
    ['时间', '何时有效，何时采集'],
    ['证据', '原文、记录或接口回链'],
    ['质量', '候选、已确认、冲突或过期'],
  ];
  checks.forEach((it, i) => addCard(s, 0.85 + i * 3.0, 3.45, 2.65, 1.65, it[0], it[1], [C.green,C.blue,C.gold,C.red][i], { bodySize: 12 }));
  addStatement(s, '快照只服务评测、发布与争议回放，不是企业采用平台的前置工程。', 1.35, 5.65, 10.6, 0.62, C.blue);
}

// 12 Runtime graph
{
  const s = baseSlide('03 · 四张图', '运行图：记录“这次为什么这样做”，不是堆一堆日志', 'Invocation、Logic、Tool、Action 与 Evidence 组成可回放链', 12);
  addFlow(s, ['输入引用', '模型判断', 'Logic 求值', '工具调用', 'Action 门', '输出引用'], 0.85, 2.0, 11.7, [C.fog, C.paleViolet, C.mint, C.paleBlue, C.paleRed, C.paleGold], { h: 0.78, fontSize: 12 });
  line(s, 1.4, 3.32, 10.3, 0, C.line, 2);
  const ev = [
    ['T1', '谁执行', 'Claw / 模型 / Skill'], ['T2', '读了什么', '事实 / 证据 / 版本'],
    ['T3', '算了什么', 'Logic / 参数 / 结果'], ['T4', '调用什么', 'MCP / Tool / 状态'],
    ['T5', '谁批准', 'Action / 人 / 理由'], ['T6', '产出什么', '结果引用 / 哈希'],
  ];
  ev.forEach((e, i) => {
    const x = 0.75 + i * 2.08;
    circle(s, x + 0.48, 3.08, 0.48, [C.blue,C.violet,C.green,C.gold,C.red,C.blue][i], e[0], C.white, 11);
    addText(s, e[1], x, 3.85, 1.45, 0.34, { fontSize: 14, bold: true, align: 'center' });
    addText(s, e[2], x, 4.35, 1.45, 0.75, { fontSize: 11, color: C.muted, align: 'center', breakLine: true, valign: 'top' });
  });
  addStatement(s, '运行图的最小可用性判据：一个失败结果能回到输入、证据、规则、工具、审批与版本。', 1.05, 5.75, 11.15, 0.62, C.violet);
}

// 13 Analysis view
{
  const s = baseSlide('03 · 四张图', '分析视图：让人先读懂报告，再下钻图谱', '围绕一个问题组织结论、证据、评论和知识回流', 13);
  rect(s, 0.78, 1.9, 7.55, 4.7, C.white, C.line, false, { shadow: makeShadow() });
  addText(s, '失败案例分析报告', 1.08, 2.15, 3.2, 0.42, { fontSize: 20, bold: true });
  addText(s, 'CASE-024 · 政务拟办 · 待专家确认', 1.08, 2.62, 4.6, 0.28, { fontSize: 11, color: C.muted });
  addText(s, '结论', 1.08, 3.15, 0.8, 0.3, { fontSize: 13, bold: true, color: C.green });
  addText(s, '责任知识覆盖了业务对象，但缺少适用层级约束，导致候选主体排序错误。', 1.08, 3.5, 6.65, 0.68, { fontSize: 16, bold: true, breakLine: true });
  line(s, 1.08, 4.4, 6.65, 0, C.line, 1);
  addText(s, '证据与步骤', 1.08, 4.62, 1.5, 0.3, { fontSize: 13, bold: true, color: C.blue });
  addText(s, '01 责任事实抽取  →  02 Logic 计算  →  03 主体确认  →  04 输出建议', 1.08, 5.0, 6.8, 0.38, { fontSize: 13 });
  addText(s, '专家评论：应增加“同级职责不直接映射为内部办理”的适用域。', 1.08, 5.65, 6.8, 0.45, { fontSize: 13, italic: true, color: C.red });
  addCard(s, 8.8, 2.0, 3.75, 1.4, '先看报告', '业务结论与影响先于技术拓扑', C.green, { bodySize: 12 });
  addCard(s, 8.8, 3.65, 3.75, 1.4, '再下钻图', '查看节点、时间线与证据关系', C.blue, { bodySize: 12 });
  addCard(s, 8.8, 5.3, 3.75, 1.4, '评论变知识', '评论 → Gap → Proposal，不直改 Release', C.red, { bodySize: 12 });
}

// 14 App and data
{
  const s = baseSlide('03 · 四张图', '应用是入口与视角，不是企业知识的所有者', '数据按 Tenant / Domain 治理，App 引用固定知识切片', 14);
  rect(s, 0.9, 1.9, 11.55, 0.78, C.dark, C.dark);
  addText(s, 'Tenant / Domain · 语义所有权与权限边界', 1.15, 2.05, 11.0, 0.42, { fontSize: 17, bold: true, color: C.white, align: 'center' });
  line(s, 3.1, 2.68, 0, 0.55, C.line, 1.5, 'triangle');
  line(s, 6.65, 2.68, 0, 0.55, C.line, 1.5, 'triangle');
  line(s, 10.2, 2.68, 0, 0.55, C.line, 1.5, 'triangle');
  addCard(s, 1.1, 3.25, 3.65, 2.2, 'Ontology Release', '组织级对象、关系、Logic、Action 与术语', C.green, { bodySize: 14, fill: C.mint });
  addCard(s, 4.85, 3.25, 3.65, 2.2, 'Fact / Evidence', '组织级事实、来源、时间、质量与证据', C.blue, { bodySize: 14, fill: C.paleBlue });
  addCard(s, 8.6, 3.25, 3.65, 2.2, 'Solution / App', '引用版本化知识；产生自己的运行图与分析视图', C.gold, { bodySize: 14, fill: C.paleGold });
  addStatement(s, '多个应用共享正式定义，各自保留运行上下文；禁止复制出第二套“应用私有本体”。', 1.25, 5.95, 10.8, 0.62, C.green);
}

// 15 Double loop
{
  const s = baseSlide('04 · 双闭环', '知识飞轮不是一句“越用越强”，而是两条受控回路', '执行结果只有经过评测、评论与提案，才可能变成新知识', 15, true);
  addText(s, '执行闭环', 0.85, 1.95, 2.0, 0.4, { fontSize: 21, bold: true, color: '8DB7E2' });
  addFlow(s, ['Release', 'Logic Skill', 'Claw', 'Trace', 'Evaluation'], 0.85, 2.55, 11.5, [C.green,C.blue,C.violet,C.red,C.gold], { h: 0.76, textColor: C.white });
  addText(s, '知识闭环', 0.85, 4.05, 2.0, 0.4, { fontSize: 21, bold: true, color: 'E18A83' });
  addFlow(s, ['问题 / 失败', 'Gap', 'Proposal', 'Review', '新 Release'], 0.85, 4.65, 11.5, [C.red,C.gold,C.violet,C.blue,C.green], { h: 0.76, textColor: C.white });
  line(s, 11.9, 3.34, 0, 1.2, '557064', 1.8, 'triangle');
  line(s, 1.25, 5.5, 0, -2.08, '557064', 1.8, 'triangle');
  addText(s, '任何自动回流都必须停在候选态', 4.1, 6.1, 5.1, 0.38, { fontSize: 15, bold: true, color: C.white, align: 'center' });
}

// 16 Five pillars
{
  const s = baseSlide('05 · 产品支柱', '五大支柱共同组成知识操作系统', '少一个，闭环都会断在不同位置', 16, true);
  const items = [
    ['01', 'AI 知识设计', '问题 → 提案'], ['02', '本体与事实治理', '定义 → 证据'],
    ['03', 'Skill 与 Action', '知识 → 执行'], ['04', 'Trace 与评测', '运行 → 证明'],
    ['05', '领域包', '项目 → 复用'],
  ];
  items.forEach((it, i) => {
    const x = 0.75 + i * 2.5;
    rect(s, x, 2.0, 2.18, 3.8, ['1A3028','1A2B36','2D2634','342321','332D1B'][i], ['376455','35536B','5C4A69','6C3B37','6F5B2A'][i]);
    circle(s, x + 0.7, 2.4, 0.78, [C.green,C.blue,C.violet,C.red,C.gold][i], it[0], C.white, 17);
    addText(s, it[1], x + 0.2, 3.55, 1.78, 0.78, { fontSize: 17, bold: true, color: C.white, align: 'center', breakLine: true });
    addText(s, it[2], x + 0.2, 4.72, 1.78, 0.5, { fontSize: 12, color: 'BFC8C1', align: 'center' });
  });
}

// 17 AI design strategy
{
  const s = baseSlide('05 · 产品支柱', 'AI 是建模入口，GUI 是治理与纠错工作台', '复杂性留在元模型和校验器里，不留给业务用户', 17);
  addQuote(s, '用户先说清楚要解决什么问题，再由 AI 帮他找到需要定义的对象、关系、判断和动作。', '产品原则：从目标进入，不从技术原语进入', 0.9, 2.0, 5.4);
  addCard(s, 7.0, 1.9, 5.25, 1.3, 'AI 负责', '理解材料 · 识别候选 · 解释差异 · 生成提案', C.green, { bodySize: 13, fill: C.mint });
  addCard(s, 7.0, 3.55, 5.25, 1.3, '确定性系统负责', 'Schema · 引用 · 权限 · 冲突 · 版本 · 影响', C.blue, { bodySize: 13, fill: C.paleBlue });
  addCard(s, 7.0, 5.2, 5.25, 1.3, '人负责', '业务语义 · 风险接受 · 审批 · 发布 · 豁免', C.red, { bodySize: 13, fill: C.paleRed });
  addStatement(s, 'AI 不拥有正式知识的写权限。', 1.1, 5.45, 4.9, 0.68, C.red);
}

// 18 AI design journey
{
  const s = baseSlide('05 · 产品支柱', '一条简单但完整的 AI 知识设计旅程', '模型可选择，资源可组合，正式变更只有一个出口', 18);
  const steps = [
    ['1', '描述目标', '问题、失败或期望'], ['2', '选择模型', '按能力与数据驻留'],
    ['3', '选择资源', '文档 / 数据 / API / 本体'], ['4', '生成提案', '对象 / 关系 / Logic / Action'],
    ['5', '验证审阅', '差异 / 影响 / 评论'], ['6', '形成 Release', '评测通过后发布'],
  ];
  steps.forEach((st, i) => {
    const x = 0.7 + i * 2.08;
    circle(s, x + 0.56, 2.15, 0.52, [C.green,C.blue,C.gold,C.violet,C.red,C.green][i], st[0], C.white, 14);
    if (i < 5) line(s, x + 1.1, 2.41, 0.95, 0, C.line, 1.4, 'triangle');
    addText(s, st[1], x, 3.0, 1.65, 0.42, { fontSize: 15, bold: true, align: 'center' });
    addText(s, st[2], x, 3.55, 1.65, 0.78, { fontSize: 11, color: C.muted, align: 'center', breakLine: true, valign: 'top' });
  });
  addStatement(s, 'AI 与 GUI 最终都汇入同一条治理链：ChangeProposal → Validation → Working Copy → Review → Release', 1.0, 5.2, 11.3, 0.78, C.green);
}

// 19 Ontology governance
{
  const s = baseSlide('05 · 产品支柱', '本体与事实治理：声明、证据和运行痕迹三分', '三类资产可以互相引用，但不能互相冒充', 19);
  addCard(s, 0.8, 2.0, 3.65, 3.65, '知识 · 应该如何理解', 'EntityType\nRelationDef\nLogicDef\nActionDef\nTerm / Policy\n\n版本、适用域、审批', C.green, { bodySize: 15, fill: C.mint });
  addCard(s, 4.85, 2.0, 3.65, 3.65, '事实 · 发生了什么', 'Entity / Relation\nState / Event\nSourceBinding\nEvidence\n\n时间、质量、来源', C.blue, { bodySize: 15, fill: C.paleBlue });
  addCard(s, 8.9, 2.0, 3.65, 3.65, '痕迹 · 系统做了什么', 'Invocation\nLogic Evaluation\nTool Call\nActionLog\n\n主体、版本、错误', C.violet, { bodySize: 15, fill: C.paleViolet });
  addText(s, '定义不能由运行结果直接覆盖', 1.15, 6.08, 3.0, 0.36, { fontSize: 12, bold: true, color: C.green, align: 'center' });
  addText(s, '事实不能由分析结论冒充', 5.15, 6.08, 3.0, 0.36, { fontSize: 12, bold: true, color: C.blue, align: 'center' });
  addText(s, '日志不能代替业务证据', 9.25, 6.08, 3.0, 0.36, { fontSize: 12, bold: true, color: C.violet, align: 'center' });
}

// 20 Simple GUI
{
  const s = baseSlide('05 · 产品支柱', 'GUI 要平铺、可搜、可改，不做“画图才能建模”', '图谱视图回到解释工具的位置', 20);
  rect(s, 0.78, 1.85, 11.85, 4.95, C.white, C.line, false, { shadow: makeShadow() });
  rect(s, 0.78, 1.85, 11.85, 0.65, C.dark, C.dark);
  addText(s, '定义库', 1.05, 1.98, 1.5, 0.36, { fontSize: 17, bold: true, color: C.white });
  rect(s, 2.55, 1.99, 4.0, 0.34, '2C3831', '46564C');
  addText(s, '搜索对象、关系、Logic、Action', 2.72, 2.0, 3.6, 0.3, { fontSize: 11, color: 'BFC8C1' });
  const tabs = ['全部', '对象', '关系', 'Logic', 'Action'];
  tabs.forEach((t, i) => {
    rect(s, 0.98 + i * 1.25, 2.78, 1.05, 0.42, i === 0 ? C.green : C.fog, i === 0 ? C.green : C.line, true);
    addText(s, t, 0.98 + i * 1.25, 2.82, 1.05, 0.32, { fontSize: 11, bold: i === 0, color: i === 0 ? C.white : C.muted, align: 'center' });
  });
  const rows = [
    ['政务来文', '对象', 'published', 'v1.4'], ['归口判断', 'Logic', 'working', 'v0.9'],
    ['形成拟办建议', 'Action', 'published', 'v1.2'], ['适用层级', '关系', 'review', 'v0.4'],
  ];
  rows.forEach((r, i) => {
    const y = 3.45 + i * 0.64;
    if (i % 2) rect(s, 1.0, y - 0.06, 7.2, 0.57, C.paper, C.paper);
    addText(s, r[0], 1.15, y, 2.45, 0.38, { fontSize: 13, bold: true });
    addText(s, r[1], 3.75, y, 1.1, 0.38, { fontSize: 12, color: C.muted });
    addText(s, r[2], 5.05, y, 1.25, 0.38, { fontSize: 11, color: r[2] === 'published' ? C.green : C.gold });
    addText(s, r[3], 6.65, y, 0.9, 0.38, { fontSize: 11, color: C.muted });
  });
  line(s, 8.48, 2.72, 0, 3.55, C.line, 1);
  addText(s, '详情与影响', 8.82, 2.85, 2.0, 0.38, { fontSize: 16, bold: true });
  addText(s, '业务语言表单\n版本差异\n影响对象\n验证结果\n评论与审批', 8.82, 3.45, 2.9, 2.15, { fontSize: 14, color: C.muted, breakLine: true, valign: 'top' });
  addText(s, '查看图谱', 10.75, 5.93, 1.2, 0.4, { fontSize: 11, bold: true, color: C.blue, align: 'center', fill: { color: C.paleBlue }, line: { color: C.blue } });
}

// 21 Logic Skill
{
  const s = baseSlide('05 · 产品支柱', 'Logic Skill：把知识编译成可移植契约', '可移植性与声明式程度成正比', 21);
  rect(s, 0.75, 2.0, 4.0, 4.15, C.dark, C.dark);
  addText(s, 'Logic Skill', 1.08, 2.28, 2.7, 0.46, { fontSize: 22, bold: true, color: C.white });
  const parts = ['manifest / capability', '声明式 DAG / gate', '规则即数据 / evaluator', 'Ontology Release ref', 'MCP tool schema', 'I/O contract', 'tests / hashes'];
  parts.forEach((p, i) => {
    rect(s, 1.05, 3.0 + i * 0.4, 3.38, 0.31, i % 2 ? '26372F' : '203029', '355145');
    addText(s, p, 1.18, 3.0 + i * 0.4, 3.1, 0.31, { fontSize: 10, color: 'C9D5CE' });
  });
  line(s, 4.95, 4.05, 1.05, 0, C.green, 2.2, 'triangle');
  const claws = [
    ['Codex', C.green], ['私有 Agent', C.blue], ['信创执行栈', C.red], ['自研 Claw', C.gold],
  ];
  claws.forEach((c, i) => {
    const x = 6.35 + (i % 2) * 3.0; const y = 2.2 + Math.floor(i / 2) * 1.85;
    rect(s, x, y, 2.55, 1.25, C.white, c[1], false, { shadow: makeShadow() });
    addText(s, c[0], x + 0.15, y + 0.2, 2.25, 0.42, { fontSize: 16, bold: true, align: 'center', color: c[1] });
    addText(s, 'load · run · trace', x + 0.15, y + 0.75, 2.25, 0.3, { fontSize: 10, color: C.muted, align: 'center' });
  });
  addStatement(s, 'SKILL.md 可以解释策略，但不能替代 DAG、Schema 和 Gate。', 6.35, 6.0, 5.55, 0.6, C.red);
}

// 22 Deterministic boundary
{
  const s = baseSlide('05 · 产品支柱', '把模型关进最窄判断槽，确定性能力持续下沉', '不是排斥 AI，而是把可复现部分从概率系统中拿出来', 22);
  addCard(s, 0.8, 2.0, 5.55, 3.95, '模型判断槽 · 允许概率', '开放文本抽取\n语义分类\n模糊关系候选\n解释与摘要\n未知模式发现\n\n输出必须带置信度与证据', C.violet, { bodySize: 16, fill: C.paleViolet });
  addCard(s, 6.95, 2.0, 5.55, 3.95, '确定性内核 · 必须一致', 'Schema / 引用 / 版本\n权限 / 幂等 / 审批\n规则求值 / 阈值\nAction gate\n指标聚合 / 回归比较\n\n相同输入必须得到相同结果', C.green, { bodySize: 16, fill: C.mint });
  line(s, 6.62, 2.45, 0, 2.9, C.line, 2);
  addText(s, '结晶', 6.32, 3.72, 0.6, 0.3, { fontSize: 11, bold: true, color: C.green, rotate: 270, align: 'center' });
  addStatement(s, '成熟判断从模型槽结晶为 Logic；不是让散文 Prompt 永久承担业务一致性。', 1.25, 6.35, 10.8, 0.5, C.gold);
}

// 23 Action governance
{
  const s = baseSlide('05 · 产品支柱', 'Action：知识对外部世界产生后果的唯一受控出口', '查询可以开放，改变必须经过身份、权限、策略与审批漏斗', 23);
  addFlow(s, ['Intent', 'Resolve', 'Authorize', 'Approve', 'Execute', 'Log'], 0.85, 2.05, 11.65, [C.fog,C.paleBlue,C.paleGold,C.paleRed,C.mint,C.paleViolet], { h: 0.82, fontSize: 12 });
  const labels = [
    ['意图', '要改变什么'], ['解析', '绑定哪个 ActionDef'], ['鉴权', '主体是否允许'],
    ['审批', '自然人、理由、有效期'], ['执行', '幂等、超时、补偿'], ['留痕', 'ActionLog 与证据'],
  ];
  labels.forEach((l, i) => {
    const x = 0.8 + i * 2.07;
    addText(s, l[0], x, 3.35, 1.65, 0.36, { fontSize: 14, bold: true, align: 'center' });
    addText(s, l[1], x, 3.83, 1.65, 0.68, { fontSize: 11, color: C.muted, align: 'center', breakLine: true, valign: 'top' });
  });
  addCard(s, 1.0, 5.15, 3.4, 1.2, '审批记人', '批准者必须是自然人，且不能是提交者本人', C.red, { bodySize: 11, fill: C.paleRed });
  addCard(s, 4.95, 5.15, 3.4, 1.2, '执行记体', '记录真实执行 Claw、模型、工具与版本', C.blue, { bodySize: 11, fill: C.paleBlue });
  addCard(s, 8.9, 5.15, 3.4, 1.2, '失败可补偿', 'Action 声明幂等键、超时与回滚语义', C.green, { bodySize: 11, fill: C.mint });
}

// 24 ActionLog
{
  const s = baseSlide('05 · 产品支柱', 'ActionLog 谁生成、存哪里、怎么清理', '执行端生成，Cognitive 统一索引；大对象不回灌数据库', 24);
  addCard(s, 0.78, 2.0, 2.8, 3.8, '1 · 生成', 'Claw / adapter 在真实执行点生成\n\n记录 Action、输入输出引用、审批、状态与错误', C.green, { bodySize: 14, fill: C.mint });
  addCard(s, 3.75, 2.0, 2.8, 3.8, '2 · 本地缓冲', '断网进入 local spool\n\n容量上限、TTL、重试与签名，恢复后回传', C.blue, { bodySize: 14, fill: C.paleBlue });
  addCard(s, 6.72, 2.0, 2.8, 3.8, '3 · 中央索引', 'Cognitive 保存标准摘要、引用、哈希与证据链接\n\n形成运行图', C.violet, { bodySize: 14, fill: C.paleViolet });
  addCard(s, 9.69, 2.0, 2.8, 3.8, '4 · 分层清理', 'Hot：评测窗口\nWarm：摘要与索引\nCold：归档/销毁\n\n保留期由领域政策决定', C.gold, { bodySize: 14, fill: C.paleGold });
  addStatement(s, '原始输入输出进入对象存储或客户指定存储；平台只留引用与完整性哈希。', 1.25, 6.22, 10.8, 0.55, C.red);
}

// 25 Report collaboration
{
  const s = baseSlide('05 · 产品支柱', '失败分析的最佳人机界面：可评论报告，而不是复杂关系图', '让业务专家在读得懂的结论上纠正系统，再沉淀规则', 25);
  addFlow(s, ['失败运行', '分析报告', '段落评论', '业务裁决', '知识 Gap', 'ChangeProposal'], 0.85, 2.0, 11.65, [C.paleRed,C.paleGold,C.paleBlue,C.mint,C.paleViolet,C.green], { h: 0.82, fontSize: 12 });
  addCard(s, 0.9, 3.35, 3.7, 2.65, '报告必须回答', '发生了什么\n为什么与预期不同\n影响是什么\n证据在哪里', C.green, { bodySize: 15 });
  addCard(s, 4.82, 3.35, 3.7, 2.65, '评论必须带上下文', '评论对象（结论/步骤/证据）\n评论人和角色\n建议适用域\n是否转知识候选', C.blue, { bodySize: 14 });
  addCard(s, 8.74, 3.35, 3.7, 2.65, '回流必须受控', '评论不能直改 Release\n先分类 Gap\n再验证影响\n回归通过才发布', C.red, { bodySize: 14 });
  addText(s, '图谱仍然保留：用于下钻关系、时间线与证据，而不是要求每个专家先学会读图。', 1.2, 6.4, 10.9, 0.32, { fontSize: 13, bold: true, color: C.violet, align: 'center' });
}

// 26 Evaluation
{
  const s = baseSlide('05 · 产品支柱', '没有评测，就没有发布', '能力、模型与 Claw 都必须在同一业务尺子下接受重复验证', 26);
  const gates = [
    ['结构门', 'Schema\n引用\n版本\n权限', C.green, C.mint],
    ['业务门', 'Gold\nHoldout\n领域阈值', C.blue, C.paleBlue],
    ['稳定门', '重复运行\n方差\n跨 Claw', C.violet, C.paleViolet],
    ['追溯门', '输入\n证据\nActionLog\n审批', C.red, C.paleRed],
  ];
  gates.forEach((g, i) => addCard(s, 0.75 + i * 3.05, 2.0, 2.7, 3.45, g[0], g[1], g[2], { bodySize: 16, fill: g[3] }));
  addStatement(s, '任一硬门失败：Release = blocked。豁免必须由自然人批准，记录理由和有效期。', 1.05, 5.95, 11.2, 0.72, C.red);
}

// 27 Domain pack
{
  const s = baseSlide('06 · 场景复用', '领域包：一次项目真正应该沉淀的六件套', '复用的单位不是页面，也不是一段 Prompt', 27, true);
  const items = [
    ['01', 'Ontology Slice', '对象 · 关系 · 术语'], ['02', 'Logic Set', '规则 · 例外 · 适用域'],
    ['03', 'Action Set', 'I/O · 权限 · 审批'], ['04', 'Logic Skill', 'DAG · MCP · capability'],
    ['05', 'Data / Evidence', '映射 · 证据 · 快照'], ['06', 'Evaluation Kit', 'Dataset · Gold · Gate'],
  ];
  items.forEach((it, i) => {
    const col = i % 3, row = Math.floor(i / 3);
    const x = 0.78 + col * 4.12, y = 1.95 + row * 2.15;
    rect(s, x, y, 3.75, 1.65, '1A251F', '33463B');
    circle(s, x + 0.25, y + 0.25, 0.48, [C.green,C.blue,C.red,C.violet,C.gold,C.green][i], it[0], C.white, 11);
    addText(s, it[1], x + 0.9, y + 0.18, 2.55, 0.42, { fontSize: 17, bold: true, color: C.white });
    addText(s, it[2], x + 0.9, y + 0.82, 2.55, 0.38, { fontSize: 11, color: 'BFC8C1' });
  });
  addText(s, '六件套必须 pin 同一 DomainPack revision，并携带内容哈希。', 2.15, 6.4, 9.0, 0.35, { fontSize: 14, bold: true, color: 'A9D8CF', align: 'center' });
}

// 28 Government sample
{
  const s = baseSlide('06 · 场景复用', '样板 A · 政务公文拟办：从失败追溯到知识修正', '首个样板证明四张图和双闭环能贯通，不搬运外部执行代码', 28);
  addFlow(s, ['来文 / 附件', 'WorkItem 对象化', '责任 Logic', '拟办建议', 'ActionLog', '报告评论', '新 Release'], 0.75, 1.95, 11.85, [C.fog,C.paleBlue,C.mint,C.paleGold,C.paleViolet,C.paleRed,C.green], { h: 0.78, fontSize: 11 });
  addCard(s, 0.8, 3.25, 3.7, 2.55, '平台读取', '来文、附件、责任知识、运行报告与证据引用', C.blue, { bodySize: 14, fill: C.paleBlue });
  addCard(s, 4.82, 3.25, 3.7, 2.55, '外部执行', 'Claw 抽取 WorkItem、求值 Logic、生成建议与 ActionLog', C.violet, { bodySize: 14, fill: C.paleViolet });
  addCard(s, 8.84, 3.25, 3.7, 2.55, '平台回流', '报告协作、Gap 分类、提案、回归与发布证据', C.green, { bodySize: 14, fill: C.mint });
  addStatement(s, '验收不是“路由跑通”，而是一次错误能被解释、评论、修正并防止回归。', 1.15, 6.2, 11.0, 0.55, C.red);
}

// 29 Banking sample
{
  const s = baseSlide('06 · 场景复用', '样板 B · 银行授信与合规：验证跨行业可迁移', '不修改平台内核，只更换领域包、数据映射与业务阈值', 29);
  addFlow(s, ['政策文件', '客户 / 产品事实', '准入与额度 Logic', '例外证据', '人工审批', '贷后反馈', '规则复审'], 0.75, 1.95, 11.85, [C.paleGold,C.paleBlue,C.mint,C.paleViolet,C.paleRed,C.fog,C.green], { h: 0.78, fontSize: 11 });
  addCard(s, 0.8, 3.25, 3.7, 2.55, 'Ontology Slice', '客户、产品、授信、担保、政策、风险信号与关系', C.green, { bodySize: 14, fill: C.mint });
  addCard(s, 4.82, 3.25, 3.7, 2.55, 'Logic / Action', '硬规则确定性求值；模型只做语义判断；高风险动作人审', C.red, { bodySize: 14, fill: C.paleRed });
  addCard(s, 8.84, 3.25, 3.7, 2.55, 'Evaluation Kit', '政策版本、Gold、例外集、重复运行与贷后误判回流', C.blue, { bodySize: 14, fill: C.paleBlue });
  addStatement(s, '第二样板的任务不是做完整银行产品，而是证明平台机制不依赖政务语义。', 1.1, 6.2, 11.1, 0.55, C.gold);
}

// 30 Isomorphism
{
  const s = baseSlide('06 · 场景复用', '平台化只有一种可检验形式：两条业务链同构', '只换领域包，不换四原语、治理链和评测方法', 30);
  const rows = [
    ['问题输入', '来文拟办', '授信审查', 'DesignTask / Resource'],
    ['业务对象', 'WorkItem / 责任主体', '客户 / 产品 / 授信', 'Ontology 四原语'],
    ['受控判断', '主协办归口', '准入 / 额度 / 例外', 'LogicDef / evaluator'],
    ['受控动作', '形成拟办建议', '提交审批 / 补件', 'ActionDef / gate'],
    ['运行证据', '路由步骤与依据', '规则命中与证据', 'Runtime Graph / ActionLog'],
    ['改进闭环', '失败案例评论', '误判 / 贷后反馈', 'Gap → Proposal → Eval'],
  ];
  const xs = [0.75,2.65,5.65,8.65], ws=[1.75,2.8,2.8,3.95];
  ['通用步骤','政务样板','银行样板','平台保持不变'].forEach((h,i)=>{
    rect(s,xs[i],1.9,ws[i],0.56,[C.dark,C.green,C.blue,C.gold][i],[C.dark,C.green,C.blue,C.gold][i]);
    addText(s,h,xs[i]+0.08,1.98,ws[i]-0.16,0.38,{fontSize:12,bold:true,color:i===3?C.dark:C.white,align:'center'});
  });
  rows.forEach((r,ri)=>{
    const y=2.55+ri*0.65;
    r.forEach((v,i)=>{
      rect(s,xs[i],y,ws[i],0.56,ri%2?C.fog:C.white,C.line);
      addText(s,v,xs[i]+0.1,y+0.05,ws[i]-0.2,0.44,{fontSize:11,bold:i===0||i===3,color:i===3?C.green:C.ink,align:i===0?'center':'left'});
    });
  });
  addText(s,'第二行业若必须修改平台原语，说明平台化尚未成立。',3.3,6.62,6.8,0.34,{fontSize:14,bold:true,color:C.red,align:'center'});
}

// 31 Target architecture
{
  const s = baseSlide('07 · 目标架构', '目标架构：知识控制面居中，数据与执行端保持开放', 'Cognitive 负责设计、治理、编译、发布与评测', 31);
  rect(s, 0.9, 1.85, 11.5, 0.72, C.fog, C.line);
  addText(s, '场景与分析层 · 政务 / 银行 / 其他企业应用', 1.1, 1.98, 11.1, 0.42, { fontSize: 16, bold: true, align: 'center' });
  line(s, 6.65, 2.57, 0, 0.48, C.line, 1.5, 'triangle');
  rect(s, 1.55, 3.05, 10.2, 1.05, C.dark, C.dark);
  addText(s, 'Cognitive 知识控制面', 1.85, 3.22, 3.1, 0.4, { fontSize: 20, bold: true, color: C.white });
  addText(s, 'AI 设计 · 治理 · 编译 · 版本 · 发布 · 评测', 5.0, 3.22, 6.2, 0.4, { fontSize: 14, color: 'BFC8C1', align: 'right' });
  line(s, 3.8, 4.1, 0, 0.55, C.line, 1.5, 'triangle');
  line(s, 6.65, 4.1, 0, 0.55, C.line, 1.5, 'triangle');
  line(s, 9.5, 4.1, 0, 0.55, C.line, 1.5, 'triangle');
  addCard(s, 0.95, 4.72, 3.55, 1.45, '数据 / AI Infra', '源系统 · 湖仓 · 模型服务', C.blue, { bodySize: 12, fill: C.paleBlue });
  addCard(s, 4.88, 4.72, 3.55, 1.45, 'Ontology / Fact / Evidence', '四原语 · OAG · Provenance', C.green, { bodySize: 12, fill: C.mint });
  addCard(s, 8.81, 4.72, 3.55, 1.45, '可插拔执行端', 'Codex · 私有 Agent · 其他 Claw', C.violet, { bodySize: 12, fill: C.paleViolet });
  line(s, 10.58, 6.17, -4.0, 0.65, C.red, 1.7, 'triangle');
  addText(s, 'Trace / ActionLog / Feedback', 7.25, 6.44, 3.2, 0.3, { fontSize: 11, bold: true, color: C.red, align: 'center' });
}

// 32 Boundaries and small-data start
{
  const s = baseSlide('07 · 目标架构', '企业没有“大量基础数据建设”，仍然可以开始', '从资源登记与小样本出发，逐步扩大事实覆盖', 32);
  addFlow(s, ['业务问题', '少量样例', '现有知识', 'Ontology Slice', '评测快照', '逐步补数'], 0.85, 1.95, 11.65, [C.paleRed,C.paleBlue,C.paleGold,C.mint,C.paleViolet,C.green], { h: 0.82, fontSize: 12 });
  addCard(s, 0.9, 3.35, 3.65, 2.55, '数据平台边界', '不要求全部搬入 Cognitive\n\n批量、CDC、联邦查询或文件接入均可；平台登记语义和证据', C.blue, { bodySize: 13, fill: C.paleBlue });
  addCard(s, 4.85, 3.35, 3.65, 2.55, 'AI Infra 边界', 'Cognitive 声明模型能力、数据驻留与评测要求\n\n外部负责算力、部署与推理服务', C.gold, { bodySize: 13, fill: C.paleGold });
  addCard(s, 8.8, 3.35, 3.65, 2.55, 'Claw 边界', 'Skill 与 Trace 契约稳定\n\n执行循环、模型选择和本地容错由 Claw 负责', C.violet, { bodySize: 13, fill: C.paleViolet });
  addStatement(s, '“接入即纳管”指来源、权限、版本和证据被治理，不等于先建一个集中数据区。', 1.05, 6.23, 11.2, 0.55, C.green);
}

// 33 Data connection
{
  const s = baseSlide('07 · 目标架构', '数据连接：先纳管语义与证据，不把“搬数据”当成唯一答案', '延续 AIP 的全域连接思想，但以最小必要集成适配企业现实', 33);
  const modes = [
    ['批量接入', '稳定表与历史文件', '形成可复现批次'],
    ['CDC / 事件', '关键状态变化', '增量更新事实'],
    ['联邦查询', '敏感或大规模数据', '数据留在源系统'],
    ['文档知识化', '制度、SOP、报告', '抽取候选与证据'],
    ['运行记录', 'Trace / ActionLog', '回收失败与反馈'],
  ];
  modes.forEach((m,i)=>{
    const x=0.72+i*2.5;
    rect(s,x,1.95,2.2,3.45,[C.white,C.paleBlue,C.mint,C.paleGold,C.paleViolet][i],[C.line,C.blue,C.green,C.gold,C.violet][i]);
    circle(s,x+0.72,2.3,0.72,[C.green,C.blue,C.violet,C.gold,C.red][i],String(i+1),C.white,16);
    addText(s,m[0],x+0.2,3.35,1.8,0.48,{fontSize:16,bold:true,align:'center'});
    addText(s,m[1],x+0.2,4.08,1.8,0.42,{fontSize:12,color:C.muted,align:'center'});
    addText(s,m[2],x+0.2,4.68,1.8,0.42,{fontSize:11,bold:true,color:[C.green,C.blue,C.violet,C.gold,C.red][i],align:'center'});
  });
  addStatement(s,'接入完成的判据不是“文件进来了”，而是来源、权限、revision、字段语义和证据定位都可被机器验证。',1.0,5.95,11.3,0.72,C.green);
}

// 34 Document knowledge pipeline
{
  const s = baseSlide('07 · 目标架构', '文档知识化：先保留证据，再把文本转成可审阅候选', '制度、SOP 与案例不是直接“入本体”，而是经过候选、校验与签字', 34);
  addFlow(s,['文件发现','解析 / OCR','结构识别','语义抽取','证据定位','知识候选','人工确认'],0.7,1.95,11.95,[C.fog,C.paleBlue,C.paleGold,C.paleViolet,C.mint,C.paleRed,C.green],{h:0.78,fontSize:11});
  addCard(s,0.8,3.2,3.65,2.55,'全量发现，轻量扫描','先识别文件、版本、类型、权限和变化，不把所有内容一次性送入模型。',C.blue,{bodySize:13,fill:C.paleBlue});
  addCard(s,4.85,3.2,3.65,2.55,'按问题精读','围绕当前 WorkItem 或设计目标裁剪正文、附件和上下文，控制成本与噪声。',C.violet,{bodySize:13,fill:C.paleViolet});
  addCard(s,8.9,3.2,3.65,2.55,'证据随候选走','每个对象、关系或 Logic 候选都带原文位置、文件 revision 与抽取收据。',C.green,{bodySize:13,fill:C.mint});
  addStatement(s,'LLM 输出是 Candidate，不是 Fact，更不是 Release。',2.2,6.15,8.9,0.6,C.red);
}

// 35 AI ontology drafting
{
  const s = baseSlide('07 · 目标架构', 'AI 本体起草：从材料到四原语，但不越过治理边界', '吸收“Agent 起草、人签字”的核心机制，落到统一 ChangeProposal', 35);
  addFlow(s,['目标与范围','资源选择','术语归一','四原语候选','五项校验','影响预览','人审合并'],0.7,1.95,11.95,[C.paleRed,C.paleBlue,C.paleGold,C.mint,C.paleViolet,C.fog,C.green],{h:0.78,fontSize:11});
  const checks=[
    ['结构完整','必填字段与类型'],['引用闭合','对象和关系不悬空'],['语义冲突','重名、同义与矛盾'],['权限边界','谁可定义、谁可批准'],['变更影响','消费方、数据与回归'],
  ];
  checks.forEach((c,i)=>addCard(s,0.72+i*2.5,3.25,2.18,2.05,c[0],c[1],[C.green,C.blue,C.gold,C.red,C.violet][i],{bodySize:11,fill:i%2?C.white:C.fog}));
  addStatement(s,'AI 的价值不在一次生成“正确本体”，而在更快提出可验证、可讨论、可追责的设计候选。',1.0,5.9,11.3,0.72,C.green);
}

// 36 Instantiation and mapping
{
  const s = baseSlide('07 · 目标架构', '实例化：映射确认一次，数据持续变成受治理对象', '自动化建立在版本化映射、幂等键和冻结防火墙之上', 36);
  addCard(s,0.82,2.0,3.25,3.75,'Source Mapping','源字段 → 本体属性\n身份字段 → 对象主键\n状态值 → 受控字典\n\n由 FDE / DataArchitect 确认',C.blue,{bodySize:15,fill:C.paleBlue});
  line(s,4.25,3.85,0.85,0,C.green,2,'triangle');
  addCard(s,5.28,2.0,3.25,3.75,'Instantiation','读取 mapping revision\n生成幂等键\n绑定证据与时间\n执行 TrustGate\n\n输出候选或可信事实',C.green,{bodySize:15,fill:C.mint});
  line(s,8.72,3.85,0.85,0,C.green,2,'triangle');
  addCard(s,9.75,2.0,2.75,3.75,'Projection','Registry\nGraph\nSearch\nVector\n\n一条受控写路径，多种可重建读模型',C.violet,{bodySize:14,fill:C.paleViolet});
  addStatement(s,'本体定义或映射 revision 变化时，旧事实不静默改写；重新投影必须可追踪、可回退。',1.0,6.15,11.3,0.6,C.red);
}

// 37 Dynamic ontology
{
  const s = baseSlide('07 · 目标架构', '动态本体：Event、Logic、Action 分责，状态变化才可安全触发任务', '“数据一变任务即发”必须有适用域、门控和人工责任', 37);
  addFlow(s,['事实变化','Event','Logic 判断','Action Proposal','权限 / 审批','Claw 执行','ActionLog'],0.7,1.95,11.95,[C.fog,C.paleBlue,C.mint,C.paleGold,C.paleRed,C.paleViolet,C.green],{h:0.78,fontSize:11});
  addCard(s,0.82,3.25,3.55,2.5,'Event · 发生了什么','对象状态或关系变化\n带时间、来源和幂等键\n不内含业务处置决定',C.blue,{bodySize:13,fill:C.paleBlue});
  addCard(s,4.88,3.25,3.55,2.5,'Logic · 应该如何判断','读取事实和知识\n输出判断、置信度与依据\n不直接调用外部系统',C.green,{bodySize:13,fill:C.mint});
  addCard(s,8.94,3.25,3.55,2.5,'Action · 是否允许改变','绑定权限、审批、工具、幂等和补偿\n高风险默认暂存待批',C.red,{bodySize:13,fill:C.paleRed});
  addStatement(s,'自动触发可以推进到“建议已生成”，不可把“高风险动作已执行”隐含在一句自动化里。',1.0,6.15,11.3,0.6,C.red);
}

// 38 OAG and Action
{
  const s = baseSlide('07 · 目标架构', 'OAG 是 Agent 的眼，Action 是受控的手', '对象查询与工具执行都从 Ontology 契约派生，但权限路径不同', 38);
  rect(s,0.8,2.0,5.65,3.85,C.paleBlue,C.blue);
  addText(s,'OAG · 眼',1.1,2.28,2.2,0.48,{fontSize:22,bold:true,color:C.blue});
  addText(s,'对象查询\n邻域遍历\n时间 / 权限约束\n证据摘要\n分析视图投影',1.1,3.05,2.7,2.15,{fontSize:16,color:C.ink,breakLine:true,valign:'top'});
  addText(s,'只读原语 · 可组合',4.25,4.95,1.6,0.36,{fontSize:11,bold:true,color:C.blue,align:'right'});
  rect(s,6.85,2.0,5.65,3.85,C.paleRed,C.red);
  addText(s,'Action · 手',7.15,2.28,2.4,0.48,{fontSize:22,bold:true,color:C.red});
  addText(s,'业务写入\n外部工具\n审批凭据\n幂等 / 补偿\nActionLog',7.15,3.05,2.7,2.15,{fontSize:16,color:C.ink,breakLine:true,valign:'top'});
  addText(s,'受控原语 · 后果可审计',10.1,4.95,1.8,0.36,{fontSize:11,bold:true,color:C.red,align:'right'});
  addStatement(s,'Agent 能看见什么、能改变什么，都由 Ontology、角色和当前上下文共同派生。',1.25,6.25,10.8,0.55,C.green);
}

// 39 Knowledge self-enhancement
{
  const s = baseSlide('07 · 目标架构', '知识自增强：系统发现缺口，人决定是否升级知识', '生成与评判解耦，候选与正式知识隔离', 39);
  addFlow(s,['运行失败','Gap 分类','补数 / 补关系 / 补 Logic','AI 生成候选','独立评测','专家签字','Release'],0.7,1.95,11.95,[C.paleRed,C.paleGold,C.paleBlue,C.paleViolet,C.mint,C.fog,C.green],{h:0.78,fontSize:11});
  const gaps=[
    ['Data Gap','缺事实或证据'],['Ontology Gap','缺对象、属性或关系'],['Logic Gap','规则、例外或适用域错误'],['Model Gap','语义判断不稳定'],['Tool / Policy Gap','工具、权限或审批失败'],
  ];
  gaps.forEach((g,i)=>addCard(s,0.72+i*2.5,3.25,2.18,2.05,g[0],g[1],[C.blue,C.green,C.violet,C.gold,C.red][i],{bodySize:11,fill:i%2?C.white:C.fog}));
  addStatement(s,'“发现缺口”可以自动；“修改正式知识”不可以自动。',2.3,5.95,8.7,0.68,C.red);
}

// 40 AI Infra boundary
{
  const s = baseSlide('07 · 目标架构', '与 AI Infra 的边界：模型能力外部化，业务反馈必须回流', '不重复建设算力和模型平台，但不能失去评测与治理主动权', 40);
  addCard(s,0.82,2.0,3.55,3.75,'Cognitive 提供','业务能力要求\n输入输出契约\n数据驻留要求\n固定评测集与阈值\n坏例、难例与效果反馈',C.green,{bodySize:15,fill:C.mint});
  line(s,4.55,3.15,0.8,0,C.green,2,'triangle');
  line(s,5.35,4.65,-0.8,0,C.red,2,'triangle');
  addCard(s,5.55,2.0,3.25,3.75,'能力契约','model capability\nlatency / cost class\ndata residency\nversion / receipt\nquota / fallback',C.gold,{bodySize:14,fill:C.paleGold});
  line(s,8.98,3.15,0.8,0,C.green,2,'triangle');
  line(s,9.78,4.65,-0.8,0,C.red,2,'triangle');
  addCard(s,9.98,2.0,2.55,3.75,'AI Infra 提供','算力\n模型部署\n推理服务\n训练 / 微调\n调用与训练回执',C.blue,{bodySize:15,fill:C.paleBlue});
  addStatement(s,'关键不是“能调用模型”，而是能锁定版本、复现结果、撤销授权并收回效果回执。',1.0,6.15,11.3,0.6,C.red);
}

// 41 Scenario template reuse
{
  const s = baseSlide('07 · 目标架构', '场景模板：预置的是起步资产与验收尺子，不是固定页面', '项目复利来自领域包厚度，而不是复制更多功能入口', 41);
  addFlow(s,['项目 1 交付','沉淀六件套 v1','项目 2 引用','客户 Overlay','回归验证','通用部分晋升 v2'],0.8,1.95,11.75,[C.paleBlue,C.mint,C.paleGold,C.paleViolet,C.paleRed,C.green],{h:0.82,fontSize:12});
  addCard(s,0.82,3.3,3.55,2.5,'模板提供','Ontology Slice\n默认 Logic / Action\n资源映射样例\n默认分析视图\nEvaluation Kit',C.green,{bodySize:13,fill:C.mint});
  addCard(s,4.88,3.3,3.55,2.5,'客户决定','数据源与权限\n本地术语\n阈值与例外\n审批角色\n保留策略',C.blue,{bodySize:13,fill:C.paleBlue});
  addCard(s,8.94,3.3,3.55,2.5,'平台计量','六件套逐项复用率\n首次价值时间\n修改与新增比例\n升级回归失败\n知识回流数量',C.gold,{bodySize:13,fill:C.paleGold});
  addStatement(s,'“70% 起步”只能由第二个真实项目的数据证明，不能写成平台默认承诺。',1.15,6.2,11.0,0.55,C.red);
}

// 33 Roadmap overview
{
  const s = baseSlide('08 · 路线图', '12–18 个月：先闭环，再扩行业，最后做规模复用', '每一阶段都有退出门，不以功能上线代替战略验证', 33, true);
  const phases = [
    ['P0', '契约冻结', '2026Q3', C.green], ['P1', '设计与追溯 MVP', '2026Q4', C.blue],
    ['P2', '可移植执行', '2027Q1', C.violet], ['P3', '跨行业飞轮', '2027Q2', C.red],
    ['P4', '方案产品化', '2027H2', C.gold],
  ];
  line(s, 1.2, 3.75, 10.8, 0, '51635A', 2.5);
  phases.forEach((p,i)=>{
    const x=0.85+i*2.48;
    circle(s,x+0.55,3.35,0.8,p[3],p[0],C.white,15);
    addText(s,p[1],x,2.1,1.9,0.72,{fontSize:16,bold:true,color:C.white,align:'center',breakLine:true});
    addText(s,p[2],x,4.55,1.9,0.34,{fontSize:12,bold:true,color:'A9D8CF',align:'center'});
  });
  addText(s,'战略退出门：跨行业不改内核 · 跨 Claw 确定性一致 · 失败可回流知识 · 第二项目交付提速',1.2,5.75,10.9,0.55,{fontSize:15,bold:true,color:C.white,align:'center',breakLine:true});
}

// 34 Phase 0-2
{
  const s = baseSlide('08 · 路线图', '前 9 个月：把“知识闭环”和“可移植执行”做实', '不并行铺开更多目录与场景', 34);
  const phases = [
    ['Phase 0 · 0–2 月', '契约冻结', '四原语 / 四张图\nProposal / ActionLog / EvalReport\nDomainPack / Skill manifest', '退出：revision 贯穿设计、Trace 与评测', C.green, C.mint],
    ['Phase 1 · 3–5 月', '设计与追溯 MVP', 'AI 知识设计\n平铺定义库\n失败报告评论闭环\n核心对象持久化', '退出：失败 → 评论 → 提案 → 发布可回放', C.blue, C.paleBlue],
    ['Phase 2 · 6–9 月', '可移植执行与门禁', 'Skill compiler\nLogic MCP / Action gate\n两个 Claw adapter\n重复运行与回归', '退出：确定性节点 100% 一致', C.violet, C.paleViolet],
  ];
  phases.forEach((p,i)=>{
    const x=0.75+i*4.15;
    rect(s,x,1.85,3.75,4.65,p[5],p[4],false,{shadow:makeShadow()});
    addText(s,p[0],x+0.22,2.08,3.3,0.28,{fontSize:11,bold:true,color:p[4]});
    addText(s,p[1],x+0.22,2.52,3.3,0.54,{fontSize:18,bold:true});
    addText(s,p[2],x+0.22,3.35,3.3,1.85,{fontSize:13,color:C.muted,breakLine:true,valign:'top'});
    line(s,x+0.22,5.4,3.3,0,C.line,1);
    addText(s,p[3],x+0.22,5.62,3.3,0.56,{fontSize:11,bold:true,color:C.ink,breakLine:true});
  });
}

// 35 Phase 3-4 and metrics
{
  const s = baseSlide('08 · 路线图', '后 9 个月：用第二行业和真实复用数据证明平台化', '目标数字只用于门禁，不制造未经验证的能力宣传', 35);
  addCard(s,0.75,1.9,5.7,2.2,'Phase 3 · 10–12 月','银行 Ontology Slice 与 Evaluation Kit\nGap 自动分类、知识消费与纠正度量\n\n退出：第二行业不修改平台四原语与核心引擎',C.red,{bodySize:13,fill:C.paleRed});
  addCard(s,6.85,1.9,5.7,2.2,'Phase 4 · 13–18 月','方案目录、依赖、激活、回退\n领域包兼容矩阵与升级回归\n\n退出：新项目从领域包启动，升级可回归',C.gold,{bodySize:13,fill:C.paleGold});
  const metrics = [
    ['证据可回链率','100%'], ['ActionLog 完整率','100%'], ['跨 Claw 确定性一致率','100%'],
    ['问题 → Proposal','≤30 分钟'], ['第二项目交付提速','≥30%'], ['六件套复用率','逐项实测'],
  ];
  metrics.forEach((m,i)=>{
    const x=0.78+(i%3)*4.1,y=4.65+Math.floor(i/3)*0.85;
    rect(s,x,y,3.75,0.62,i<3?C.dark:C.white,i<3?C.dark:C.line);
    addText(s,m[0],x+0.18,y+0.1,2.35,0.42,{fontSize:11,bold:true,color:i<3?C.white:C.ink});
    addText(s,m[1],x+2.55,y+0.1,1.0,0.42,{fontSize:14,bold:true,color:i<3?'8FD3C6':C.green,align:'right'});
  });
}

// 36 Decisions
{
  const s = baseSlide('09 · 管理决策', '现在需要拍板的五个决定', '战略不是再增加一组功能，而是明确接下来什么最重要', 36, true);
  const decisions = [
    ['01','定位','Cognitive = 知识控制面，不是统一 Agent Runtime'],
    ['02','首样板','政务拟办失败追溯与知识修正'],
    ['03','第二样板','银行授信 / 合规验证跨行业'],
    ['04','发布纪律','没有 Gold、重复运行、Trace 就不能 Published'],
    ['05','资源取舍','前 6 个月暂停重型流程编排与自建 Runtime'],
  ];
  decisions.forEach((d,i)=>{
    const y=1.75+i*0.92;
    circle(s,0.9,y,0.52,[C.green,C.blue,C.gold,C.red,C.violet][i],d[0],C.white,11);
    addText(s,d[1],1.65,y-0.02,1.35,0.5,{fontSize:16,bold:true,color:C.white});
    rect(s,3.1,y-0.05,9.15,0.62,'1A251F','33463B');
    addText(s,d[2],3.38,y+0.03,8.6,0.46,{fontSize:14,color:'D9E0DB'});
  });
  addText(s,'最终判断',0.92,6.53,1.3,0.32,{fontSize:12,bold:true,color:'8FD3C6'});
  addText(s,'知识成为可执行、可验证、可复用的组织资产，Cognitive 才真正成立。',2.25,6.4,9.8,0.55,{fontSize:20,bold:true,color:C.white});
}

pptx.writeFile({ fileName: '/Users/andredw/workspace/cognitive/cognitive-document/20-architecture/strategy/Cognitive-Ontology-AIP战略规划-v1.0.pptx' });

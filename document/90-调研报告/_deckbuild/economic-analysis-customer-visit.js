const pptxgen = require("pptxgenjs");

const pptx = new pptxgen();
pptx.layout = "LAYOUT_WIDE";
pptx.author = "Cognitive";
pptx.subject = "经济运行分析客户拜访交流";
pptx.title = "从文档劳动到可运行的经济分析能力";
pptx.company = "Cognitive";
pptx.lang = "zh-CN";
pptx.theme = {
  headFontFace: "苹方-简",
  bodyFontFace: "苹方-简",
  lang: "zh-CN",
};

const OUT = "/Users/andredw/workspace/cognitive/cognitive-document/90-调研报告/2026-07-18-经济运行分析-客户拜访交流建议稿.pptx";
const W = 13.333;
const H = 7.5;
const MX = 0.68;
const CW = W - MX * 2;
const FONT = "苹方-简";

const C = {
  ink: "1F2933",
  ink2: "334155",
  teal: "0B7A75",
  teal2: "3AAFA9",
  tealPale: "E5F4F1",
  coral: "E76F51",
  coralPale: "FCEBE5",
  gold: "D9A441",
  goldPale: "FAF2DE",
  green: "4C8C6B",
  greenPale: "E8F2EC",
  bg: "F5F7F6",
  card: "FFFFFF",
  line: "D8E0DE",
  muted: "64748B",
  soft: "EDF1F0",
  white: "FFFFFF",
  black: "0F172A",
};

const shadow = () => ({ type: "outer", color: "1F2933", blur: 7, offset: 2, angle: 90, opacity: 0.10 });
const text = (slide, value, opts) => slide.addText(value, { fontFace: FONT, margin: 0, breakLine: false, ...opts });
const box = (slide, x, y, w, h, fill = C.card, line = C.line, radius = true, withShadow = false) => {
  slide.addShape(radius ? pptx.ShapeType.roundRect : pptx.ShapeType.rect, {
    x, y, w, h,
    rectRadius: radius ? 0.05 : undefined,
    fill: { color: fill },
    line: { color: line, width: 1 },
    shadow: withShadow ? shadow() : undefined,
  });
};
const rule = (slide, x, y, w, color = C.line, width = 1) => {
  slide.addShape(pptx.ShapeType.line, { x, y, w, h: 0, line: { color, width } });
};
const note = (slide, value) => slide.addNotes(value);

function motif(slide, x = MX, y = 0.28) {
  [C.teal, C.ink, C.coral].forEach((color, i) => {
    slide.addShape(pptx.ShapeType.ellipse, {
      x: x + i * 0.18, y, w: 0.09, h: 0.09,
      fill: { color }, line: { color },
    });
  });
}

function header(slide, kicker, title, page) {
  slide.background = { color: C.bg };
  motif(slide);
  text(slide, kicker, {
    x: MX + 0.65, y: 0.23, w: 5.5, h: 0.2,
    fontSize: 10.5, bold: true, color: C.teal, charSpacing: 1.8,
  });
  text(slide, title, {
    x: MX, y: 0.64, w: CW, h: 0.52,
    fontSize: 29, bold: true, color: C.ink, fit: "shrink",
  });
  text(slide, `${String(page).padStart(2, "0")} / 13`, {
    x: W - 1.55, y: 0.25, w: 0.85, h: 0.18,
    fontSize: 9.5, color: C.muted, align: "right",
  });
  text(slide, "经济运行分析 · 客户交流建议稿", {
    x: MX, y: 7.14, w: 4.5, h: 0.16,
    fontSize: 9, color: C.muted,
  });
  text(slide, "材料 → 事实 → 分析", {
    x: W - 3.2, y: 7.14, w: 2.5, h: 0.16,
    fontSize: 9, bold: true, color: C.teal, align: "right",
  });
}

function pill(slide, x, y, w, label, fill, color = C.white) {
  slide.addShape(pptx.ShapeType.roundRect, {
    x, y, w, h: 0.36, rectRadius: 0.08,
    fill: { color: fill }, line: { color: fill },
  });
  text(slide, label, { x, y, w, h: 0.36, fontSize: 10.5, bold: true, color, align: "center", valign: "mid" });
}

function miniLabel(slide, x, y, label, color) {
  slide.addShape(pptx.ShapeType.ellipse, { x, y: y + 0.03, w: 0.13, h: 0.13, fill: { color }, line: { color } });
  text(slide, label, { x: x + 0.22, y, w: 2.7, h: 0.2, fontSize: 11, bold: true, color: C.ink2 });
}

function arrow(slide, x, y, w = 0.45, color = C.muted) {
  text(slide, "→", { x, y, w, h: 0.3, fontSize: 20, bold: true, color, align: "center", valign: "mid" });
}

function stepBox(slide, x, y, w, h, n, titleValue, detail, color, pale) {
  box(slide, x, y, w, h, pale, color, true, false);
  slide.addShape(pptx.ShapeType.ellipse, {
    x: x + 0.22, y: y + 0.22, w: 0.4, h: 0.4,
    fill: { color }, line: { color },
  });
  text(slide, String(n), { x: x + 0.22, y: y + 0.22, w: 0.4, h: 0.4, fontSize: 12, bold: true, color: C.white, align: "center", valign: "mid" });
  text(slide, titleValue, { x: x + 0.75, y: y + 0.18, w: w - 0.95, h: 0.32, fontSize: 15, bold: true, color: C.ink, fit: "shrink" });
  text(slide, detail, { x: x + 0.75, y: y + 0.58, w: w - 0.95, h: h - 0.72, fontSize: 11.5, color: C.muted, valign: "top", breakLine: true, fit: "shrink" });
}

// 01 Cover
{
  const s = pptx.addSlide();
  s.background = { color: C.ink };
  s.addShape(pptx.ShapeType.rect, { x: 0, y: 0, w: W, h: 0.1, fill: { color: C.teal }, line: { color: C.teal } });
  s.addShape(pptx.ShapeType.rect, { x: 0, y: 0.1, w: W, h: 0.04, fill: { color: C.coral }, line: { color: C.coral } });
  motif(s, MX, 0.72);
  text(s, "经济运行分析 · 客户拜访交流建议稿", {
    x: MX, y: 1.15, w: 6.2, h: 0.32,
    fontSize: 14, bold: true, color: "B8DCD8", charSpacing: 1.6,
  });
  text(s, "从文档劳动，\n到可运行的经济分析能力", {
    x: MX, y: 1.95, w: 7.7, h: 1.72,
    fontSize: 38, bold: true, color: C.white, breakLine: true, fit: "shrink",
  });
  text(s, "让每个数字有来源，让每个判断可复核，让每次工作都能沉淀。", {
    x: MX, y: 4.02, w: 7.6, h: 0.48,
    fontSize: 18, color: "DCE9E7",
  });

  // Visual rail: evidence -> fact -> analysis
  const railX = 9.05;
  const items = [
    ["材料", "报告 · 表格 · 系统", C.teal, C.tealPale],
    ["事实", "指标 · 期间 · 版本", C.gold, C.goldPale],
    ["分析", "趋势 · 归因 · 建议", C.coral, C.coralPale],
  ];
  items.forEach((it, i) => {
    const y = 1.58 + i * 1.55;
    box(s, railX, y, 3.45, 1.02, it[3], it[2], true, false);
    text(s, it[0], { x: railX + 0.25, y: y + 0.18, w: 0.82, h: 0.26, fontSize: 17, bold: true, color: it[2] });
    text(s, it[1], { x: railX + 1.05, y: y + 0.2, w: 2.1, h: 0.3, fontSize: 13.5, color: C.ink, fit: "shrink" });
    if (i < items.length - 1) text(s, "↓", { x: railX + 1.4, y: y + 1.04, w: 0.65, h: 0.46, fontSize: 18, bold: true, color: "8DB1AD", align: "center" });
  });
  text(s, "建议主题", { x: MX, y: 6.2, w: 1.1, h: 0.25, fontSize: 11, bold: true, color: C.coral });
  text(s, "客户获得结果，FDE 沉淀方案，平台复用机制", { x: MX + 1.15, y: 6.16, w: 6.5, h: 0.3, fontSize: 13, color: "C7D4D2" });
  text(s, "2026.07", { x: W - 2.0, y: 6.82, w: 1.3, h: 0.25, fontSize: 11, color: "8FA6A3", align: "right" });
  note(s, "开场不要从 AI 或平台架构讲起。先说明我们希望讨论的是：如何把客户已有的报告、数据和经验，变成能够持续使用的经济分析能力。今天重点不是演示大而全的平台，而是共同确认一个最小、可验收的业务闭环。");
}

// 02 Agenda
{
  const s = pptx.addSlide(); header(s, "交流结构", "这次拜访，希望共同回答四个问题", 2);
  const cards = [
    ["01", "现在最耗时的工作在哪里", "取数、核对、追溯，还是分析与成稿？", C.teal, C.tealPale],
    ["02", "客户最终想获得什么", "一份报告，还是可持续积累的分析对象？", C.gold, C.goldPale],
    ["03", "哪些判断必须由客户确认", "指标口径、公式、向好边界、审核角色。", C.coral, C.coralPale],
    ["04", "第一步如何小范围验证", "一个期次、一组材料、一套正式公式。", C.green, C.greenPale],
  ];
  cards.forEach((c, i) => {
    const x = MX + (i % 2) * 6.05;
    const y = 1.65 + Math.floor(i / 2) * 2.22;
    box(s, x, y, 5.72, 1.75, C.card, C.line, false, true);
    text(s, c[0], { x: x + 0.28, y: y + 0.25, w: 0.65, h: 0.34, fontSize: 18, bold: true, color: c[3] });
    s.addShape(pptx.ShapeType.rect, { x, y, w: 0.07, h: 1.75, fill: { color: c[3] }, line: { color: c[3] } });
    text(s, c[1], { x: x + 1.08, y: y + 0.22, w: 4.25, h: 0.36, fontSize: 17, bold: true, color: C.ink, fit: "shrink" });
    text(s, c[2], { x: x + 1.08, y: y + 0.76, w: 4.25, h: 0.52, fontSize: 13.5, color: C.muted, breakLine: true, fit: "shrink" });
  });
  text(s, "先对齐业务，再讨论技术；先定义验收，再扩大范围。", { x: MX, y: 6.32, w: CW, h: 0.42, fontSize: 19, bold: true, color: C.teal, align: "center" });
  note(s, "这一页用于建立会议节奏。四个问题都需要客户参与回答。尤其不要直接跳到产品功能清单，先确认当前工作中最重、最容易出错、最值得优先改造的环节。");
}

// 03 Current work
{
  const s = pptx.addSlide(); header(s, "业务现状", "问题不是没有数据，而是数据仍封装在文档里", 3);
  // left document stack
  const dx = MX + 0.15;
  [0, 1, 2].forEach((i) => {
    box(s, dx + i * 0.18, 1.78 + i * 0.14, 3.15, 3.45, i === 2 ? C.card : C.soft, C.line, false, i === 2);
  });
  text(s, "月度报告", { x: dx + 0.55, y: 2.18, w: 2.3, h: 0.34, fontSize: 18, bold: true, color: C.ink });
  rule(s, dx + 0.55, 2.72, 2.05, C.line, 1);
  ["行业总量与增速", "39 项核算指标", "原因与建议段落", "历史比较数据"].forEach((t, i) => {
    text(s, t, { x: dx + 0.58, y: 3.0 + i * 0.48, w: 2.15, h: 0.24, fontSize: 12.5, color: i === 1 ? C.coral : C.muted, bold: i === 1 });
  });
  text(s, "文档是证据，\n但不是五年分析数据库", { x: dx + 0.45, y: 5.52, w: 2.65, h: 0.62, fontSize: 14, bold: true, color: C.teal, align: "center", breakLine: true });

  arrow(s, 4.25, 3.25, 0.8, C.muted);

  const pains = [
    ["重复取数", "每次重新翻材料，历史数据没有沉淀。", C.teal],
    ["人工校对", "错行、小数点、期间和单位风险高。", C.gold],
    ["口径变化", "同名、同数量，不代表跨年可比。", C.coral],
    ["判断难追", "报告结论难回到事实、公式和原文。", C.green],
  ];
  pains.forEach((p, i) => {
    const x = 5.25 + (i % 2) * 3.58;
    const y = 1.78 + Math.floor(i / 2) * 2.0;
    box(s, x, y, 3.28, 1.56, C.card, C.line, false, false);
    s.addShape(pptx.ShapeType.ellipse, { x: x + 0.28, y: y + 0.28, w: 0.24, h: 0.24, fill: { color: p[2] }, line: { color: p[2] } });
    text(s, p[0], { x: x + 0.68, y: y + 0.22, w: 2.2, h: 0.3, fontSize: 16.5, bold: true, color: C.ink });
    text(s, p[1], { x: x + 0.68, y: y + 0.71, w: 2.24, h: 0.52, fontSize: 12.5, color: C.muted, breakLine: true, fit: "shrink" });
  });
  box(s, 5.25, 5.82, 6.86, 0.62, C.ink, C.ink, true, false);
  text(s, "知识存在，但尚未变成可查询、可计算、可复用的业务对象。", { x: 5.48, y: 5.82, w: 6.4, h: 0.62, fontSize: 15.5, bold: true, color: C.white, align: "center", valign: "mid", fit: "shrink" });
  note(s, "请客户确认：当前最耗时的是材料收集、逐项取数、校对、历史查找，还是原因分析和报告成稿？这会决定第一阶段应从统计产品自动填报还是历史指标回填切入。");
}

// 04 Outcomes
{
  const s = pptx.addSlide(); header(s, "客户价值", "客户真正需要的，不只是自动生成一份报告", 4);
  const outcomes = [
    ["01", "数据一次确认，持续复用", "历史数据进入事实库，下一次不再从文档恢复。", "从重复劳动中释放", C.teal, C.tealPale],
    ["02", "五年趋势可比、可解释", "每年口径有版本，不可比的位置明确断开。", "领导问数有可靠底座", C.gold, C.goldPale],
    ["03", "每个判断都有证据", "数字、公式、原因和建议都能回到来源与审核。", "报告可信、复核更快", C.coral, C.coralPale],
  ];
  outcomes.forEach((o, i) => {
    const x = MX + i * 4.08;
    box(s, x, 1.72, 3.72, 4.55, C.card, C.line, false, true);
    pill(s, x + 0.28, 2.0, 0.62, o[0], o[4]);
    text(s, o[1], { x: x + 0.28, y: 2.72, w: 3.1, h: 0.72, fontSize: 20, bold: true, color: C.ink, breakLine: true, fit: "shrink" });
    rule(s, x + 0.28, 3.62, 3.05, C.line, 1);
    text(s, o[2], { x: x + 0.28, y: 3.92, w: 3.05, h: 0.9, fontSize: 13.5, color: C.muted, breakLine: true, fit: "shrink" });
    box(s, x + 0.28, 5.25, 3.05, 0.58, o[5], o[5], true, false);
    text(s, o[3], { x: x + 0.42, y: 5.25, w: 2.77, h: 0.58, fontSize: 13, bold: true, color: o[4], align: "center", valign: "mid", fit: "shrink" });
  });
  note(s, "这三项是客户可感知的价值主题：减少重复取数、支撑跨年分析、提高报告可信度。后续每项平台能力都应能够回到其中一个结果，不能停留在技术名词。");
}

// 05 Knowledge engineering
{
  const s = pptx.addSlide(); header(s, "知识工程", "把材料与经验，变成可运行、可验证、可演进的资产", 5);
  const stages = [
    ["证据", "原文 · 原表", C.teal, C.tealPale],
    ["对象", "指标 · 行业", C.green, C.greenPale],
    ["事实", "期间 · 数值", C.gold, C.goldPale],
    ["事理", "公式 · 门禁", C.coral, C.coralPale],
    ["程序", "SOP · 审核", C.ink2, "E9EEF2"],
    ["运行", "Tool · Action", C.teal2, C.tealPale],
  ];
  stages.forEach((st, i) => {
    const x = MX + i * 2.03;
    box(s, x, 1.72, 1.72, 1.18, st[3], st[2], true, false);
    text(s, st[0], { x, y: 1.96, w: 1.72, h: 0.3, fontSize: 16, bold: true, color: st[2], align: "center" });
    text(s, st[1], { x, y: 2.42, w: 1.72, h: 0.22, fontSize: 11.5, color: C.ink, align: "center", fit: "shrink" });
    if (i < stages.length - 1) arrow(s, x + 1.73, 2.16, 0.3, C.muted);
  });

  // dual loops
  text(s, "业务运行循环", { x: MX, y: 3.58, w: 2.1, h: 0.3, fontSize: 15, bold: true, color: C.teal });
  box(s, MX, 4.02, 5.7, 1.38, C.card, C.line, false, false);
  text(s, "新材料 → 候选 → 审核 → 正式事实 → 分析发布", { x: MX + 0.38, y: 4.32, w: 4.95, h: 0.35, fontSize: 15, bold: true, color: C.ink, align: "center", fit: "shrink" });
  text(s, "每月产生可信结果", { x: MX + 0.38, y: 4.85, w: 4.95, h: 0.25, fontSize: 11.5, color: C.muted, align: "center" });

  text(s, "知识演进循环", { x: 6.93, y: 3.58, w: 2.1, h: 0.3, fontSize: 15, bold: true, color: C.coral });
  box(s, 6.93, 4.02, 5.72, 1.38, C.card, C.line, false, false);
  text(s, "纠错 / 新变化 → FDE 建模 → 金标回放 → 新版本", { x: 7.28, y: 4.32, w: 5.0, h: 0.35, fontSize: 15, bold: true, color: C.ink, align: "center", fit: "shrink" });
  text(s, "让后续运行越来越稳定", { x: 7.28, y: 4.85, w: 5.0, h: 0.25, fontSize: 11.5, color: C.muted, align: "center" });

  box(s, MX, 6.02, CW, 0.58, C.ink, C.ink, true, false);
  text(s, "知识工程的成果不是“存了多少文档”，而是能否正确回答、真实执行、解释来源并吸收纠错。", { x: MX + 0.35, y: 6.02, w: CW - 0.7, h: 0.58, fontSize: 14.5, bold: true, color: C.white, align: "center", valign: "mid", fit: "shrink" });
  note(s, "这一页是核心主题页。解释知识工程与知识库的区别：知识库解决检索，知识工程进一步管理对象、事实、规则、流程、工具、证据和版本。强调两条循环：每月产生结果，跨期改进方法。");
}

// 06 Object model
{
  const s = pptx.addSlide(); header(s, "客户资产", "客户最终获得的是一组共同工作的经济分析对象", 6);
  const layers = [
    ["定义层", "指标概念\n口径版本\n行业与期间", C.teal, C.tealPale],
    ["事实层", "指标事实\n行业运行事实\n期次快照", C.gold, C.goldPale],
    ["分析层", "趋势 · 贡献\n评价 · 主张\n风险 · 建议", C.coral, C.coralPale],
    ["交付层", "问数回答\n分析卡片\n报告版本", C.ink2, "E9EEF2"],
  ];
  layers.forEach((l, i) => {
    const x = MX + i * 3.02;
    box(s, x, 1.72, 2.62, 3.7, C.card, C.line, false, true);
    s.addShape(pptx.ShapeType.rect, { x, y: 1.72, w: 2.62, h: 0.72, fill: { color: l[2] }, line: { color: l[2] } });
    text(s, l[0], { x, y: 1.72, w: 2.62, h: 0.72, fontSize: 18, bold: true, color: C.white, align: "center", valign: "mid" });
    text(s, l[1], { x: x + 0.3, y: 2.8, w: 2.02, h: 1.68, fontSize: 16, bold: true, color: C.ink, align: "center", valign: "mid", breakLine: true, fit: "shrink" });
    if (i < layers.length - 1) arrow(s, x + 2.65, 3.25, 0.34, C.muted);
  });
  miniLabel(s, MX + 0.3, 5.82, "报告是交付投影，不是权威事实库", C.coral);
  miniLabel(s, MX + 5.0, 5.82, "事实一经发布不可原位覆盖", C.gold);
  miniLabel(s, MX + 9.05, 5.82, "每条主张保留事实与证据", C.teal);
  note(s, "客户价值在于这组对象，而不是一张本体图。定义、事实、分析、报告必须分开：口径变化不覆盖历史事实，分析判断不伪装成原始数据，报告可以修订但绑定当期事实快照。");
}

// 07 Version timeline
{
  const s = pptx.addSlide(); header(s, "历史可信", "同样是“39 项”，不代表跨年使用同一口径", 7);
  const years = [
    ["2021", "40", "partial", C.muted],
    ["2022", "41", "partial", C.muted],
    ["2023", "41", "partial", C.muted],
    ["2024", "39", "mapped", C.teal],
    ["2025", "39", "mapped", C.coral],
    ["2026", "39", "provisional", C.gold],
  ];
  const x0 = 1.15;
  const step = 2.03;
  rule(s, x0, 3.25, step * 5, "A9B8B5", 2.5);
  years.forEach((y, i) => {
    const x = x0 + i * step;
    s.addShape(pptx.ShapeType.ellipse, { x: x - 0.18, y: 3.07, w: 0.36, h: 0.36, fill: { color: y[3] }, line: { color: y[3] } });
    text(s, y[0], { x: x - 0.6, y: 1.7, w: 1.2, h: 0.28, fontSize: 15, bold: true, color: C.ink, align: "center" });
    text(s, y[1], { x: x - 0.6, y: 2.15, w: 1.2, h: 0.55, fontSize: 27, bold: true, color: y[3], align: "center" });
    text(s, "项指标", { x: x - 0.6, y: 2.68, w: 1.2, h: 0.2, fontSize: 10.5, color: C.muted, align: "center" });
    pill(s, x - 0.57, 3.62, 1.14, y[2], y[3]);
  });
  // 2025 revision callout
  box(s, 8.95, 4.55, 3.72, 1.42, C.coralPale, C.coral, false, false);
  text(s, "2025 年内也发生变化", { x: 9.25, y: 4.78, w: 3.1, h: 0.28, fontSize: 16, bold: true, color: C.coral });
  text(s, "1-2 月：2025.1\n3 月起：2025.2", { x: 9.25, y: 5.22, w: 3.1, h: 0.5, fontSize: 13.5, color: C.ink, breakLine: true });
  text(s, "同名、同数量、同页面位置，都不能代替语义确认。", { x: MX, y: 5.0, w: 7.65, h: 0.45, fontSize: 18, bold: true, color: C.ink });
  text(s, "跨年趋势必须标记：直接可比 / 桥接 / 重述 / 断开", { x: MX, y: 5.62, w: 7.65, h: 0.36, fontSize: 14, color: C.teal });
  note(s, "请客户确认：历史分析是否需要同时保留“当时发布口径”和“最新可比口径”？说明 2021-2023 当前仍处于 partial，不能宣称已经完成全量口径确认。");
}

// 08 Monthly cycle
{
  const s = pptx.addSlide(); header(s, "业务闭环", "数据 Pipeline、分析 SOP、业务编排各司其职", 8);
  const steps = [
    ["材料接收", "登记版本与密级", C.teal, C.tealPale],
    ["候选抽取", "Pipeline 只产候选", C.teal, C.tealPale],
    ["口径门禁", "识别年度与方法变化", C.gold, C.goldPale],
    ["事实审核", "人确认数值与映射", C.coral, C.coralPale],
    ["受控写入", "幂等写入正式事实", C.ink2, "E9EEF2"],
    ["分析 SOP", "趋势、贡献、对标", C.green, C.greenPale],
    ["报告审核", "确认结论后发布", C.coral, C.coralPale],
  ];
  steps.forEach((st, i) => {
    const top = i < 4;
    const idx = top ? i : i - 4;
    const x = top ? MX + idx * 3.0 : MX + 1.5 + idx * 3.55;
    const y = top ? 1.62 : 4.12;
    const w = top ? 2.62 : 3.12;
    stepBox(s, x, y, w, 1.45, i + 1, st[0], st[1], st[2], st[3]);
    if (top && i < 3) arrow(s, x + w, y + 0.58, 0.36, C.muted);
    if (!top && i < 6) arrow(s, x + w, y + 0.58, 0.42, C.muted);
  });
  text(s, "↓", { x: 6.07, y: 3.25, w: 0.5, h: 0.42, fontSize: 21, bold: true, color: C.muted, align: "center" });
  box(s, MX, 6.15, CW, 0.54, C.ink, C.ink, true, false);
  text(s, "模型生成候选和草稿；数据审核在事实写入前，报告审核在正式发布前。", { x: MX + 0.3, y: 6.15, w: CW - 0.6, h: 0.54, fontSize: 14.5, bold: true, color: C.white, align: "center", valign: "mid", fit: "shrink" });
  note(s, "这页说明三层边界：Pipeline 负责数据加工，Procedure 保存稳定分析 SOP，Orchestration 负责跨工具、人工门禁和发布。重点强调模型不能直接写权威事实，也不能直接发布报告。");
}

// 09 roles
{
  const s = pptx.addSlide(); header(s, "人机分工", "不是追求“无人参与”，而是让人只处理高价值判断", 9);
  const roles = [
    ["大模型", "发现候选", ["理解文档", "语义匹配", "原因线索", "草稿组织"], C.teal, C.tealPale],
    ["确定性程序", "保证可复算", ["公式与单位", "期间与聚合", "排序与校验", "幂等写入"], C.gold, C.goldPale],
    ["业务专家", "掌握变更权威", ["确认口径", "裁决冲突", "判断原因", "批准发布"], C.coral, C.coralPale],
  ];
  roles.forEach((r, i) => {
    const x = MX + i * 4.05;
    box(s, x, 1.68, 3.68, 4.52, C.card, C.line, false, true);
    pill(s, x + 0.28, 1.98, 1.1, r[0], r[3]);
    text(s, r[1], { x: x + 0.28, y: 2.65, w: 3.05, h: 0.38, fontSize: 18, bold: true, color: C.ink });
    r[2].forEach((item, j) => {
      s.addShape(pptx.ShapeType.ellipse, { x: x + 0.33, y: 3.35 + j * 0.54, w: 0.13, h: 0.13, fill: { color: r[3] }, line: { color: r[3] } });
      text(s, item, { x: x + 0.62, y: 3.28 + j * 0.54, w: 2.45, h: 0.24, fontSize: 13.5, color: C.ink2 });
    });
    rule(s, x + 0.28, 5.62, 3.05, C.line, 1);
    const no = i === 0 ? "不直接算正式数据、不写权威库" : i === 1 ? "不替代专家解释模糊语义" : "不再重复做机械搬运";
    text(s, no, { x: x + 0.28, y: 5.78, w: 3.05, h: 0.28, fontSize: 11.5, bold: true, color: r[3], align: "center", fit: "shrink" });
  });
  note(s, "把 AI 定位成候选发现和草稿助手，把程序定位成确定性执行器，把业务专家放在口径和发布权威位置。客户通常更容易接受这种分工，而不是“全自动报告”。");
}

// 10 boundaries
{
  const s = pptx.addSlide(); header(s, "交付边界", "客户、FDE、平台共同完成，但不做同一件事", 10);
  const cols = [
    ["客户获得", "业务结果", ["结构化历史事实", "年度口径版本", "趋势与归因对象", "可审核报告", "安全控制权"], C.coral, C.coralPale],
    ["FDE 沉淀", "领域方案", ["对象与关系", "映射与 Logic", "Procedure 与编排", "Tool 绑定", "样例与金标"], C.teal, C.tealPale],
    ["平台复用", "运行机制", ["解析与审核", "事实与版本", "受控写入", "编排与安全", "评测与回归"], C.ink2, "E9EEF2"],
  ];
  cols.forEach((c, i) => {
    const x = MX + i * 4.05;
    box(s, x, 1.62, 3.7, 4.72, C.card, C.line, false, true);
    s.addShape(pptx.ShapeType.rect, { x, y: 1.62, w: 3.7, h: 0.76, fill: { color: c[3] }, line: { color: c[3] } });
    text(s, c[0], { x, y: 1.62, w: 3.7, h: 0.76, fontSize: 19, bold: true, color: C.white, align: "center", valign: "mid" });
    text(s, c[1], { x: x + 0.32, y: 2.7, w: 3.05, h: 0.32, fontSize: 15, bold: true, color: c[3], align: "center" });
    c[2].forEach((v, j) => {
      text(s, v, { x: x + 0.55, y: 3.4 + j * 0.5, w: 2.58, h: 0.24, fontSize: 13.5, color: C.ink2, align: "center", fit: "shrink" });
      if (j < c[2].length - 1) rule(s, x + 0.85, 3.78 + j * 0.5, 2.0, C.line, 0.75);
    });
  });
  text(s, "平台不硬编码客户结论；方案不保存生产凭据；客户数据不离开授权安全域。", { x: MX, y: 6.55, w: CW, h: 0.34, fontSize: 14, bold: true, color: C.teal, align: "center" });
  note(s, "这页帮助客户理解交付边界。客户真正拥有的是业务对象、数据和工作闭环；FDE 把专家知识做成方案；平台提供底层机制。强调客户数据和凭据不会进入公共解决方案。");
}

// 11 evidence
{
  const s = pptx.addSlide(); header(s, "样例验证", "我们从真实材料开始，也如实保留尚未解决的部分", 11);
  const metrics = [
    ["5", "份受限样例", C.teal],
    ["110", "页 PDF", C.ink2],
    ["18", "张 DOCX 表格", C.gold],
    ["39", "条指标候选", C.coral],
  ];
  metrics.forEach((m, i) => {
    const x = MX + i * 3.02;
    box(s, x, 1.62, 2.63, 1.48, C.card, C.line, false, true);
    text(s, m[0], { x, y: 1.82, w: 2.63, h: 0.5, fontSize: 27, bold: true, color: m[2], align: "center" });
    text(s, m[1], { x, y: 2.5, w: 2.63, h: 0.25, fontSize: 12.5, color: C.muted, align: "center" });
  });

  text(s, "当前已经验证", { x: MX, y: 3.72, w: 2.1, h: 0.3, fontSize: 16, bold: true, color: C.teal });
  const good = ["原件哈希与处理版本", "DOCX 段落、表格和候选", "两次 Run 的结果演进", "SQLite 与 JSONL 一致性"];
  good.forEach((g, i) => miniLabel(s, MX, 4.22 + i * 0.48, g, C.teal));

  text(s, "当前不能夸大", { x: 6.95, y: 3.72, w: 2.1, h: 0.3, fontSize: 16, bold: true, color: C.coral });
  const gaps = ["67 页旧 PDF 仍待 OCR/Layout", "历史文档尚未全部批量处理", "抽取内容金标仍需补充", "贡献公式仍待正式确认"];
  gaps.forEach((g, i) => miniLabel(s, 6.95, 4.22 + i * 0.48, g, C.coral));

  box(s, MX, 6.3, CW, 0.52, C.goldPale, C.gold, true, false);
  text(s, "真实进展 + 明确边界，比“已经全自动”更能建立长期信任。", { x: MX + 0.3, y: 6.3, w: CW - 0.6, h: 0.52, fontSize: 14.5, bold: true, color: C.ink, align: "center", valign: "mid" });
  note(s, "如果客户希望看证明，可说明已有真实样例和两次版本化 Run，但必须明确：当前不是全量历史完成，旧 PDF 仍有 OCR/Layout 缺口，39 条指标候选主要来自原生 DOCX。");
}

// 12 roadmap
{
  const s = pptx.addSlide(); header(s, "落地路线", "从一个可验收闭环开始，再扩展到五年分析", 12);
  const phases = [
    ["阶段 0", "口径与金标", "确认模板、指标、公式\n准备人工正确结果", C.teal, C.tealPale],
    ["阶段 1", "单期闭环", "抽取、审核、写入\n形成当期快照", C.gold, C.goldPale],
    ["阶段 2", "历史回填", "OCR、年度版本\n五年事实与断点", C.coral, C.coralPale],
    ["阶段 3", "生产分析", "月度编排、归因\n报告与外部对标", C.green, C.greenPale],
  ];
  phases.forEach((p, i) => {
    const x = MX + i * 3.02;
    box(s, x, 1.62, 2.64, 3.55, C.card, C.line, false, true);
    pill(s, x + 0.28, 1.92, 0.95, p[0], p[3]);
    text(s, p[1], { x: x + 0.28, y: 2.62, w: 2.05, h: 0.42, fontSize: 19, bold: true, color: C.ink, align: "center", fit: "shrink" });
    text(s, p[2], { x: x + 0.28, y: 3.48, w: 2.05, h: 0.82, fontSize: 13.5, color: C.muted, align: "center", breakLine: true, fit: "shrink" });
    if (i < phases.length - 1) arrow(s, x + 2.65, 3.2, 0.33, C.muted);
  });
  box(s, MX, 5.72, CW, 0.72, C.ink, C.ink, true, false);
  text(s, "建议首个实验：1 个期次 + 1 套模板 + 1 组来源材料 + 1 组正式公式", { x: MX + 0.35, y: 5.72, w: CW - 0.7, h: 0.72, fontSize: 17, bold: true, color: C.white, align: "center", valign: "mid", fit: "shrink" });
  text(s, "验收：字段准确率 · 来源覆盖率 · 人工修改量 · 处理时间 · 重跑幂等", { x: MX, y: 6.66, w: CW, h: 0.25, fontSize: 12.5, color: C.teal, align: "center" });
  note(s, "建议不要一开始承诺全部历史和完整长报告。先选一个期次验证从材料到事实快照，再用一组正式公式做行业指标归因。只有这条链跑通，后续五年回填和报告生成才有基础。");
}

// 13 asks
{
  const s = pptx.addSlide();
  s.background = { color: C.ink };
  motif(s, MX, 0.48);
  text(s, "下一步", { x: MX + 0.65, y: 0.41, w: 2.0, h: 0.25, fontSize: 11, bold: true, color: "A8D8D2", charSpacing: 1.8 });
  text(s, "本次拜访，希望共同确认六件事", { x: MX, y: 1.1, w: CW, h: 0.62, fontSize: 31, bold: true, color: C.white });
  const asks = [
    ["01", "优先场景", "统计产品填报，还是历史趋势分析？"],
    ["02", "首期样本", "哪一个期次材料最完整、最适合验证？"],
    ["03", "正确答案", "是否能提供人工完成版本作为金标？"],
    ["04", "正式口径", "39 项定义、公式和向好边界由谁确认？"],
    ["05", "审核角色", "谁审核数据、方法、结论和正式发布？"],
    ["06", "安全边界", "企业明细在哪个安全域处理和存储？"],
  ];
  asks.forEach((a, i) => {
    const x = MX + (i % 2) * 6.1;
    const y = 2.05 + Math.floor(i / 2) * 1.27;
    box(s, x, y, 5.72, 0.98, "27343D", "40515B", false, false);
    text(s, a[0], { x: x + 0.25, y: y + 0.18, w: 0.55, h: 0.3, fontSize: 15, bold: true, color: i % 3 === 0 ? C.teal2 : i % 3 === 1 ? C.gold : C.coral });
    text(s, a[1], { x: x + 0.92, y: y + 0.16, w: 1.25, h: 0.3, fontSize: 15, bold: true, color: C.white });
    text(s, a[2], { x: x + 2.15, y: y + 0.17, w: 3.2, h: 0.38, fontSize: 12.5, color: "C9D6D3", fit: "shrink" });
  });
  box(s, MX, 6.25, CW, 0.58, C.teal, C.teal, true, false);
  text(s, "确认后，用一个小样本闭环证明价值，再决定历史回填与生产范围。", { x: MX + 0.3, y: 6.25, w: CW - 0.6, h: 0.58, fontSize: 16, bold: true, color: C.white, align: "center", valign: "mid" });
  text(s, "Cognitive · 经济运行分析客户交流", { x: MX, y: 7.05, w: 4.0, h: 0.2, fontSize: 9.5, color: "8FA6A3" });
  text(s, "13 / 13", { x: W - 1.5, y: 7.05, w: 0.8, h: 0.2, fontSize: 9.5, color: "8FA6A3", align: "right" });
  note(s, "用这一页收口并进入讨论。六个问题决定首期实验能否开始。最重要的是拿到一份空白模板、完整来源材料、人工正确版本和正式公式说明，同时明确数据与报告审核人。");
}

pptx.writeFile({ fileName: OUT }).then(() => console.log(`WROTE ${OUT}`));

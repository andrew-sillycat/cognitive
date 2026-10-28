const pptxgen = require("pptxgenjs");
const pres = new pptxgen();
pres.layout = "LAYOUT_WIDE"; // 13.3 x 7.5
pres.author = "认知中心";
pres.title = "以 task 为核心的人机协同";

// ---- palette ----
const NAVY = "1B3A6B", NAVYD = "13294D", TEAL = "0F8FA3", TEALL = "E1F0F3",
      AMBER = "D9872F", AMBERL = "FBEEDC", INK = "20303F", MUTED = "6E7C8C",
      BG = "F4F6F9", CARD = "FFFFFF", LINE = "D7DFE9", NAVYLL = "E9EEF6", GREY = "8A97A6";
const FONT = "PingFang SC";
const W = 13.3, H = 7.5, MX = 0.7, CW = W - 2 * MX;

const sh = () => ({ type: "outer", color: "1B3A6B", blur: 9, offset: 3, angle: 90, opacity: 0.13 });
const T = (s, t, o) => s.addText(t, Object.assign({ fontFace: FONT }, o));

function header(s, kicker, title) {
  s.background = { color: BG };
  T(s, kicker, { x: MX, y: 0.44, w: CW, h: 0.3, fontSize: 13, bold: true, color: TEAL, charSpacing: 3 });
  T(s, title, { x: MX, y: 0.74, w: CW, h: 0.7, fontSize: 29, bold: true, color: NAVY });
  T(s, "以 task 为核心的人机协同", { x: MX, y: 7.02, w: 5, h: 0.3, fontSize: 10, color: GREY });
}
function pageno(s, n) {
  T(s, String(n).padStart(2, "0") + " / 12", { x: W - 2.2, y: 7.02, w: 1.5, h: 0.3, fontSize: 10, color: GREY, align: "right" });
}
// task card
function task(s, x, y, w, h, label, opt = {}) {
  const fill = opt.fill || CARD, tc = opt.color || INK, ln = opt.line || LINE;
  s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x, y, w, h, fill: { color: fill }, line: { color: ln, width: 1 }, rectRadius: 0.08, shadow: sh() });
  T(s, label, { x, y, w, h, fontSize: opt.fs || 15, bold: true, color: tc, align: "center", valign: "middle" });
}
function arrow(s, x, y, w, color = MUTED) {
  T(s, "→", { x, y, w, h: 0.5, fontSize: 22, bold: true, color, align: "center", valign: "middle" });
}

// ============ P1 · Cover ============
let s = pres.addSlide();
s.background = { color: NAVY };
s.addShape(pres.shapes.RECTANGLE, { x: 0, y: 0, w: W, h: 0.16, fill: { color: AMBER } });
s.addShape(pres.shapes.RECTANGLE, { x: 0, y: 0.16, w: W, h: 0.06, fill: { color: TEAL } });
T(s, "福田各委办 · 人机协同汇报", { x: MX, y: 1.5, w: CW, h: 0.4, fontSize: 16, color: "AEC4E6", charSpacing: 2 });
T(s, "不是替代，是放大", { x: MX, y: 2.35, w: CW, h: 1.3, fontSize: 60, bold: true, color: "FFFFFF" });
T(s, "以 task 为核心的人机协同 —— 从一份发展报告说起", { x: MX, y: 3.85, w: CW, h: 0.6, fontSize: 23, color: "CADCFC" });
// motif 人+AI
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: MX, y: 5.0, w: 2.1, h: 0.7, fill: { color: AMBER }, rectRadius: 0.1 });
T(s, "人 · 主力", { x: MX, y: 5.0, w: 2.1, h: 0.7, fontSize: 16, bold: true, color: "FFFFFF", align: "center", valign: "middle" });
T(s, "＋", { x: MX + 2.1, y: 5.0, w: 0.7, h: 0.7, fontSize: 22, bold: true, color: "CADCFC", align: "center", valign: "middle" });
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: MX + 2.8, y: 5.0, w: 2.1, h: 0.7, fill: { color: TEAL }, rectRadius: 0.1 });
T(s, "AI · 副手", { x: MX + 2.8, y: 5.0, w: 2.1, h: 0.7, fontSize: 16, bold: true, color: "FFFFFF", align: "center", valign: "middle" });
T(s, "汇报对象：福田各委办　·　2026-07", { x: MX, y: 6.7, w: CW, h: 0.4, fontSize: 13, color: "8AA0C8" });

// ============ P2 · 从一份发展报告说起 ============
s = pres.addSlide(); header(s, "起 · 共鸣", "从一份发展报告说起"); pageno(s, 2);
T(s, [
  { text: "每半年，你都要写这样一份报告：", options: { bold: true, color: INK, fontSize: 18, breakLine: true, paraSpaceAfter: 10 } },
  { text: "上半年工作总结　＋　下半年工作计划", options: { bullet: true, color: INK, fontSize: 15, breakLine: true, paraSpaceAfter: 8 } },
  { text: "以经济指标为主线，用数据说成绩", options: { bullet: true, color: INK, fontSize: 15, breakLine: true, paraSpaceAfter: 8 } },
  { text: "给领导看的一份成绩单", options: { bullet: true, color: INK, fontSize: 15 } },
], { x: MX, y: 2.0, w: 5.9, h: 2.6, valign: "top" });
T(s, "但它其实不是「一件事」——", { x: MX, y: 5.2, w: 5.9, h: 0.5, fontSize: 19, bold: true, color: TEAL });
// report mock card
const rx = 7.4, rw = 5.2;
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: rx, y: 1.95, w: rw, h: 4.4, fill: { color: CARD }, line: { color: LINE, width: 1 }, rectRadius: 0.06, shadow: sh() });
s.addShape(pres.shapes.RECTANGLE, { x: rx, y: 1.95, w: rw, h: 0.85, fill: { color: NAVY } });
T(s, "某区 · 经济运行 · 上半年", { x: rx + 0.3, y: 1.95, w: rw - 0.6, h: 0.85, fontSize: 16, bold: true, color: "FFFFFF", valign: "middle" });
const rows = [["地区生产总值 (GDP)", "+5.4%", TEAL], ["社会消费品零售总额", "+3.2%", TEAL], ["固定资产投资", "-3.5%", AMBER], ["规上工业增加值", "+6.1%", TEAL], ["一般公共预算收入", "+4.9%", TEAL]];
rows.forEach((r, i) => {
  const yy = 3.05 + i * 0.62;
  T(s, r[0], { x: rx + 0.35, y: yy, w: 3.2, h: 0.5, fontSize: 13, color: INK, valign: "middle" });
  T(s, r[1], { x: rx + rw - 1.5, y: yy, w: 1.15, h: 0.5, fontSize: 15, bold: true, color: r[2], align: "right", valign: "middle" });
  if (i < rows.length - 1) s.addShape(pres.shapes.LINE, { x: rx + 0.35, y: yy + 0.55, w: rw - 0.7, h: 0, line: { color: LINE, width: 0.75 } });
});

// ============ P3 · 你的工作，本质是一件件 task ============
s = pres.addSlide(); header(s, "结构 · 钥匙", "你的工作，本质是一件件 task"); pageno(s, 3);
T(s, "把「写报告」拆开，是一串任务：", { x: MX, y: 1.75, w: CW, h: 0.4, fontSize: 17, color: MUTED });
const steps = ["定指标", "找数", "核对", "拟稿", "拼材料", "定稿"];
const cw6 = 1.72, gap6 = (CW - cw6 * 6) / 5, cy = 3.1, ch = 1.05;
steps.forEach((st, i) => {
  const x = MX + i * (cw6 + gap6);
  task(s, x, cy, cw6, ch, st, { color: NAVY });
  if (i < 5) arrow(s, x + cw6 + (gap6 - 0.4) / 2, cy + ch / 2 - 0.25, 0.4);
});
T(s, "每一个方块，就是一个 task。看懂这一点，就看懂了后面全部。", { x: MX, y: 4.9, w: CW, h: 0.5, fontSize: 17, bold: true, color: TEAL });

// ============ P4 · 今天的痛 ============
s = pres.addSlide(); header(s, "承 · 痛点", "今天：每个 task 都你一个人扛"); pageno(s, 4);
const heavy = { 1: 1, 2: 1, 4: 1 }; // 找数/核对/拼材料 = 粗活
steps.forEach((st, i) => {
  const x = MX + i * (cw6 + gap6);
  const isHeavy = heavy[i];
  task(s, x, 2.05, cw6, ch, st, isHeavy ? { fill: "EEF1F5", color: GREY, line: LINE } : { fill: AMBERL, color: AMBER, line: AMBER });
  T(s, isHeavy ? "粗活" : "判断", { x, y: 3.18, w: cw6, h: 0.3, fontSize: 11, color: isHeavy ? GREY : AMBER, align: "center" });
  if (i < 5) arrow(s, x + cw6 + (gap6 - 0.4) / 2, 2.05 + ch / 2 - 0.25, 0.4);
});
// time bar
T(s, "你的时间去哪了", { x: MX, y: 4.1, w: CW, h: 0.35, fontSize: 14, bold: true, color: INK });
const bx = MX, by = 4.55, bw = CW, bh = 0.75;
s.addShape(pres.shapes.RECTANGLE, { x: bx, y: by, w: bw * 0.74, h: bh, fill: { color: GREY } });
T(s, "找数 · 核对 · 排版 · 拼材料（粗活）", { x: bx, y: by, w: bw * 0.74, h: bh, fontSize: 14, bold: true, color: "FFFFFF", align: "center", valign: "middle" });
s.addShape(pres.shapes.RECTANGLE, { x: bx + bw * 0.74, y: by, w: bw * 0.26, h: bh, fill: { color: AMBER } });
T(s, "判断·决策", { x: bx + bw * 0.74, y: by, w: bw * 0.26, h: bh, fontSize: 13, bold: true, color: "FFFFFF", align: "center", valign: "middle" });
T(s, "不是人不行，是人被粗活锁住了——好钢没用到刀刃上。", { x: MX, y: 5.7, w: CW, h: 0.5, fontSize: 18, bold: true, color: AMBER });

// ============ P5 · 换个干法（母图） ============
s = pres.addSlide(); header(s, "转 · 人机协同", "换个干法：每个 task 上，配个 AI 副手"); pageno(s, 5);
const tx = 3.9, tw = 5.5, ty = 1.95;
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: tx, y: ty, w: tw, h: 3.9, fill: { color: CARD }, line: { color: NAVY, width: 1.5 }, rectRadius: 0.06, shadow: sh() });
T(s, "一个 TASK", { x: tx, y: ty + 0.15, w: tw, h: 0.4, fontSize: 13, bold: true, color: NAVY, align: "center", charSpacing: 3 });
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: tx + 0.4, y: ty + 0.75, w: tw - 0.8, h: 1.35, fill: { color: AMBERL }, line: { color: AMBER, width: 1 }, rectRadius: 0.06 });
T(s, [{ text: "你（做主）", options: { bold: true, fontSize: 18, color: AMBER, breakLine: true, paraSpaceAfter: 6 } }, { text: "判断 · 方向 · 拍板", options: { fontSize: 15, color: INK } }], { x: tx + 0.4, y: ty + 0.75, w: tw - 0.8, h: 1.35, align: "center", valign: "middle" });
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: tx + 0.4, y: ty + 2.3, w: tw - 0.8, h: 1.35, fill: { color: TEALL }, line: { color: TEAL, width: 1 }, rectRadius: 0.06 });
T(s, [{ text: "AI（副手）", options: { bold: true, fontSize: 18, color: TEAL, breakLine: true, paraSpaceAfter: 6 } }, { text: "找数 · 拟稿 · 排版 · 执行", options: { fontSize: 15, color: INK } }], { x: tx + 0.4, y: ty + 2.3, w: tw - 0.8, h: 1.35, align: "center", valign: "middle" });
T(s, "粗活交给 AI，判断留给你。\n你还是主力，只是多了个\n不知疲倦的副手。", { x: MX, y: 2.9, w: 2.9, h: 2, fontSize: 17, bold: true, color: NAVY, valign: "middle", lineSpacingMultiple: 1.2 });
T(s, "每一个 task\n都这么协同。", { x: tx + tw + 0.3, y: 3.1, w: 2.5, h: 1.4, fontSize: 16, color: MUTED, valign: "middle", lineSpacingMultiple: 1.2 });

// ============ P6 · 一个 task 怎么完成 ============
s = pres.addSlide(); header(s, "展开 · task 解剖", "一个 task 怎么完成：两只手 + 你的判断"); pageno(s, 6);
// two input boxes
const b1x = 1.2, b2x = 7.3, bwid = 4.8, bhy = 1.95, bhh = 1.5;
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: b1x, y: bhy, w: bwid, h: bhh, fill: { color: TEALL }, line: { color: TEAL, width: 1 }, rectRadius: 0.06, shadow: sh() });
T(s, [{ text: "输入 = 数据", options: { bold: true, fontSize: 17, color: TEAL, breakLine: true, paraSpaceAfter: 6 } }, { text: "AI 照实备好，可溯源、不编数", options: { fontSize: 14, color: INK } }], { x: b1x + 0.3, y: bhy, w: bwid - 0.6, h: bhh, valign: "middle" });
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: b2x, y: bhy, w: bwid, h: bhh, fill: { color: AMBERL }, line: { color: AMBER, width: 1 }, rectRadius: 0.06, shadow: sh() });
T(s, [{ text: "依据 = 你的经验/规则", options: { bold: true, fontSize: 17, color: AMBER, breakLine: true, paraSpaceAfter: 6 } }, { text: "AI 帮你调出来、随手可用", options: { fontSize: 14, color: INK } }], { x: b2x + 0.3, y: bhy, w: bwid - 0.6, h: bhh, valign: "middle" });
// arrows down to center
T(s, "↓", { x: b1x + bwid / 2 - 0.3, y: 3.5, w: 0.6, h: 0.4, fontSize: 20, bold: true, color: MUTED, align: "center" });
T(s, "↓", { x: b2x + bwid / 2 - 0.3, y: 3.5, w: 0.6, h: 0.4, fontSize: 20, bold: true, color: MUTED, align: "center" });
// center judgment
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: 4.4, y: 3.95, w: 4.5, h: 1.1, fill: { color: NAVY }, rectRadius: 0.08, shadow: sh() });
T(s, "你的判断", { x: 4.4, y: 3.95, w: 4.5, h: 1.1, fontSize: 22, bold: true, color: "FFFFFF", align: "center", valign: "middle" });
T(s, "↓", { x: 6.35, y: 5.1, w: 0.6, h: 0.4, fontSize: 20, bold: true, color: MUTED, align: "center" });
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: 4.4, y: 5.5, w: 4.5, h: 0.95, fill: { color: CARD }, line: { color: NAVY, width: 1.25 }, rectRadius: 0.08 });
T(s, "产出：初稿 / 结论", { x: 4.4, y: 5.5, w: 4.5, h: 0.95, fontSize: 17, bold: true, color: NAVY, align: "center", valign: "middle" });

// ============ P7 · task 串接 ============
s = pres.addSlide(); header(s, "机制 · 连接", "task 会串接：一件带出下一件"); pageno(s, 7);
const c1 = { x: MX, w: 3.7 }, c2 = { x: 4.85, w: 3.7 }, c3 = { x: 9.0, w: 3.6 };
const cyy = 2.6, chh = 1.9;
function chain(x, w, titleT, bodyT, col, colL) {
  s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x, y: cyy, w, h: chh, fill: { color: colL }, line: { color: col, width: 1.25 }, rectRadius: 0.06, shadow: sh() });
  T(s, [{ text: titleT, options: { bold: true, fontSize: 15, color: col, breakLine: true, paraSpaceAfter: 8 } }, { text: bodyT, options: { fontSize: 14, color: INK } }], { x: x + 0.3, y: cyy + 0.25, w: w - 0.6, h: chh - 0.5, valign: "top" });
}
chain(c1.x, c1.w, "① 报告初稿 task", "固投 -3.5%（承压）\n如实记下，缺投资明细", NAVY, NAVYLL);
chain(c2.x, c2.w, "② 补数 task（你发起）", "AI 去要台账 / 问归口部门\n把明细补齐", TEAL, TEALL);
chain(c3.x, c3.w, "③ 回到你 · 定稿", "拿回明细，你判断\n怎么写、要不要追因", AMBER, AMBERL);
arrow(s, c1.x + c1.w, cyy + chh / 2 - 0.25, c2.x - (c1.x + c1.w), MUTED);
arrow(s, c2.x + c2.w, cyy + chh / 2 - 0.25, c3.x - (c2.x + c2.w), MUTED);
T(s, "一个 task 的缺口，触发下一个 task —— 连接性来自 task 链，不靠一张大图。", { x: MX, y: 4.95, w: CW, h: 0.45, fontSize: 16, color: MUTED });
T(s, "追不追、怎么写，始终你说了算。", { x: MX, y: 5.5, w: CW, h: 0.5, fontSize: 19, bold: true, color: AMBER });

// ============ P8 · 经验越用越值钱 ============
s = pres.addSlide(); header(s, "价值 · 个人资产", "你的经验，在 task 里越用越值钱"); pageno(s, 8);
const hx1 = MX, hx2 = 6.95, hw = 5.65, hy = 2.1, hh = 3.1;
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: hx1, y: hy, w: hw, h: hh, fill: { color: "EEF1F5" }, line: { color: LINE, width: 1 }, rectRadius: 0.06, shadow: sh() });
T(s, [{ text: "以前", options: { bold: true, fontSize: 18, color: GREY, breakLine: true, paraSpaceAfter: 12 } },
  { text: "经验会忘", options: { bullet: true, fontSize: 16, color: INK, breakLine: true, paraSpaceAfter: 8 } },
  { text: "口口相传、说不清", options: { bullet: true, fontSize: 16, color: INK, breakLine: true, paraSpaceAfter: 8 } },
  { text: "人走带不走", options: { bullet: true, fontSize: 16, color: INK } }], { x: hx1 + 0.45, y: hy + 0.4, w: hw - 0.9, h: hh - 0.7, valign: "top" });
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: hx2, y: hy, w: hw, h: hh, fill: { color: AMBERL }, line: { color: AMBER, width: 1.25 }, rectRadius: 0.06, shadow: sh() });
T(s, [{ text: "现在", options: { bold: true, fontSize: 18, color: AMBER, breakLine: true, paraSpaceAfter: 12 } },
  { text: "AI 帮你把「怎么写得好」记下来", options: { bullet: true, fontSize: 16, color: INK, breakLine: true, paraSpaceAfter: 8 } },
  { text: "随 task 自动调用，随手可用", options: { bullet: true, fontSize: 16, color: INK, breakLine: true, paraSpaceAfter: 8 } },
  { text: "越用越准，越干越快", options: { bullet: true, fontSize: 16, color: INK } }], { x: hx2 + 0.45, y: hy + 0.4, w: hw - 0.9, h: hh - 0.7, valign: "top" });
T(s, "这是你的生产力资产 —— 归你、放大你。", { x: MX, y: 5.55, w: CW, h: 0.5, fontSize: 19, bold: true, color: AMBER, align: "center" });

// ============ P9 · task 是桥 ============
s = pres.addSlide(); header(s, "升华 · 个人与组织", "task 是个人与组织的桥"); pageno(s, 9);
// left pillar 个人, right pillar 组织
const pw = 3.4, ph = 2.5, py = 2.6;
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: MX, y: py, w: pw, h: ph, fill: { color: AMBERL }, line: { color: AMBER, width: 1.25 }, rectRadius: 0.06, shadow: sh() });
T(s, [{ text: "个人", options: { bold: true, fontSize: 20, color: AMBER, breakLine: true, paraSpaceAfter: 8 } }, { text: "你的工作台\n经验 · 草稿 · 判断\n自由生长", options: { fontSize: 14, color: INK } }], { x: MX, y: py + 0.35, w: pw, h: ph - 0.6, align: "center", valign: "top" });
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: W - MX - pw, y: py, w: pw, h: ph, fill: { color: NAVYLL }, line: { color: NAVY, width: 1.25 }, rectRadius: 0.06, shadow: sh() });
T(s, [{ text: "组织", options: { bold: true, fontSize: 20, color: NAVY, breakLine: true, paraSpaceAfter: 8 } }, { text: "全区共享规则\n口径 · 标准 · 资源\n权威确认", options: { fontSize: 14, color: INK } }], { x: W - MX - pw, y: py + 0.35, w: pw, h: ph - 0.6, align: "center", valign: "top" });
// bridge
const bxx = MX + pw, bww = (W - MX - pw) - (MX + pw);
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: bxx + 0.25, y: py + 0.75, w: bww - 0.5, h: 1.0, fill: { color: TEAL }, rectRadius: 0.1, shadow: sh() });
T(s, "task（桥）", { x: bxx + 0.25, y: py + 0.75, w: bww - 0.5, h: 1.0, fontSize: 20, bold: true, color: "FFFFFF", align: "center", valign: "middle" });
T(s, "你的好产出 →（经确认）→ 组织能力", { x: bxx, y: py + 0.05, w: bww, h: 0.5, fontSize: 13, bold: true, color: AMBER, align: "center" });
T(s, "组织规则 / 资源 →（反哺）→ 你", { x: bxx, y: py + 1.95, w: bww, h: 0.5, fontSize: 13, bold: true, color: NAVY, align: "center" });
T(s, "贡献自愿　·　确认有人把关　·　人始终在中心", { x: MX, y: 5.7, w: CW, h: 0.5, fontSize: 18, bold: true, color: TEAL, align: "center" });

// ============ P10 · 放大到全区 ============
s = pres.addSlide(); header(s, "全景 · 协同治理", "放大到全区：以 task 为核心的协同治理"); pageno(s, 10);
// units row + vertical connectors down to a wide hub bar
const depts = ["发改委", "财政局", "教育局", "街道办"];
const uw10 = 2.7, ug10 = (CW - uw10 * 4) / 3, uy10 = 1.85, uh10 = 1.15, hyBar = 3.65;
depts.forEach((d, i) => {
  const ux = MX + i * (uw10 + ug10);
  s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: ux, y: uy10, w: uw10, h: uh10, fill: { color: CARD }, line: { color: LINE, width: 1 }, rectRadius: 0.06, shadow: sh() });
  T(s, d, { x: ux, y: uy10 + 0.12, w: uw10, h: 0.35, fontSize: 14, bold: true, color: NAVY, align: "center" });
  const chw = (uw10 - 0.75) / 2;
  s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: ux + 0.3, y: uy10 + 0.55, w: chw, h: 0.45, fill: { color: AMBER }, rectRadius: 0.06 });
  T(s, "人", { x: ux + 0.3, y: uy10 + 0.55, w: chw, h: 0.45, fontSize: 12, bold: true, color: "FFFFFF", align: "center", valign: "middle" });
  s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: ux + uw10 / 2 + 0.075, y: uy10 + 0.55, w: chw, h: 0.45, fill: { color: TEAL }, rectRadius: 0.06 });
  T(s, "AI", { x: ux + uw10 / 2 + 0.075, y: uy10 + 0.55, w: chw, h: 0.45, fontSize: 12, bold: true, color: "FFFFFF", align: "center", valign: "middle" });
  s.addShape(pres.shapes.LINE, { x: ux + uw10 / 2, y: uy10 + uh10, w: 0, h: hyBar - (uy10 + uh10), line: { color: MUTED, width: 1.25 } });
});
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: MX, y: hyBar, w: CW, h: 1.15, fill: { color: NAVY }, rectRadius: 0.06, shadow: sh() });
T(s, "全区共享：数据 · 规则（人人可取，贡献经确认才写入）", { x: MX, y: hyBar, w: CW, h: 1.15, fontSize: 18, bold: true, color: "FFFFFF", align: "center", valign: "middle" });
// bottom strip
s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: MX, y: 5.35, w: CW, h: 0.9, fill: { color: TEALL }, rectRadius: 0.06 });
T(s, "数据照记　·　经验共享　·　task 可追　·　人人主力", { x: MX, y: 5.35, w: CW, h: 0.9, fontSize: 18, bold: true, color: NAVY, align: "center", valign: "middle" });

// ============ P11 · 带来什么 ============
s = pres.addSlide(); header(s, "合 · 收益", "带来什么：每个人的生产力提升"); pageno(s, 11);
function bar2(label, y, heavyPct, heavyColor, judgeColor) {
  T(s, label, { x: MX, y: y - 0.02, w: 2.0, h: 0.6, fontSize: 15, bold: true, color: INK, valign: "middle" });
  const x0 = MX + 2.1, wtot = CW - 2.1;
  s.addShape(pres.shapes.RECTANGLE, { x: x0, y, w: wtot * heavyPct, h: 0.6, fill: { color: heavyColor } });
  T(s, "粗活", { x: x0, y, w: wtot * heavyPct, h: 0.6, fontSize: 12, bold: true, color: "FFFFFF", align: "center", valign: "middle" });
  s.addShape(pres.shapes.RECTANGLE, { x: x0 + wtot * heavyPct, y, w: wtot * (1 - heavyPct), h: 0.6, fill: { color: judgeColor } });
  T(s, "判断·决策", { x: x0 + wtot * heavyPct, y, w: wtot * (1 - heavyPct), h: 0.6, fontSize: 12, bold: true, color: "FFFFFF", align: "center", valign: "middle" });
}
bar2("今天", 2.15, 0.74, GREY, AMBER);
bar2("人机协同", 3.25, 0.30, TEAL, AMBER);
T(s, "粗活时间大降　→　判断时间大增", { x: MX + 2.1, y: 4.0, w: CW - 2.1, h: 0.4, fontSize: 14, color: MUTED });
// three benefit chips
const chips = [["找数省时", "AI 跑腿，不再翻文件", TEAL], ["初稿更快", "AI 拟稿，你审你定", NAVY], ["经验可复用", "越用越准，人更强", AMBER]];
chips.forEach((c, i) => {
  const cwd = 3.7, cgp = (CW - cwd * 3) / 2, cxx = MX + i * (cwd + cgp), cyc = 4.85;
  s.addShape(pres.shapes.ROUNDED_RECTANGLE, { x: cxx, y: cyc, w: cwd, h: 1.4, fill: { color: CARD }, line: { color: c[2], width: 1.25 }, rectRadius: 0.06, shadow: sh() });
  T(s, [{ text: c[0], options: { bold: true, fontSize: 18, color: c[2], breakLine: true, paraSpaceAfter: 6 } }, { text: c[1], options: { fontSize: 13, color: INK } }], { x: cxx + 0.3, y: cyc, w: cwd - 0.6, h: 1.4, valign: "middle" });
});
T(s, "落点在「人」，不是「省人」。", { x: MX, y: 6.45, w: CW, h: 0.4, fontSize: 15, bold: true, color: MUTED, align: "center" });

// ============ P12 · 结语 ============
s = pres.addSlide();
s.background = { color: NAVY };
s.addShape(pres.shapes.RECTANGLE, { x: 0, y: 7.28, w: W, h: 0.16, fill: { color: AMBER } });
s.addShape(pres.shapes.RECTANGLE, { x: 0, y: 7.22, w: W, h: 0.06, fill: { color: TEAL } });
T(s, "不是替代人，\n是让每个人成为更强的自己。", { x: MX, y: 2.3, w: CW, h: 2.2, fontSize: 46, bold: true, color: "FFFFFF", align: "center", valign: "middle", lineSpacingMultiple: 1.15 });
T(s, "以 task 为核心的人机协同 —— 从一份发展报告开始。", { x: MX, y: 4.9, w: CW, h: 0.6, fontSize: 20, color: "CADCFC", align: "center" });

pres.writeFile({ fileName: "/Users/andredw/workspace/dintal-document/architecture/80-articles/2026-07-08-以task为核心的人机协同-福田委办汇报.pptx" }).then(f => console.log("WROTE", f));

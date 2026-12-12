from pptx import Presentation
from pptx.dml.color import RGBColor
from pptx.enum.shapes import MSO_AUTO_SHAPE_TYPE
from pptx.enum.text import PP_ALIGN, MSO_ANCHOR
from pptx.util import Inches, Pt


OUT = "/Users/andredw/workspace/dintal-document/architecture/90-articles/2026-06-26-从一线经验到银行知识大脑-v2架构叙事版.pptx"

NAVY = "1E2761"
MID = "1A1A2E"
BLUE = "2B3A7A"
ICE = "CADCFC"
GOLD = "E0A33E"
PAPER = "F4F6FB"
WHITE = "FFFFFF"
INK = "1A1A2E"
MUTED = "5B6478"
LINE = "D9DEEA"
RED = "C0392B"
GREEN = "2E8B57"
TEAL = "028090"
FONT = "微软雅黑"
W, H = 13.333, 7.5


def rgb(c):
    return RGBColor(int(c[:2], 16), int(c[2:4], 16), int(c[4:], 16))


prs = Presentation()
prs.slide_width = Inches(W)
prs.slide_height = Inches(H)
blank = prs.slide_layouts[6]
prs.core_properties.title = "从一线经验，到银行知识大脑 v2"
prs.core_properties.author = "DinTal 架构组"


def bg(s, c):
    s.background.fill.solid()
    s.background.fill.fore_color.rgb = rgb(c)


def text(s, t, x, y, w, h, size=16, color=INK, bold=False, align="left", valign="top", spacing=1.0):
    box = s.shapes.add_textbox(Inches(x), Inches(y), Inches(w), Inches(h))
    tf = box.text_frame
    tf.clear()
    tf.word_wrap = True
    tf.margin_left = Inches(0.03)
    tf.margin_right = Inches(0.03)
    tf.margin_top = Inches(0.02)
    tf.margin_bottom = Inches(0.02)
    tf.vertical_anchor = {"top": MSO_ANCHOR.TOP, "middle": MSO_ANCHOR.MIDDLE, "bottom": MSO_ANCHOR.BOTTOM}[valign]
    p = tf.paragraphs[0]
    p.text = t
    p.font.name = FONT
    p.font.size = Pt(size)
    p.font.bold = bold
    p.font.color.rgb = rgb(color)
    p.line_spacing = spacing
    p.alignment = {"left": PP_ALIGN.LEFT, "center": PP_ALIGN.CENTER, "right": PP_ALIGN.RIGHT}[align]
    return box


def rect(s, x, y, w, h, fill, line=None, radius=False, trans=0):
    st = MSO_AUTO_SHAPE_TYPE.ROUNDED_RECTANGLE if radius else MSO_AUTO_SHAPE_TYPE.RECTANGLE
    shp = s.shapes.add_shape(st, Inches(x), Inches(y), Inches(w), Inches(h))
    shp.fill.solid()
    shp.fill.fore_color.rgb = rgb(fill)
    shp.fill.transparency = trans
    if line:
        shp.line.color.rgb = rgb(line)
        shp.line.width = Pt(1)
    else:
        shp.line.fill.background()
    return shp


def oval(s, x, y, w, h, fill, line=None, trans=0):
    shp = s.shapes.add_shape(MSO_AUTO_SHAPE_TYPE.OVAL, Inches(x), Inches(y), Inches(w), Inches(h))
    shp.fill.solid()
    shp.fill.fore_color.rgb = rgb(fill)
    shp.fill.transparency = trans
    if line:
        shp.line.color.rgb = rgb(line)
    else:
        shp.line.fill.background()
    return shp


def conn(s, x1, y1, x2, y2, color=GOLD, width=2, dash=False):
    shp = s.shapes.add_connector(1, Inches(x1), Inches(y1), Inches(x2), Inches(y2))
    shp.line.color.rgb = rgb(color)
    shp.line.width = Pt(width)
    if dash:
        shp.line.dash_style = 4
    return shp


def footer(s, n, dark=False, act=""):
    c = ICE if dark else MUTED
    text(s, "DinTal · 中信银行知识大脑", 0.55, 7.05, 3.6, 0.22, 8.5, c)
    if act:
        text(s, act, 5.0, 7.05, 3.4, 0.22, 8.5, c, align="center")
    text(s, str(n), 12.25, 7.05, 0.45, 0.22, 8.5, c, align="right")


def title(s, main, sub, n, act=""):
    text(s, main, 0.55, 0.36, 9.7, 0.55, 25, INK, True)
    text(s, sub, 0.58, 0.96, 10.4, 0.28, 10.5, MUTED)
    rect(s, 0.55, 1.28, 12.25, 0.02, GOLD)
    footer(s, n, False, act)


def section(n, num, main, sub, act):
    s = prs.slides.add_slide(blank)
    bg(s, NAVY)
    text(s, num, 0.8, 0.92, 1.4, 0.65, 34, GOLD, True)
    text(s, main, 0.8, 2.05, 9.8, 0.78, 32, WHITE, True)
    text(s, sub, 0.83, 3.0, 8.3, 0.35, 13, ICE)
    rect(s, 0.85, 4.15, 3.2, 0.06, GOLD)
    text(s, act, 0.85, 4.52, 4.2, 0.3, 12, ICE)
    footer(s, n, True)
    return s


def pill(s, t, x, y, w, h, fill=BLUE, color=WHITE, size=11, bold=True):
    rect(s, x, y, w, h, fill, radius=True)
    text(s, t, x + 0.05, y + 0.05, w - 0.1, h - 0.08, size, color, bold, "center", "middle")


def center_box(s, name, sub, x, y, w, h, fill, muted=False):
    rect(s, x, y, w, h, fill if not muted else "EAEEF7", line=LINE, radius=True)
    c = WHITE if fill in [NAVY, BLUE, RED, GREEN, TEAL] and not muted else INK
    sc = ICE if fill in [NAVY, BLUE, RED, GREEN, TEAL] and not muted else MUTED
    text(s, name, x + 0.18, y + 0.16, w - 0.36, 0.26, 14, c, True, "center")
    text(s, sub, x + 0.18, y + 0.55, w - 0.36, 0.26, 9.5, sc, False, "center")


def mini_arch(s, x, y, scale=1.0, focus=None):
    # A small recurring architecture map: personal -> conflict bridge -> four centers -> pipeline.
    w_org, h_org = 2.6 * scale, 2.4 * scale
    rect(s, x, y, w_org, h_org, WHITE, LINE)
    text(s, "四中心", x + 0.1*scale, y + 0.08*scale, w_org - 0.2*scale, 0.2*scale, int(8*scale), NAVY, True, "center")
    centers = [("知", GOLD), ("规", RED), ("验", GREEN), ("冲", TEAL)]
    for i, (t, c) in enumerate(centers):
        cx = x + 0.22*scale + (i % 2) * 1.06*scale
        cy = y + 0.48*scale + (i // 2) * 0.82*scale
        rect(s, cx, cy, 0.86*scale, 0.48*scale, c if focus in [None, "centers"] else "EAEEF7", radius=True)
        text(s, t, cx, cy + 0.12*scale, 0.86*scale, 0.16*scale, int(8*scale), WHITE if focus in [None, "centers"] else MUTED, True, "center")
    pill(s, "个人助理", x + 3.0*scale, y + 0.2*scale, 1.35*scale, 0.42*scale, fill=BLUE if focus == "personal" else "EAEEF7", color=WHITE if focus == "personal" else MUTED, size=int(7.5*scale))
    pill(s, "桥", x + 3.05*scale, y + 1.1*scale, 0.7*scale, 0.42*scale, fill=TEAL if focus == "bridge" else "EAEEF7", color=WHITE if focus == "bridge" else MUTED, size=int(8*scale))
    conn(s, x + 3.72*scale, y + 1.31*scale, x + 2.6*scale, y + 1.31*scale, TEAL if focus == "bridge" else LINE, 1.5)
    rect(s, x, y + 2.75*scale, 4.4*scale, 0.36*scale, GOLD if focus == "pipeline" else "EAEEF7", radius=True)
    text(s, "五步流水线", x, y + 2.82*scale, 4.4*scale, 0.12*scale, int(7.5*scale), INK if focus == "pipeline" else MUTED, True, "center")


def core_architecture(s, focus=None, muted=False):
    # Main visual: personal assistants on left, bridge in middle, four centers on right, pipeline at bottom.
    faded = "EAEEF7"
    active = lambda key, color: color if focus in [None, key] else faded
    active_text = lambda key, color=WHITE: color if focus in [None, key] else MUTED

    # personal side
    rect(s, 0.75, 1.65, 3.0, 3.55, active("personal", WHITE), LINE, radius=True)
    text(s, "个人助理层", 1.0, 1.88, 2.4, 0.3, 17, NAVY if focus in [None, "personal"] else MUTED, True, "center")
    for i, t in enumerate(["客户经理 AI", "拜访笔记", "客户偏好", "成交复盘"]):
        pill(s, t, 1.15, 2.42 + i * 0.54, 2.2, 0.34, fill=BLUE if focus in [None, "personal"] and i == 0 else PAPER, color=WHITE if focus in [None, "personal"] and i == 0 else INK, size=10.5, bold=i == 0)
    text(s, "先利己，零摩擦", 1.1, 4.62, 2.35, 0.25, 11, GREEN if focus in [None, "personal"] else MUTED, True, "center")

    # bridge
    rect(s, 4.45, 2.32, 1.7, 1.6, active("bridge", TEAL), LINE, radius=True)
    text(s, "桥", 4.9, 2.62, 0.8, 0.32, 24, active_text("bridge"), True, "center")
    text(s, "冲突中心\n蒸馏 · 裁决", 4.65, 3.16, 1.28, 0.42, 10.5, active_text("bridge", ICE), False, "center")
    conn(s, 3.75, 3.12, 4.45, 3.12, TEAL if focus in [None, "bridge"] else LINE, 2)
    conn(s, 6.15, 3.12, 6.85, 3.12, TEAL if focus in [None, "bridge"] else LINE, 2)

    # four centers
    rect(s, 6.85, 1.45, 5.75, 3.95, WHITE if focus in [None, "centers"] else faded, LINE, radius=True)
    text(s, "四中心：组织知识治理骨架", 7.1, 1.72, 5.2, 0.3, 16, NAVY if focus in [None, "centers"] else MUTED, True, "center")
    center_box(s, "知识中心", "我知道什么", 7.15, 2.32, 2.2, 0.82, GOLD, focus not in [None, "centers"])
    center_box(s, "规则中心", "我必须怎么做", 10.05, 2.32, 2.2, 0.82, RED, focus not in [None, "centers"])
    center_box(s, "经验中心", "通常怎么做", 7.15, 3.58, 2.2, 0.82, GREEN, focus not in [None, "centers"])
    center_box(s, "冲突中心", "正在变确定", 10.05, 3.58, 2.2, 0.82, TEAL, focus not in [None, "centers"])

    # pipeline
    rect(s, 0.75, 5.85, 11.85, 0.86, active("pipeline", NAVY), LINE, radius=True)
    stages = ["数据", "本体", "图谱", "上下文", "Task 回流"]
    for i, st in enumerate(stages):
        x = 1.05 + i * 2.22
        pill(s, st, x, 6.08, 1.55, 0.34, fill=GOLD if focus in [None, "pipeline"] else WHITE, color=INK if focus in [None, "pipeline"] else MUTED, size=10.2)
        if i < 4:
            conn(s, x + 1.55, 6.25, x + 2.12, 6.25, ICE if focus in [None, "pipeline"] else LINE, 1.5)


# 1 cover
s = prs.slides.add_slide(blank)
bg(s, NAVY)
text(s, "从一线经验，", 0.78, 1.06, 7.2, 0.68, 34, WHITE, True)
text(s, "到银行知识大脑", 0.78, 1.82, 8.5, 0.82, 42, WHITE, True)
text(s, "不是再做一个知识库，而是让 AI 在组织知识、个人经验和治理桥梁中运行。", 0.82, 2.9, 9.4, 0.35, 14.5, ICE)
rect(s, 0.82, 4.18, 2.05, 0.62, "EAEEF7", radius=True)
text(s, "个人助理", 0.82, 4.39, 2.05, 0.18, 12, MUTED, True, "center")
conn(s, 2.87, 4.49, 3.62, 4.49, GOLD, 2)
rect(s, 3.62, 4.18, 1.05, 0.62, TEAL, radius=True)
text(s, "桥", 3.62, 4.39, 1.05, 0.18, 13, WHITE, True, "center")
conn(s, 4.67, 4.49, 5.42, 4.49, GOLD, 2)
rect(s, 5.42, 3.88, 3.15, 1.22, WHITE, line=ICE, radius=True)
text(s, "四中心", 5.42, 4.04, 3.15, 0.18, 11, NAVY, True, "center")
for i, (lab, col) in enumerate([("知", GOLD), ("规", RED), ("验", GREEN), ("冲", TEAL)]):
    rect(s, 5.78 + i * 0.63, 4.42, 0.42, 0.34, col, radius=True)
    text(s, lab, 5.78 + i * 0.63, 4.51, 0.42, 0.12, 8, WHITE, True, "center")
conn(s, 8.57, 4.49, 9.32, 4.49, GOLD, 2)
rect(s, 9.32, 4.18, 2.35, 0.62, GOLD, radius=True)
text(s, "五步流水线", 9.32, 4.39, 2.35, 0.18, 12, INK, True, "center")
text(s, "个人入口 · 治理桥梁 · 组织货架 · 运行流水线", 0.9, 5.63, 7.4, 0.24, 11.5, ICE)
text(s, "面向中信银行中高层汇报", 9.4, 6.68, 2.7, 0.25, 10.5, ICE, align="right")

# 2 mother architecture
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "一张母图：银行知识大脑怎么长出来", "所有章节都围绕这张图放大：组织有货架，个人有入口，中间有桥，底下有流水线。", 2)
core_architecture(s)

# 3 reading guide
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "这不是三块材料，是同一个架构的三次放大", "组织、个人、桥梁不是并列概念，而是一条知识从产生到复利的路径。", 3)
for i, (h, b, f) in enumerate([
    ("组织", "四中心回答：AI 到底该听谁的知识？", "centers"),
    ("个人", "个人助理回答：一线为什么愿意持续留下经验？", "personal"),
    ("桥梁", "冲突中心回答：经验如何上升而不污染组织？", "bridge"),
]):
    x = 0.75 + i * 4.12
    rect(s, x, 1.75, 3.45, 3.9, WHITE, LINE, radius=True)
    mini_arch(s, x + 0.3, 2.05, 0.62, f)
    text(s, h, x + 0.45, 4.35, 2.55, 0.34, 20, NAVY, True, "center")
    text(s, b, x + 0.35, 4.85, 2.75, 0.42, 11.5, MUTED, align="center")

# 4 section org
section(4, "01", "组织：让 AI 先进入银行知识秩序", "不是让模型自由发挥，而是让模型在权威、规则、生效、留痕中工作。", "ZOOM IN — 四中心")

# 5 four centers zoom
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "四中心不是概念图，是银行 AI 的治理货架", "知识、规则、经验、冲突，四类东西分开摆，AI 才知道怎么用。", 5, "ACT 1 · 组织")
core_architecture(s, "centers")
rect(s, 0.75, 5.55, 11.85, 0.42, GOLD)
text(s, "知识负责“知道”，规则负责“约束”，经验负责“会做”，冲突负责“变成共识”。", 1.1, 5.66, 11.1, 0.2, 13, INK, True, "center")

# 6 center details
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "四个中心，回答四个中高层最关心的问题", "管理口径不是技术参数，而是准入、责任、生效和裁决。", 6, "ACT 1 · 组织")
cards = [
    ("知识中心", "这条知识是否权威？\n来源是谁？责任人是谁？", GOLD),
    ("规则中心", "这条规则是否生效？\n适用哪些组织、产品、场景？", RED),
    ("经验中心", "这套打法是否有效？\n在哪类客户、哪类任务成立？", GREEN),
    ("冲突中心", "经验互相打架时，\n谁来裁决，如何签发？", TEAL),
]
for i, (h, b, c) in enumerate(cards):
    x = 0.85 + (i % 2) * 6.1
    y = 1.75 + (i // 2) * 2.05
    rect(s, x, y, 5.35, 1.55, WHITE, LINE, radius=True)
    rect(s, x, y, 0.14, 1.55, c)
    text(s, h, x + 0.42, y + 0.24, 1.6, 0.3, 17, NAVY, True)
    text(s, b, x + 2.25, y + 0.28, 2.65, 0.62, 13, MUTED)
mini_arch(s, 4.55, 5.75, 0.75, "centers")

# 7 rule internalization visual
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "外规内化：红线不能靠模型理解", "银行级 AI 的第一原则：规则必须先签发，再执行，再留痕。", 7, "ACT 1 · 组织")
steps = [("外规", "监管 / 法规", GOLD), ("解读", "专家 / 合规", ICE), ("内规", "控制点 / 流程", RED), ("执行", "AI + 人确认", GREEN), ("审计", "证据 / 版本", NAVY)]
for i, (h, b, c) in enumerate(steps):
    x = 0.75 + i * 2.5
    oval(s, x, 2.0, 1.3, 1.3, c)
    text(s, h, x, 2.34, 1.3, 0.26, 15, WHITE if c in [RED, GREEN, NAVY] else INK, True, "center")
    text(s, b, x - 0.25, 3.5, 1.8, 0.3, 10.2, MUTED, align="center")
    if i < 4:
        conn(s, x + 1.3, 2.65, x + 2.5, 2.65, GOLD, 2)
rect(s, 1.55, 5.25, 10.2, 0.58, NAVY, radius=True)
text(s, "Agent 执行时看的是“当前生效规则”，不是把法规原文直接丢给模型猜。", 1.85, 5.42, 9.6, 0.24, 14, WHITE, True, "center")

# 8 section personal
section(8, "02", "个人：一线入口不是后台，是随身助理", "个人知识先利己、先够用、先零摩擦，组织经验才会持续产生。", "ZOOM IN — 个人助理")

# 9 personal assistant zoom
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "个人助理是知识产生的入口，不是知识库的表单", "客户经理不是来维护系统的，他是在工作中自然留下经验。", 9, "ACT 2 · 个人")
core_architecture(s, "personal")
rect(s, 6.85, 5.55, 5.75, 0.42, GOLD)
text(s, "先让老王自己变强，再让老王的经验有机会变成组织资产。", 7.15, 5.66, 5.15, 0.2, 13, INK, True, "center")

# 10 personal cockpit
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "客户经理看到的是工作台，不是技术栈", "RAG、图谱、规则引擎都应该藏在底下；一线只面对客户和任务。", 10, "ACT 2 · 个人")
rect(s, 0.85, 1.62, 3.0, 4.4, WHITE, LINE, radius=True)
text(s, "输入", 1.1, 1.92, 1.0, 0.28, 16, NAVY, True)
for i, t in enumerate(["拜访笔记", "客户偏好", "聊天摘要", "产品理解", "成交复盘"]):
    pill(s, t, 1.15, 2.45 + i*0.52, 2.0, 0.32, PAPER, INK, 10, False)
rect(s, 5.05, 2.12, 3.25, 2.35, NAVY, radius=True)
text(s, "随身 AI", 5.65, 2.72, 2.0, 0.35, 24, WHITE, True, "center")
text(s, "调个人经验\n过组织红线\n给行动建议", 5.55, 3.32, 2.15, 0.62, 12, ICE, align="center")
rect(s, 9.55, 1.62, 3.0, 4.4, WHITE, LINE, radius=True)
text(s, "输出", 9.8, 1.92, 1.0, 0.28, 16, NAVY, True)
for i, t in enumerate(["拜访策略", "产品提醒", "风险提示", "话术草稿", "跟进计划"]):
    pill(s, t, 9.85, 2.45 + i*0.52, 2.0, 0.32, PAPER, INK, 10, False)
conn(s, 3.85, 3.3, 5.05, 3.3, GOLD, 2)
conn(s, 8.3, 3.3, 9.55, 3.3, GOLD, 2)

# 11 personal flywheel
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "个人知识是“用”出来的，不是“管”出来的", "用得越多，留下越多；留下越多，助理越懂客户。", 11, "ACT 2 · 个人")
cx, cy = 6.65, 3.55
nodes = [("随手记", 4.25, 1.85), ("立即用", 7.85, 1.85), ("更懂客户", 8.15, 4.75), ("更好成交", 4.0, 4.75)]
for h, x, y in nodes:
    oval(s, x, y, 1.35, 1.0, BLUE)
    text(s, h, x, y+0.34, 1.35, 0.22, 12.5, WHITE, True, "center")
conn(s, 5.6, 2.35, 7.85, 2.35, GOLD, 2)
conn(s, 8.52, 2.85, 8.52, 4.75, GOLD, 2)
conn(s, 8.15, 5.25, 5.35, 5.25, GOLD, 2)
conn(s, 4.67, 4.75, 4.67, 2.85, GOLD, 2)
oval(s, 5.75, 2.75, 1.8, 1.2, GOLD)
text(s, "先利己", 5.75, 3.18, 1.8, 0.22, 16, INK, True, "center")
text(s, "不是抽取一线，而是让一线在变强过程中自然沉淀。", 2.5, 6.1, 8.3, 0.32, 16, NAVY, True, "center")

# 12 section bridge
section(12, "03", "桥梁：经验上升，但不能污染组织", "冲突中心不是仓库，是个人经验变成组织共识的提纯管道。", "ZOOM IN — 冲突中心")

# 13 bridge zoom
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "桥不是“汇总”，桥是“裁决”", "个人经验最有价值的信息，往往藏在它们互相打架的地方。", 13, "ACT 3 · 桥梁")
core_architecture(s, "bridge")
rect(s, 0.75, 5.55, 11.85, 0.42, GOLD)
text(s, "冲突不是噪声，是单个人看不全、需要被组织裁决的信号。", 1.1, 5.66, 11.1, 0.2, 13, INK, True, "center")

# 14 conflict distillation
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "从一千个老王，到一条组织共识", "AI 负责发现和定位，人负责裁决和签发，系统负责留痕和生效。", 14, "ACT 3 · 桥梁")
lefts = ["老王：民企客户季末好谈", "老李：国企客户季末别打扰", "老赵：高净值客户怕复杂产品"]
for i, t in enumerate(lefts):
    rect(s, 0.8, 1.75 + i*0.75, 3.7, 0.46, WHITE, LINE, radius=True)
    text(s, t, 1.0, 1.88 + i*0.75, 3.25, 0.15, 10.8, INK, align="center")
rect(s, 5.35, 2.08, 2.2, 1.45, TEAL, radius=True)
text(s, "冲突中心", 5.65, 2.42, 1.6, 0.28, 17, WHITE, True, "center")
text(s, "聚类 · 找冲突 · 补证据", 5.58, 2.95, 1.75, 0.22, 9.8, ICE, align="center")
rect(s, 8.55, 1.85, 3.9, 1.9, WHITE, LINE, radius=True)
text(s, "组织共识", 8.85, 2.18, 3.3, 0.28, 17, NAVY, True, "center")
text(s, "民企大客户季末易松口；\n国企大客户季末宜避让。\n适用场景、证据、责任人明确。", 8.85, 2.72, 3.25, 0.58, 11.5, MUTED, align="center")
for y in [1.98, 2.73, 3.48]:
    conn(s, 4.5, y, 5.35, 2.8, TEAL, 1.6)
conn(s, 7.55, 2.8, 8.55, 2.8, GOLD, 2)
text(s, "这条共识不是任何一个人的原话，而是在冲突中被提纯出来的组织资产。", 2.0, 5.55, 9.25, 0.32, 15, NAVY, True, "center")

# 15 redline layering
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "执行时：红线在底，个人在上", "放大人的经验，但不放松银行的底线。", 15, "ACT 3 · 桥梁")
rect(s, 1.1, 1.65, 11.1, 1.25, WHITE, LINE, radius=True)
text(s, "个人打法层", 1.45, 2.0, 1.8, 0.28, 17, NAVY, True)
text(s, "客户偏好 / 拜访节奏 / 话术策略 / 机会判断", 3.65, 2.04, 7.5, 0.22, 15, MUTED, align="center")
rect(s, 1.1, 3.15, 11.1, 0.15, RED)
text(s, "不可突破", 5.92, 3.26, 1.3, 0.2, 10, RED, True, "center")
rect(s, 1.1, 3.65, 11.1, 1.25, NAVY, LINE, radius=True)
text(s, "组织红线层", 1.45, 4.0, 1.8, 0.28, 17, WHITE, True)
text(s, "合规规则 / 风险匹配 / 适当性 / 反洗钱 / 双录要求", 3.65, 4.04, 7.5, 0.22, 15, ICE, align="center")
text(s, "老王可以有自己的打法，但所有建议必须先过组织红线。", 2.15, 5.85, 9.0, 0.32, 16, NAVY, True, "center")

# 16 pipeline section
section(16, "04", "流水线：让货架里的知识真正跑起来", "四中心回答“有什么”，五步流水线回答“怎么被 AI 使用并回流”。", "ZOOM IN — 五步流水线")

# 17 pipeline zoom
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "五步流水线，把知识从资产变成运行时能力", "数据、本体、图谱、上下文、Task 回流，是知识进入 AI 执行的路径。", 17, "ACT 4 · 流水线")
core_architecture(s, "pipeline")
labels = [("数据", "来源、权限、血统"), ("本体", "对象、关系、口径"), ("图谱", "事实、规则、经验连接"), ("上下文", "按任务组装证据"), ("Task 回流", "执行留痕、经验沉淀")]
for i, (h, b) in enumerate(labels):
    x = 0.85 + i * 2.45
    rect(s, x, 1.78, 1.9, 1.1, WHITE, LINE, radius=True)
    text(s, h, x, 2.02, 1.9, 0.22, 14, NAVY, True, "center")
    text(s, b, x + 0.1, 2.45, 1.7, 0.24, 9.2, MUTED, align="center")
    if i < 4:
        conn(s, x + 1.9, 2.33, x + 2.45, 2.33, GOLD, 2)

# 18 pilot
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "试点不是铺平台，是钉一根能长网的楔子", "建议从财富经营 / 存款到期再配置切入：高频、高价值、有 KPI、有合规边界。", 18, "试点路线")
phases = [("P1 首楔子", "一家分行\n一个财富经营场景"), ("P2 投影", "3-5 家分行\n总行规则当天生效"), ("P3 上升", "经验进冲突中心\n形成组织共识"), ("P4 织网", "流失挽留 / 交叉销售\n对公经营")]
for i, (h, b) in enumerate(phases):
    x = 0.85 + i * 3.05
    rect(s, x, 2.1, 2.48, 1.7, BLUE if i == 0 else WHITE, LINE, radius=True)
    text(s, h, x + 0.18, 2.38, 2.1, 0.24, 14, WHITE if i == 0 else NAVY, True, "center")
    text(s, b, x + 0.18, 2.95, 2.1, 0.42, 10.8, ICE if i == 0 else MUTED, align="center")
    if i < 3:
        conn(s, x + 2.48, 2.95, x + 3.05, 2.95, GOLD, 2)
mini_arch(s, 4.5, 5.0, 0.95, None)
text(s, "每跑一个场景，四中心更准，流水线更顺，组织知识更厚。", 2.15, 6.25, 9.0, 0.28, 15, NAVY, True, "center")

# 19 conclusion
s = prs.slides.add_slide(blank)
bg(s, NAVY)
text(s, "最终要交付的，", 0.85, 0.95, 6.8, 0.46, 26, ICE, True)
text(s, "不是一个 RAG 项目", 0.85, 1.6, 7.0, 0.56, 33, WHITE, True)
text(s, "而是一套会复利的银行知识大脑。", 0.85, 2.35, 8.6, 0.62, 33, WHITE, True)
mini_arch(s, 0.95, 3.78, 1.0, None)
text(s, "让每个客户经理，站在全行经验上工作。", 0.92, 6.42, 7.0, 0.28, 15, ICE)
text(s, "组织守住红线 · 个人贡献经验 · 桥梁生成共识 · 流水线驱动复利", 7.0, 6.42, 5.0, 0.28, 11, ICE, align="right")

prs.save(OUT)
print(OUT)

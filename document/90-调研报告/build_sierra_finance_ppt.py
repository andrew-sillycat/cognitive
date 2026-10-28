from pptx import Presentation
from pptx.util import Inches, Pt
from pptx.enum.shapes import MSO_SHAPE, MSO_CONNECTOR
from pptx.enum.text import PP_ALIGN, MSO_ANCHOR
from pptx.dml.color import RGBColor
from pptx.enum.dml import MSO_LINE_DASH_STYLE
from pathlib import Path


OUT = Path(__file__).with_name("2026-08-25-Sierra金融Agent洞察.pptx")

W, H = 13.333, 7.5
NAVY = "0B1222"
INK = "101827"
BLUE = "2455D6"
CYAN = "48B9D5"
ICE = "E8F0FF"
CREAM = "F7F4EC"
WHITE = "FFFFFF"
MUTED = "687386"
LINE = "CBD3E0"
ORANGE = "F47C48"
RED = "D8515B"
GREEN = "35B77B"
PURPLE = "7659C7"
PALE_BLUE = "EDF2FF"
PALE_ORANGE = "FFF0E9"
PALE_GREEN = "EAF8F1"
PALE_RED = "FFF0F1"

prs = Presentation()
prs.slide_width = Inches(W)
prs.slide_height = Inches(H)
prs.core_properties.title = "Sierra 金融 Agent 洞察"
prs.core_properties.subject = "从金融场景、技术底座到 Context Type 本体"
prs.core_properties.author = "Cognitive"
prs.core_properties.comments = "图形优先的金融 Agent 架构洞察"


def rgb(hex_color):
    return RGBColor.from_string(hex_color)


def shape(slide, kind, x, y, w, h, fill=WHITE, line=LINE, radius=False, transparency=0):
    sh = slide.shapes.add_shape(kind, Inches(x), Inches(y), Inches(w), Inches(h))
    if fill is None:
        sh.fill.background()
    else:
        sh.fill.solid()
        sh.fill.fore_color.rgb = rgb(fill)
        if transparency:
            sh.fill.transparency = transparency
    if line is None:
        sh.line.fill.background()
    else:
        sh.line.color.rgb = rgb(line)
        sh.line.width = Pt(0.8)
    return sh


def rect(slide, x, y, w, h, fill=WHITE, line=LINE, transparency=0):
    return shape(slide, MSO_SHAPE.RECTANGLE, x, y, w, h, fill, line, transparency=transparency)


def round_rect(slide, x, y, w, h, fill=WHITE, line=LINE, transparency=0):
    return shape(slide, MSO_SHAPE.ROUNDED_RECTANGLE, x, y, w, h, fill, line, transparency=transparency)


def circle(slide, x, y, d, fill=WHITE, line=LINE, transparency=0):
    return shape(slide, MSO_SHAPE.OVAL, x, y, d, d, fill, line, transparency=transparency)


def line(slide, x1, y1, x2, y2, color=LINE, width=1.2, dash=None, arrow=False):
    ln = slide.shapes.add_connector(MSO_CONNECTOR.STRAIGHT, Inches(x1), Inches(y1), Inches(x2), Inches(y2))
    ln.line.color.rgb = rgb(color)
    ln.line.width = Pt(width)
    if dash:
        ln.line.dash_style = MSO_LINE_DASH_STYLE.DASH if dash == "dash" else dash
    if arrow:
        ln.line.end_arrowhead = True
    return ln


def add_text(slide, text, x, y, w, h, size=18, color=INK, bold=False, font="PingFang SC", align="left", valign="top", margin=0, italic=False):
    tb = slide.shapes.add_textbox(Inches(x), Inches(y), Inches(w), Inches(h))
    tf = tb.text_frame
    tf.clear()
    tf.margin_left = Inches(margin)
    tf.margin_right = Inches(margin)
    tf.margin_top = Inches(margin)
    tf.margin_bottom = Inches(margin)
    tf.vertical_anchor = {"top": MSO_ANCHOR.TOP, "middle": MSO_ANCHOR.MIDDLE, "bottom": MSO_ANCHOR.BOTTOM}[valign]
    p = tf.paragraphs[0]
    p.alignment = {"left": PP_ALIGN.LEFT, "center": PP_ALIGN.CENTER, "right": PP_ALIGN.RIGHT}[align]
    p.space_after = Pt(0)
    p.space_before = Pt(0)
    run = p.add_run()
    run.text = text
    run.font.name = font
    run.font.size = Pt(size)
    run.font.bold = bold
    run.font.italic = italic
    run.font.color.rgb = rgb(color)
    return tb


def label(slide, text, x, y, w, color=BLUE, dark=False):
    add_text(slide, text.upper(), x, y, w, 0.22, size=8.5, color=color if not dark else CYAN, bold=True, font="Aptos", margin=0)


def pill(slide, text, x, y, w, fill=ICE, color=BLUE, h=0.28, size=9):
    round_rect(slide, x, y, w, h, fill=fill, line=fill)
    add_text(slide, text, x, y + 0.01, w, h - 0.01, size=size, color=color, bold=True, align="center", valign="middle")


def card(slide, x, y, w, h, title, body="", fill=WHITE, line_color=LINE, title_color=INK, body_color=MUTED, title_size=14, body_size=10.5, accent=None):
    round_rect(slide, x, y, w, h, fill=fill, line=line_color)
    if accent:
        rect(slide, x, y, 0.07, h, fill=accent, line=accent)
    add_text(slide, title, x + 0.18, y + 0.16, w - 0.28, 0.34, size=title_size, color=title_color, bold=True)
    if body:
        add_text(slide, body, x + 0.18, y + 0.59, w - 0.31, h - 0.68, size=body_size, color=body_color)


def metric(slide, value, caption, x, y, w, color=BLUE, dark=False, size=28):
    add_text(slide, value, x, y, w, 0.48, size=size, color=color if not dark else WHITE, bold=True, font="Aptos Display")
    add_text(slide, caption, x, y + 0.55, w, 0.28, size=9.5, color=MUTED if not dark else ICE)


def footer(slide, page, chapter, dark=False):
    color = "8EA0BC" if dark else "7C8798"
    line(slide, 0.55, 7.11, 12.78, 7.11, "33445E" if dark else LINE, 0.6)
    add_text(slide, f"COGNITIVE / SIERRA FINANCIAL AGENT INSIGHT", 0.55, 7.18, 4.7, 0.16, size=7, color=color, font="Aptos")
    add_text(slide, f"{chapter}  ·  {page:02d}", 11.0, 7.18, 1.78, 0.16, size=7, color=color, font="Aptos", align="right")


def base_slide(kicker, title, page, chapter, dark=False, subtitle=None):
    slide = prs.slides.add_slide(prs.slide_layouts[6])
    slide.background.fill.solid()
    slide.background.fill.fore_color.rgb = rgb(NAVY if dark else CREAM)
    label(slide, kicker, 0.55, 0.28, 5.8, dark=dark)
    add_text(slide, title, 0.55, 0.58, 10.7, 0.65, size=26, color=WHITE if dark else INK, bold=True, font="PingFang SC")
    if subtitle:
        add_text(slide, subtitle, 0.57, 1.25, 11.7, 0.32, size=10.5, color=ICE if dark else MUTED)
    footer(slide, page, chapter, dark=dark)
    return slide


def chapter_band(slide, text, x=0.55, y=6.62, w=4.1, dark=False):
    rect(slide, x, y, w, 0.06, fill=CYAN if dark else BLUE, line=CYAN if dark else BLUE)
    add_text(slide, text, x, y + 0.12, w, 0.2, size=8.5, color=ICE if dark else BLUE, bold=True, font="Aptos")


def arrow(slide, x, y, w, h=0.22, fill=BLUE, text=None, text_color=WHITE):
    sh = shape(slide, MSO_SHAPE.RIGHT_ARROW, x, y, w, h, fill=fill, line=fill)
    if text:
        add_text(slide, text, x + 0.06, y + 0.01, w - 0.12, h - 0.02, size=9, color=text_color, bold=True, align="center", valign="middle")
    return sh


def dot(slide, x, y, color=BLUE, d=0.1):
    return circle(slide, x, y, d, fill=color, line=color)


def source_note(slide, text, dark=False):
    add_text(slide, text, 0.58, 6.77, 11.8, 0.22, size=7.2, color="8EA0BC" if dark else "7C8798", italic=True)


def draw_orbit(slide, cx, cy, radius, labels, colors):
    for i, txt in enumerate(labels):
        import math
        a = math.radians(-90 + i * 360 / len(labels))
        x = cx + math.cos(a) * radius
        y = cy + math.sin(a) * radius
        circle(slide, x - 0.32, y - 0.32, 0.64, fill=colors[i % len(colors)], line=colors[i % len(colors)])
        add_text(slide, txt, x - 0.5, y - 0.09, 1.0, 0.2, size=8.5, color=WHITE, bold=True, align="center", valign="middle")
        line(slide, cx, cy, x, y, colors[i % len(colors)], 0.8)


def add_sparkline(slide, x, y, w, h, vals, color=BLUE, dark=False):
    maxv, minv = max(vals), min(vals)
    pts = []
    for i, v in enumerate(vals):
        px = x + i * w / (len(vals) - 1)
        py = y + h - (v - minv) / max(1, maxv - minv) * h
        pts.append((px, py))
    for (x1, y1), (x2, y2) in zip(pts, pts[1:]):
        line(slide, x1, y1, x2, y2, color, 2.2)
    for px, py in pts:
        circle(slide, px - 0.045, py - 0.045, 0.09, fill=color, line=color)


# P1
slide = prs.slides.add_slide(prs.slide_layouts[6])
slide.background.fill.solid(); slide.background.fill.fore_color.rgb = rgb(NAVY)
label(slide, "SIERRA / FINANCIAL AGENT INSIGHT", 0.62, 0.42, 5.8, dark=True)
add_text(slide, "当 AI Agent\n开始替你管钱", 0.62, 1.08, 7.1, 1.75, size=37, color=WHITE, bold=True)
add_text(slide, "金融不是 Sierra 的一个垂直行业。\n它是 take action 能否成立的压力测试。", 0.66, 3.2, 5.8, 0.72, size=15, color=ICE)
pill(slide, "读懂客户", 0.66, 4.25, 1.2, fill="193052", color=CYAN)
pill(slide, "做出决定", 1.98, 4.25, 1.2, fill="193052", color=CYAN)
pill(slide, "改变状态", 3.30, 4.25, 1.2, fill=ORANGE, color=WHITE)
circle(slide, 8.25, 1.05, 3.55, fill="15223D", line=CYAN)
circle(slide, 8.84, 1.64, 2.37, fill=NAVY, line="6C83B4")
add_text(slide, "$", 9.47, 2.11, 1.1, 1.0, size=62, color=ORANGE, bold=True, font="Aptos Display", align="center", valign="middle")
for a in [(8.0, 1.46, CYAN), (11.12, 2.48, GREEN), (8.13, 4.65, ORANGE), (11.16, 4.28, PURPLE)]:
    circle(slide, a[0], a[1], 0.34, fill=a[2], line=a[2])
    line(slide, 10.02, 3.03, a[0] + 0.17, a[1] + 0.17, a[2], 0.8, dash="dash")
add_text(slide, "客户状态", 8.38, 5.35, 1.5, 0.25, size=10, color=ICE, bold=True, align="center")
add_text(slide, "权限边界", 10.35, 5.35, 1.5, 0.25, size=10, color=ICE, bold=True, align="center")
footer(slide, 1, "OPENING", dark=True)

# P2
slide = base_slide("01 / OPENING", "金融是 take action 的终极试金石", 2, "OPENING", dark=False, subtitle="同一个 Agent，在零售里主要读信息；在金融里必须写入状态。")
card(slide, 0.65, 1.85, 5.65, 3.85, "零售 Agent", "回答订单在哪 · 解释政策 · 推荐商品", fill=WHITE, line_color=LINE, accent=BLUE)
card(slide, 7.02, 1.85, 5.65, 3.85, "金融 Agent", "冻结账户 · 提交贷款 · 处理争议 · 收取支付", fill=WHITE, line_color=LINE, accent=ORANGE)
for x, txt, col in [(1.0, "读", BLUE), (2.0, "查", CYAN), (3.0, "说", PURPLE)]:
    circle(slide, x, 3.0, 0.72, fill=col, line=col); add_text(slide, txt, x, 3.16, 0.72, 0.2, size=18, color=WHITE, bold=True, align="center")
for x, txt, col in [(7.38, "验", ORANGE), (8.38, "判", RED), (9.38, "写", BLUE), (10.38, "审", PURPLE), (11.38, "回读", GREEN)]:
    circle(slide, x, 2.94, 0.72, fill=col, line=col); add_text(slide, txt, x-0.06, 3.15, 0.84, 0.2, size=13 if txt=="回读" else 18, color=WHITE, bold=True, align="center")
for i, (txt, col) in enumerate([("钱", ORANGE), ("合规", RED), ("信任", BLUE)]):
    pill(slide, txt, 7.37 + i * 1.23, 4.46, 1.05, fill=PALE_ORANGE if col==ORANGE else (PALE_RED if col==RED else PALE_BLUE), color=col)
add_text(slide, "写操作的错误代价", 7.37, 5.05, 3.9, 0.25, size=10.5, color=MUTED, bold=True)
add_text(slide, "不是回答错了，而是企业状态错了。", 7.37, 5.42, 4.7, 0.3, size=14, color=ORANGE, bold=True)
chapter_band(slide, "立题：金融把模型的不确定性变成系统的确定性问题")

# P3
slide = base_slide("01 / OPENING", "金融客户已经把 Agent 放进高价值流程", 3, "OPENING", dark=True, subtitle="公开案例与用户材料显示：Sierra 不只接客服，还进入贷款、支付、账户和留存。")
draw_orbit(slide, 6.6, 3.58, 2.08, ["SoFi", "Ramp", "Brex", "Chime", "Rocket", "Fintech"], [BLUE, CYAN, ORANGE, PURPLE, GREEN, RED])
circle(slide, 5.58, 2.56, 2.05, fill="15223D", line=CYAN)
add_text(slide, "金融\nAgent", 5.87, 3.02, 1.47, 0.58, size=22, color=WHITE, bold=True, align="center", valign="middle")
metric(slide, "+33", "NPS / SoFi 用户材料", 0.9, 1.85, 1.8, color=CYAN, dark=True, size=25)
metric(slide, "4×", "lead-to-app / Rocket Mortgage", 0.9, 3.1, 2.5, color=ORANGE, dark=True, size=25)
metric(slide, "90%", "解决率 / Ramp 材料", 9.2, 1.85, 2.4, color=GREEN, dark=True, size=25)
metric(slide, "6 个月", "Brex 上线周期", 9.2, 3.1, 2.4, color=BLUE, dark=True, size=25)
add_text(slide, "这些数字不是结论，是追问的起点：\n为什么金融客户愿意把写操作交给 Agent？", 3.15, 5.85, 7.1, 0.52, size=13, color=ICE, align="center")
source_note(slide, "数据口径：用户提供的洞察材料；部分案例指标为客户/第三方公开叙述，非 Sierra 统一审计口径。", dark=True)

# P4
slide = base_slide("02 / COMMERCIAL PARADIGM", "79× ARR 不是估值炫技，是市场对平台角色的预期", 4, "COMMERCIAL", dark=False, subtitle="第三方估计值只作为战略信号：市场定价的不是客服席位，而是企业级 Agent 基础设施。")
add_text(slide, "$15.8B", 0.75, 1.72, 4.2, 0.9, size=48, color=BLUE, bold=True, font="Aptos Display")
add_text(slide, "估值 / 第三方估计", 0.8, 2.62, 3.0, 0.3, size=11, color=MUTED)
add_text(slide, "79×", 0.75, 3.5, 3.4, 0.9, size=52, color=ORANGE, bold=True, font="Aptos Display")
add_text(slide, "ARR 倍数 / 非官方披露", 0.8, 4.4, 3.0, 0.3, size=11, color=MUTED)
round_rect(slide, 5.0, 1.65, 7.5, 3.95, fill=WHITE, line=LINE)
add_text(slide, "三重引擎", 5.38, 1.95, 2.2, 0.3, size=17, color=INK, bold=True)
engines = [("创始人网络", "进入金融 CIO / CEO 议程", BLUE, 3.2), ("AI 叙事", "从客服软件到结果平台", PURPLE, 2.45), ("资本锁定", "高 ARPU + 长合同周期", ORANGE, 1.9)]
for i, (t, b, col, width) in enumerate(engines):
    yy = 2.62 + i * 0.78
    add_text(slide, t, 5.4, yy, 1.65, 0.25, size=11, color=INK, bold=True)
    round_rect(slide, 7.2, yy - 0.02, width, 0.28, fill=col, line=col)
    add_text(slide, b, 7.25, yy + 0.33, 4.7, 0.2, size=9.5, color=MUTED)
add_text(slide, "金融体现", 5.38, 5.05, 1.2, 0.2, size=10, color=ORANGE, bold=True)
add_text(slide, "高价值写操作能支撑更高收入，但也把合规和归因成本一起推高。", 6.28, 5.05, 5.65, 0.35, size=11.5, color=INK, bold=True)
source_note(slide, "数据口径：第三方估计 / 用户材料，不等同于 Sierra 官方财务披露。")

# P5
slide = base_slide("02 / COMMERCIAL PARADIGM", "金融战场的三重约束：大厂、合规、归因", 5, "COMMERCIAL", dark=True, subtitle="金融不是普通客服市场的放大版，进入门槛和失败代价都更高。")
circle(slide, 5.57, 2.12, 2.22, fill="172747", line=CYAN)
add_text(slide, "Sierra\n金融战场", 5.85, 2.7, 1.65, 0.5, size=20, color=WHITE, bold=True, align="center")
for x, y, title, body, col in [(1.0, 1.65, "大厂渠道", "银行已有 Salesforce / Microsoft / Zendesk\n切换成本高", RED), (9.4, 1.65, "合规认证", "PCI / HIPAA / FedRAMP\n把开源威胁压低", ORANGE), (1.0, 4.35, "结果归因", "贷款是否成功解决？\n比退货完成更难计量", PURPLE), (9.4, 4.35, "数据封闭", "金融机构不愿共享数据\n平台层难以横向复制", BLUE)]:
    card(slide, x, y, 2.95, 1.45, title, body, fill="18233A", line_color="33445E", title_color=WHITE, body_color=ICE, accent=col)
    line(slide, 3.95 if x < 5 else 8.62, 2.37 if y < 3 else 5.05, 5.57 if x < 5 else 7.78, 3.2 if y < 3 else 4.18, col, 1.2, arrow=True)
add_text(slide, "金融里的 Outcome 定价，必须同时证明：\n动作发生了 · 结果归属于 Agent · 风险没有被转嫁给客户", 3.45, 5.95, 6.55, 0.55, size=12.5, color=ICE, align="center")

# P6
slide = base_slide("02 / COMMERCIAL PARADIGM", "金融价值不靠“会聊天”，靠四种驱动叠加", 6, "COMMERCIAL", dark=False, subtitle="金融场景里，产品驱动的权重应高于通用 AI 平台：合规与系统集成才是真正的进入壁垒。")
quadrants = [(0.72, 1.75, "资本驱动", "认证 + 头部背书", BLUE), (6.83, 1.75, "产品驱动", "PCI 写入 + 核心银行集成", ORANGE), (0.72, 4.08, "平台驱动", "跨系统上下文与长周期", PURPLE), (6.83, 4.08, "生态驱动", "金融数据封闭，权重较低", GREEN)]
for x, y, t, b, col in quadrants:
    round_rect(slide, x, y, 5.72, 1.72, fill=WHITE, line=LINE)
    circle(slide, x + 0.28, y + 0.34, 0.72, fill=col, line=col)
    add_text(slide, t, x + 1.2, y + 0.32, 2.1, 0.32, size=17, color=INK, bold=True)
    add_text(slide, b, x + 1.2, y + 0.82, 3.8, 0.3, size=12, color=MUTED)
    add_text(slide, "金融权重", x + 4.2, y + 0.3, 1.1, 0.2, size=8.5, color=col, bold=True, align="right")
    barw = {"资本驱动":1.6,"产品驱动":2.8,"平台驱动":2.0,"生态驱动":0.7}[t]
    round_rect(slide, x + 4.2, y + 0.72, barw, 0.18, fill=col, line=col)
    line(slide, x + 4.2 + barw, y + 0.81, x + 5.05, y + 0.81, LINE, 0.8)
add_text(slide, "结论：金融的价值驱动，不是四项平均分配。\n产品驱动必须承担更多解释。", 2.55, 6.18, 8.3, 0.42, size=13, color=BLUE, bold=True, align="center")

# P7
slide = base_slide("03 / FINANCIAL USE CASES", "六层能力栈：从账户操作到收入增长", 7, "USE CASES", dark=True, subtitle="越往下量越大，越往上单客价值越高；每层都增加系统集成和合规深度。")
layers = [("06  留存营销", "信号识别 → 个性化 offer → 收入", ORANGE, 10.3), ("05  PCI 支付", "token → 授权 → 交易回读", RED, 8.8), ("04  贷款申请", "对话 → 银行数据 → 数天跟踪", PURPLE, 7.35), ("03  争议欺诈", "证据 → 风控 → 调查 → 审计", BLUE, 5.9), ("02  KYC 验证", "身份 → 风险 → 人工升级", CYAN, 4.45), ("01  账户操作", "查账单 → 改资料 → 冻结/解冻", GREEN, 3.0)]
for i, (t, b, col, ww) in enumerate(layers):
    yy = 1.63 + i * 0.77
    round_rect(slide, 6.65 - (6-i)*0.18, yy, ww, 0.5, fill=col, line=col)
    add_text(slide, t, 6.9 - (6-i)*0.18, yy + 0.1, 1.65, 0.2, size=12, color=WHITE, bold=True)
    add_text(slide, b, 8.62 - (6-i)*0.18, yy + 0.12, ww - 2.1, 0.18, size=9.5, color=WHITE)
add_text(slide, "复杂度 ↑", 1.0, 1.62, 1.1, 0.2, size=9, color=ORANGE, bold=True)
line(slide, 1.55, 2.2, 1.55, 5.7, ORANGE, 2.1, arrow=True)
add_text(slide, "基础量 ↑", 1.0, 5.9, 1.1, 0.2, size=9, color=GREEN, bold=True)
line(slide, 1.55, 5.65, 1.55, 2.25, GREEN, 2.1, arrow=True)
add_text(slide, "底层解决成本与合规\n上层解决收入与关系", 2.55, 3.0, 2.8, 0.72, size=20, color=WHITE, bold=True)
add_text(slide, "Sierra 的平台价值不是某一层能力，而是六层能力能在同一个客户目标中连续协作。", 2.55, 4.25, 3.4, 0.72, size=12, color=ICE)

# P8
slide = base_slide("03 / FINANCIAL USE CASES", "账户操作是入口，KYC 是每个写动作的门", 8, "USE CASES", dark=False, subtitle="金融 Agent 的第一件事不是执行，而是确认“谁、能做什么、在什么条件下做”。")
steps = [("身份", "客户是谁", BLUE), ("状态", "账户现在怎样", CYAN), ("资格", "这项操作能否做", ORANGE), ("写入", "改变系统状态", RED), ("回读", "结果是否发生", GREEN)]
for i, (t, b, col) in enumerate(steps):
    x = 0.8 + i * 2.45
    circle(slide, x, 2.3, 1.05, fill=col, line=col)
    add_text(slide, str(i+1), x, 2.57, 1.05, 0.25, size=20, color=WHITE, bold=True, align="center")
    add_text(slide, t, x - 0.22, 3.55, 1.5, 0.25, size=15, color=INK, bold=True, align="center")
    add_text(slide, b, x - 0.45, 3.92, 1.95, 0.25, size=10.5, color=MUTED, align="center")
    if i < len(steps)-1:
        arrow(slide, x + 1.08, 2.72, 1.15, 0.18, fill=LINE)
round_rect(slide, 1.02, 5.1, 11.05, 0.62, fill=PALE_ORANGE, line=PALE_ORANGE)
add_text(slide, "KYC 不是单独的功能，而是所有高风险 Action 的共同前置条件。", 1.25, 5.28, 10.6, 0.22, size=15, color=ORANGE, bold=True, align="center")
source_note(slide, "架构抽象：由金融 Agent 场景与 Sierra 的 Goals / Guardrails / Action 能力推导。")

# P9
slide = base_slide("03 / FINANCIAL USE CASES", "争议处理不是退货流程，是证据编排", 9, "USE CASES", dark=True, subtitle="金融争议的难点，不是理解客户情绪，而是跨系统拼出可审计的证据链。")
systems = [("客户", "对话 / 申诉", BLUE), ("交易", "卡片 / 账单", CYAN), ("风控", "风险信号", ORANGE), ("商户", "交付证据", PURPLE), ("规则", "时效 / 责任", RED)]
for i, (t, b, col) in enumerate(systems):
    x = 0.7 + i*2.48
    card(slide, x, 2.0, 1.9, 1.22, t, b, fill="16243D", line_color="33445E", title_color=WHITE, body_color=ICE, accent=col)
    if i < len(systems)-1:
        line(slide, x+1.9, 2.62, x+2.35, 2.62, col, 1.7, arrow=True)
round_rect(slide, 2.0, 4.15, 9.3, 1.1, fill="172747", line=CYAN)
add_text(slide, "调查结论", 2.35, 4.37, 1.35, 0.25, size=15, color=CYAN, bold=True)
add_text(slide, "事实完整 → 责任可判 → Action 可执行 → 每一步留下审计轨迹", 3.9, 4.36, 6.8, 0.25, size=14, color=WHITE, bold=True)
add_text(slide, "对话只负责收集入口；证据链才负责决定结果。", 3.05, 5.7, 7.2, 0.3, size=15, color=ORANGE, bold=True, align="center")

# P10
slide = base_slide("03 / FINANCIAL USE CASES", "贷款申请把 Agent 变成长期工作者", 10, "USE CASES", dark=False, subtitle="对话只是起点，真正的产品价值在于数天后仍然记得目标、状态和下一步。")
line(slide, 1.1, 3.3, 12.2, 3.3, LINE, 2.0)
timeline = [(1.15, "Day 0", "对话触发", "目标创建", BLUE), (3.45, "+5m", "Plaid 连接", "银行数据", CYAN), (5.75, "Day 1", "材料补齐", "条件解锁", PURPLE), (8.05, "Day 2", "风控审核", "规则门", ORANGE), (10.35, "Day 3", "提交申请", "Outcome", GREEN)]
for x, when, top, bottom, col in timeline:
    circle(slide, x, 2.94, 0.72, fill=col, line=col)
    add_text(slide, "●", x, 3.12, 0.72, 0.15, size=11, color=WHITE, align="center")
    add_text(slide, when, x - 0.25, 2.25, 1.2, 0.2, size=10, color=col, bold=True, align="center")
    add_text(slide, top, x - 0.5, 4.02, 1.72, 0.25, size=13, color=INK, bold=True, align="center")
    add_text(slide, bottom, x - 0.65, 4.45, 2.0, 0.25, size=10, color=MUTED, align="center")
add_text(slide, "目标状态", 0.85, 5.65, 1.1, 0.22, size=9, color=BLUE, bold=True)
for i, t in enumerate(["申请人", "已授权数据", "材料清单", "审核状态", "下一次唤醒"]):
    pill(slide, t, 2.0 + i*1.75, 5.58, 1.45, fill=PALE_BLUE if i<3 else (PALE_ORANGE if i==3 else PALE_GREEN), color=BLUE if i<3 else (ORANGE if i==3 else GREEN), h=0.35, size=9)
source_note(slide, "案例逻辑：用户材料中的“对话内银行数据 + Horizon 数天跟踪”抽象为目标状态链。")

# P11
slide = base_slide("03 / FINANCIAL USE CASES", "PCI 支付把“聊天”推到“交易”", 11, "USE CASES", dark=True, subtitle="交易层的关键不是模型会不会说，而是敏感数据、授权和结果回读是否被隔离。")
round_rect(slide, 0.8, 1.9, 2.3, 3.2, fill="16243D", line="33445E")
add_text(slide, "客户对话", 1.1, 2.25, 1.7, 0.3, size=18, color=WHITE, bold=True, align="center")
add_text(slide, "“帮我支付本期账单”", 1.05, 3.0, 1.8, 0.55, size=13, color=ICE, align="center", valign="middle")
arrow(slide, 3.3, 3.1, 1.25, 0.28, fill=CYAN, text="令牌化")
round_rect(slide, 4.95, 1.75, 3.1, 3.5, fill="172747", line=CYAN)
add_text(slide, "安全支付边界", 5.35, 2.05, 2.3, 0.3, size=18, color=CYAN, bold=True, align="center")
for i, (t, col) in enumerate([("Token", BLUE), ("Policy", ORANGE), ("3DS / MFA", PURPLE), ("Audit", GREEN)]):
    pill(slide, t, 5.6, 2.68 + i*0.48, 1.8, fill=col, color=WHITE, h=0.3, size=10)
arrow(slide, 8.35, 3.1, 1.25, 0.28, fill=ORANGE, text="授权")
round_rect(slide, 10.0, 1.9, 2.3, 3.2, fill="16243D", line="33445E")
add_text(slide, "支付系统", 10.3, 2.25, 1.7, 0.3, size=18, color=WHITE, bold=True, align="center")
add_text(slide, "成功 / 失败\n回读真实状态", 10.3, 3.0, 1.7, 0.65, size=13, color=ICE, align="center", valign="middle")
add_text(slide, "Agent 不接触完整卡号；交易结果必须回到业务状态。", 2.2, 5.75, 8.9, 0.3, size=15, color=ORANGE, bold=True, align="center")

# P12
slide = base_slide("03 / FINANCIAL USE CASES", "留存营销让 Agent 从成本中心变成收入中心", 12, "USE CASES", dark=False, subtitle="ADP 的价值不只在回答当前问题，还在于识别客户状态变化并选择下一步。")
circle(slide, 6.1, 2.35, 1.6, fill=BLUE, line=BLUE)
add_text(slide, "客户\n状态", 6.35, 2.7, 1.1, 0.5, size=20, color=WHITE, bold=True, align="center")
signals = [(1.0, 1.8, "账单上涨", ORANGE), (1.0, 4.45, "连续拒绝优惠", RED), (10.15, 1.8, "暂停询问", PURPLE), (10.15, 4.45, "活跃设备下降", CYAN)]
for x, y, t, col in signals:
    card(slide, x, y, 2.1, 0.95, t, "新信号", fill=WHITE, line_color=LINE, title_color=INK, body_color=col, accent=col, title_size=12, body_size=9)
    line(slide, x + (2.1 if x < 5 else 0), y + 0.48, 6.1 if x < 5 else 7.7, 3.15, col, 1.3, arrow=True)
round_rect(slide, 4.55, 4.85, 4.35, 0.95, fill=PALE_GREEN, line=PALE_GREEN)
add_text(slide, "Next-best-action", 4.8, 5.05, 1.65, 0.25, size=13, color=GREEN, bold=True)
add_text(slide, "重新激活服务，而不是继续降价", 6.48, 5.05, 2.1, 0.25, size=11, color=INK, bold=True)
add_text(slide, "多信号 → 一个含义 → 一个可验证行动", 3.2, 6.22, 6.8, 0.25, size=14, color=BLUE, bold=True, align="center")

# P13
slide = base_slide("04 / TECHNICAL FOUNDATION", "六类系统集成，决定 Agent 能否真的写入", 13, "FOUNDATION", dark=True, subtitle="接口数量不是壁垒；读写深度、权限边界、审计和失败补偿才是。")
circle(slide, 5.25, 2.2, 2.85, fill="172747", line=CYAN)
add_text(slide, "Sierra\nAgent", 5.76, 3.12, 1.85, 0.6, size=22, color=WHITE, bold=True, align="center")
nodes = [(1.05, 1.55, "核心银行", BLUE), (1.05, 4.5, "支付", RED), (9.55, 1.55, "贷款", PURPLE), (9.55, 4.5, "风控", ORANGE), (4.0, 5.55, "CRM", CYAN), (7.2, 5.55, "Plaid", GREEN)]
for x, y, t, col in nodes:
    round_rect(slide, x, y, 1.95, 0.72, fill="16243D", line=col)
    add_text(slide, t, x, y+0.22, 1.95, 0.2, size=12, color=WHITE, bold=True, align="center")
    line(slide, x + 0.98, y + 0.36, 6.67, 3.63, col, 1.05, arrow=True)
for x, y, t, col in [(2.4, 2.4, "READ", CYAN), (9.0, 2.4, "WRITE", ORANGE), (2.55, 5.05, "READ", CYAN), (8.9, 5.05, "WRITE", ORANGE)]:
    pill(slide, t, x, y, 0.8, fill=col, color=WHITE, h=0.25, size=8)
add_text(slide, "可写集成的共同底座：身份验证 · 资格门 · 幂等 · 审计 · 结果回读", 2.05, 6.28, 9.35, 0.23, size=12, color=ICE, bold=True, align="center")

# P14
slide = base_slide("04 / TECHNICAL FOUNDATION", "Plaid 把金融数据搬进对话，减少一次离场", 14, "FOUNDATION", dark=False, subtitle="集成的价值不是“接上一个 API”，而是把用户从高摩擦流程里留在目标路径中。")
add_text(slide, "传统路径", 0.75, 1.72, 1.8, 0.3, size=16, color=RED, bold=True)
steps = [(1.0, "下载账单", RED), (3.05, "上传文件", ORANGE), (5.1, "等待审核", PURPLE), (7.15, "补材料", RED), (9.2, "重新等待", ORANGE)]
for i, (x, t, col) in enumerate(steps):
    round_rect(slide, x, 2.2, 1.55, 0.62, fill=PALE_RED if i%2==0 else PALE_ORANGE, line=col)
    add_text(slide, t, x, 2.4, 1.55, 0.18, size=10.5, color=col, bold=True, align="center")
    if i < len(steps)-1: arrow(slide, x+1.63, 2.4, 0.32, 0.14, fill=LINE)
add_text(slide, "Sierra + Plaid", 0.75, 3.55, 2.3, 0.3, size=16, color=GREEN, bold=True)
steps2 = [(1.0, "对话触发", GREEN), (3.15, "实时授权", CYAN), (5.3, "银行数据", BLUE), (7.45, "即时判断", PURPLE), (9.6, "继续申请", ORANGE)]
for i, (x, t, col) in enumerate(steps2):
    round_rect(slide, x, 4.03, 1.55, 0.62, fill=PALE_GREEN if i%2==0 else PALE_BLUE, line=col)
    add_text(slide, t, x, 4.23, 1.55, 0.18, size=10.5, color=col, bold=True, align="center")
    if i < len(steps2)-1: arrow(slide, x+1.63, 4.23, 0.32, 0.14, fill=LINE)
round_rect(slide, 1.2, 5.6, 10.8, 0.62, fill=PALE_BLUE, line=PALE_BLUE)
add_text(slide, "集成深度的业务价值 = 少一次离场 + 多一次完成目标的机会", 1.42, 5.78, 10.4, 0.22, size=14, color=BLUE, bold=True, align="center")

# P15
slide = base_slide("04 / TECHNICAL FOUNDATION", "合规不是认证清单，是运行时的纵深防御", 15, "FOUNDATION", dark=True, subtitle="金融 Agent 的安全边界必须从数据、模型、工具、身份和审计同时收紧。")
circle(slide, 4.25, 1.7, 3.6, fill="172747", line=CYAN)
circle(slide, 4.82, 2.27, 2.46, fill="1D2F52", line=BLUE)
circle(slide, 5.4, 2.85, 1.3, fill=ORANGE, line=ORANGE)
add_text(slide, "ACTION", 5.4, 3.29, 1.3, 0.2, size=12, color=WHITE, bold=True, align="center")
layers_sec = [("数据层", "PII 掩码 / 零日保留", CYAN), ("模型层", "模型路由 / Supervisor", BLUE), ("工具层", "MCP / API / 限流", PURPLE), ("身份层", "RBAC / MFA / 审批", ORANGE), ("证据层", "审计日志 / 回放", GREEN)]
for i, (t, b, col) in enumerate(layers_sec):
    y = 1.62 + i*0.88
    card(slide, 8.25, y, 3.95, 0.66, t, b, fill="16243D", line_color="33445E", title_color=WHITE, body_color=ICE, accent=col, title_size=12, body_size=9.5)
    line(slide, 7.95, y+0.33, 8.25, y+0.33, col, 1.3, arrow=True)
add_text(slide, "8+ 认证", 0.95, 5.82, 1.9, 0.3, size=27, color=ORANGE, bold=True, font="Aptos Display")
add_text(slide, "SOC2 · ISO27001 · ISO42001 · PCI Level 1\nHIPAA · GDPR · FedRAMP · CSA STAR", 2.8, 5.72, 5.5, 0.52, size=11.5, color=ICE)
source_note(slide, "认证清单来自用户提供洞察材料，正式对外前应逐项以 Sierra 当前官方合规页面核验。", dark=True)

# P16
slide = base_slide("05 / SIERRA CONTEXT MODEL", "八种 Context Type，承载 Agent 的全部业务知识", 16, "ONTOLOGY", dark=False, subtitle="Sierra 的本体不是 RDF 三元组，而是按决策时刻可组合、可披露的业务契约。")
groups = [(0.7, 1.7, "决策驱动", "Journey\nRule / Policy\nWorkflow", BLUE), (6.85, 1.7, "执行能力", "Tool", ORANGE), (0.7, 4.2, "知识支撑", "Knowledge\nMemory\nGlossary", PURPLE), (6.85, 4.2, "表达层", "Response phrasing", GREEN)]
for x, y, t, b, col in groups:
    round_rect(slide, x, y, 5.75, 1.8, fill=WHITE, line=LINE)
    circle(slide, x+0.3, y+0.35, 0.74, fill=col, line=col)
    add_text(slide, t, x+1.2, y+0.3, 2.3, 0.3, size=16, color=INK, bold=True)
    add_text(slide, b, x+1.2, y+0.76, 3.85, 0.7, size=12.5, color=MUTED, bold=True)
    add_text(slide, "Context Block + Condition", x+3.55, y+1.36, 1.8, 0.2, size=8.2, color=col, bold=True, align="right")
add_text(slide, "业务不是写在 Agent 代码里，而是写在可按条件组合的 Context Block 里。", 1.25, 6.35, 10.85, 0.25, size=14, color=BLUE, bold=True, align="center")

# P17
slide = base_slide("05 / SIERRA CONTEXT MODEL", "ADP 不建完整三元组图，运行时投影决策上下文", 17, "ONTOLOGY", dark=True, subtitle="关系可以用图来理解，但物理实现更像 SoR + 记忆 + 事件 + 上下文切片。")
circle(slide, 5.25, 2.6, 1.75, fill=BLUE, line=BLUE)
add_text(slide, "Customer", 5.35, 3.27, 1.55, 0.22, size=14, color=WHITE, bold=True, align="center")
edges = [(2.0, 1.5, "身份", CYAN), (8.75, 1.5, "订单", ORANGE), (1.65, 4.65, "订阅", GREEN), (8.9, 4.65, "交互", PURPLE), (4.0, 5.42, "偏好", BLUE), (6.95, 5.42, "理赔", RED)]
for x, y, t, col in edges:
    circle(slide, x, y, 0.82, fill="172747", line=col)
    add_text(slide, t, x, y+0.29, 0.82, 0.18, size=10, color=WHITE, bold=True, align="center")
    line(slide, 6.13, 3.47, x+0.41, y+0.41, col, 1.0)
round_rect(slide, 10.3, 1.45, 2.25, 3.75, fill="16243D", line="33445E")
add_text(slide, "物理表示", 10.63, 1.78, 1.6, 0.25, size=14, color=CYAN, bold=True, align="center")
for i, (t, col) in enumerate([("SoR 外键", BLUE), ("API 查询", CYAN), ("事件流", ORANGE), ("向量记忆", PURPLE), ("运行时投影", GREEN)]):
    pill(slide, t, 10.65, 2.35+i*0.47, 1.55, fill=col, color=WHITE, h=0.29, size=9)
add_text(slide, "概念上像图\n实现上是混合表示", 2.2, 6.05, 8.8, 0.5, size=19, color=WHITE, bold=True, align="center")
source_note(slide, "ADP 内部存储类型未公开；此页区分公开产品描述与工程实现推断。", dark=True)

# P18
slide = base_slide("05 / SIERRA CONTEXT MODEL", "Context Engine 的复利循环：信号不是日志，是下一次判断的输入", 18, "ONTOLOGY", dark=False, subtitle="每次行动结果都在改变“什么上下文对什么决策有用”。")
cx, cy = 6.0, 3.45
circle(slide, cx, cy, 1.55, fill=BLUE, line=BLUE)
add_text(slide, "Context\nEngine", cx+0.1, cy+0.46, 1.35, 0.48, size=18, color=WHITE, bold=True, align="center")
cycle = [(2.0, 1.45, "Signals", "行为 / 交易 / 对话", CYAN), (9.2, 1.45, "Decisions", "下一步选择", ORANGE), (9.2, 4.75, "Outcomes", "真实结果", GREEN), (2.0, 4.75, "Memory", "观察沉淀", PURPLE)]
for x, y, t, b, col in cycle:
    round_rect(slide, x, y, 2.15, 1.0, fill=WHITE, line=col)
    add_text(slide, t, x, y+0.2, 2.15, 0.24, size=15, color=col, bold=True, align="center")
    add_text(slide, b, x, y+0.57, 2.15, 0.18, size=9.5, color=MUTED, align="center")
line(slide, 4.15, 1.95, 9.2, 1.95, CYAN, 1.6, arrow=True)
line(slide, 10.25, 2.45, 10.25, 4.75, ORANGE, 1.6, arrow=True)
line(slide, 9.2, 5.25, 4.15, 5.25, GREEN, 1.6, arrow=True)
line(slide, 3.1, 4.75, 3.1, 2.45, PURPLE, 1.6, arrow=True)
add_text(slide, "Exploit", 4.45, 1.57, 1.0, 0.18, size=9, color=BLUE, bold=True, align="center")
add_text(slide, "Explore", 8.0, 1.57, 1.0, 0.18, size=9, color=ORANGE, bold=True, align="center")
add_text(slide, "不是数据越多，而是信号被结果验证过。", 3.2, 6.28, 6.9, 0.24, size=14, color=BLUE, bold=True, align="center")

# P19
slide = base_slide("06 / CUSTOMER PROOF", "Brex：Studio + SDK 的双轨协作", 19, "PROOF", dark=True, subtitle="同一套业务能力，允许运营团队和工程团队以不同方式交付。")
round_rect(slide, 0.85, 1.65, 5.4, 3.65, fill="16243D", line=CYAN)
add_text(slide, "业务轨", 1.25, 1.98, 1.25, 0.28, size=18, color=CYAN, bold=True)
for i, t in enumerate(["Studio", "Journey 编辑", "知识与语气", "协作评审"]):
    pill(slide, t, 1.3, 2.65+i*0.52, 2.1, fill=CYAN if i==0 else "203353", color=WHITE, h=0.3, size=10)
arrow(slide, 3.75, 3.35, 1.35, 0.24, fill=CYAN, text="上线")
round_rect(slide, 7.05, 1.65, 5.4, 3.65, fill="16243D", line=ORANGE)
add_text(slide, "工程轨", 7.45, 1.98, 1.25, 0.28, size=18, color=ORANGE, bold=True)
for i, t in enumerate(["SDK", "版本控制", "测试门", "安全 Action"]):
    pill(slide, t, 7.5, 2.65+i*0.52, 2.1, fill=ORANGE if i==0 else "203353", color=WHITE, h=0.3, size=10)
arrow(slide, 9.95, 3.35, 1.35, 0.24, fill=ORANGE, text="发布")
metric(slide, "6 个月", "上线周期", 2.1, 5.85, 2.0, color=CYAN, dark=True, size=24)
metric(slide, "15,000+", "年节省工时 / 用户材料", 7.4, 5.85, 2.5, color=ORANGE, dark=True, size=24)

# P20
slide = base_slide("06 / CUSTOMER PROOF", "Ramp 与 Rocket：同一平台，两种价值", 20, "PROOF", dark=False, subtitle="一个案例证明工程可控，一个案例证明业务增收。")
round_rect(slide, 0.8, 1.75, 5.65, 3.85, fill=WHITE, line=LINE)
add_text(slide, "Ramp", 1.2, 2.0, 1.6, 0.35, size=24, color=BLUE, bold=True, font="Aptos Display")
add_text(slide, "纯代码路线", 1.2, 2.5, 2.0, 0.25, size=13, color=MUTED, bold=True)
for i, t in enumerate(["一切皆代码", "版本可审查", "规则可回放", "90% 案例解决率"]):
    dot(slide, 1.25, 3.2+i*0.48, BLUE, 0.1); add_text(slide, t, 1.5, 3.13+i*0.48, 3.7, 0.24, size=12, color=INK, bold=i==3)
round_rect(slide, 6.95, 1.75, 5.65, 3.85, fill=WHITE, line=LINE)
add_text(slide, "Rocket Mortgage", 7.35, 2.0, 3.2, 0.35, size=24, color=ORANGE, bold=True, font="Aptos Display")
add_text(slide, "收入中心路线", 7.35, 2.5, 2.0, 0.25, size=13, color=MUTED, bold=True)
add_text(slide, "Agent 把客户从询问\n带到贷款申请", 7.35, 3.18, 2.8, 0.75, size=18, color=INK, bold=True)
add_text(slide, "4×", 10.45, 3.08, 1.2, 0.65, size=34, color=ORANGE, bold=True, font="Aptos Display", align="center")
add_text(slide, "lead-to-app 转化", 10.12, 3.82, 1.9, 0.2, size=9, color=MUTED, align="center")
add_text(slide, "技术文化不同，Outcome 仍然是共同语言。", 2.4, 6.2, 8.6, 0.25, size=14, color=BLUE, bold=True, align="center")

# P21
slide = base_slide("06 / CUSTOMER PROOF", "SoFi：跨产品关系让 +33 NPS 有解释", 21, "PROOF", dark=True, subtitle="贷款、投资、银行、信用卡不再是四个客服队列，而是一个客户关系上下文。")
circle(slide, 5.75, 2.25, 1.9, fill=BLUE, line=BLUE)
add_text(slide, "一个\n客户", 6.04, 2.8, 1.32, 0.52, size=20, color=WHITE, bold=True, align="center")
prod = [(1.15, 1.65, "贷款", ORANGE), (9.95, 1.65, "投资", CYAN), (1.15, 4.55, "银行", GREEN), (9.95, 4.55, "信用卡", PURPLE)]
for x, y, t, col in prod:
    round_rect(slide, x, y, 2.0, 0.72, fill="16243D", line=col)
    add_text(slide, t, x, y+0.23, 2.0, 0.2, size=13, color=WHITE, bold=True, align="center")
    line(slide, 6.7, 3.2, x+1.0, y+0.36, col, 1.1, arrow=True)
for x, y, t, col in [(3.1, 2.0, "目标", BLUE), (8.45, 2.0, "记忆", CYAN), (3.1, 4.95, "偏好", GREEN), (8.45, 4.95, "结果", ORANGE)]:
    pill(slide, t, x, y, 0.85, fill=col, color=WHITE, h=0.26, size=9)
add_text(slide, "+33", 5.3, 5.8, 2.7, 0.58, size=36, color=ORANGE, bold=True, font="Aptos Display", align="center")
add_text(slide, "NPS / 用户材料", 5.35, 6.38, 2.6, 0.18, size=9, color=ICE, align="center")

# P22
slide = base_slide("07 / CORE INSIGHT", "金融 vs 零售：风险结构不同，Agent 设计必须不同", 22, "INSIGHT", dark=False, subtitle="金融 Agent 的核心 KPI 不是回答满意度，而是正确改变状态并承担结果。")
rows = [("操作类型", "查询 / 推荐", "写账户 / 写支付", BLUE, ORANGE), ("身份验证", "可选", "前置门", GREEN, RED), ("系统集成", "单系统为主", "多系统编排", CYAN, PURPLE), ("工作流周期", "分钟", "天 / 周 / 月", BLUE, ORANGE), ("合规要求", "内容安全", "交易 / 隐私 / 审计", GREEN, RED), ("出错代价", "体验下降", "钱、信用、监管", BLUE, RED), ("Agent 定位", "服务入口", "业务执行者", CYAN, ORANGE), ("核心 KPI", "满意度 / 响应", "结果 / 解决 / 增收", PURPLE, GREEN)]
add_text(slide, "维度", 0.8, 1.6, 1.6, 0.25, size=10, color=MUTED, bold=True)
add_text(slide, "零售", 4.05, 1.6, 2.3, 0.25, size=12, color=BLUE, bold=True, align="center")
add_text(slide, "金融", 8.05, 1.6, 2.3, 0.25, size=12, color=ORANGE, bold=True, align="center")
for i, (dim, retail, finance, c1, c2) in enumerate(rows):
    y = 1.98 + i*0.57
    rect(slide, 0.8, y, 2.55, 0.43, fill=WHITE, line=LINE)
    rect(slide, 3.55, y, 3.35, 0.43, fill=PALE_BLUE, line=PALE_BLUE)
    rect(slide, 7.1, y, 4.15, 0.43, fill=PALE_ORANGE if i not in [1,4,5] else PALE_RED, line=PALE_ORANGE if i not in [1,4,5] else PALE_RED)
    add_text(slide, dim, 0.98, y+0.12, 2.1, 0.16, size=10, color=INK, bold=True)
    add_text(slide, retail, 3.72, y+0.12, 3.0, 0.16, size=10, color=c1, align="center")
    add_text(slide, finance, 7.27, y+0.12, 3.8, 0.16, size=10, color=c2, bold=True, align="center")
add_text(slide, "金融不是零售的加大版，而是另一套责任模型。", 2.7, 6.75, 7.8, 0.22, size=14, color=ORANGE, bold=True, align="center")

# P23
slide = base_slide("07 / CORE INSIGHT", "金融 Agent 的护城河 = 集成 × 合规 × 长周期", 23, "INSIGHT", dark=True, subtitle="三件事任何一件缺失，Agent 都只能停留在对话或演示层。")
circle(slide, 3.8, 2.0, 2.35, fill="1A2B4C", line=BLUE)
circle(slide, 6.0, 2.0, 2.35, fill="1A2B4C", line=ORANGE)
circle(slide, 4.9, 3.85, 2.35, fill="1A2B4C", line=PURPLE)
add_text(slide, "集成", 4.47, 2.97, 1.0, 0.25, size=18, color=CYAN, bold=True, align="center")
add_text(slide, "合规", 6.67, 2.97, 1.0, 0.25, size=18, color=ORANGE, bold=True, align="center")
add_text(slide, "长周期", 5.28, 4.83, 1.6, 0.25, size=18, color="B8A2FF", bold=True, align="center")
add_text(slide, "take\naction", 5.17, 3.23, 1.6, 0.5, size=20, color=WHITE, bold=True, align="center")
for x, y, t, col in [(9.3, 1.75, "系统记录", BLUE), (9.3, 2.8, "权限与审计", ORANGE), (9.3, 3.85, "目标状态", PURPLE), (9.3, 4.9, "Outcome", GREEN)]:
    round_rect(slide, x, y, 2.3, 0.62, fill="16243D", line=col)
    add_text(slide, t, x, y+0.2, 2.3, 0.18, size=12, color=WHITE, bold=True, align="center")
    line(slide, 7.8, 3.45, x, y+0.31, col, 1.0, arrow=True)
add_text(slide, "不是模型更聪明，而是企业边界被工程化。", 2.0, 6.42, 9.4, 0.25, size=15, color=ICE, bold=True, align="center")

# P24
slide = prs.slides.add_slide(prs.slide_layouts[6])
slide.background.fill.solid(); slide.background.fill.fore_color.rgb = rgb(NAVY)
label(slide, "07 / CORE INSIGHT", 0.65, 0.43, 2.8, dark=True)
add_text(slide, "看懂 Sierra，\n只看两个角度", 0.65, 1.0, 5.8, 1.25, size=34, color=WHITE, bold=True)
round_rect(slide, 0.75, 3.05, 5.45, 2.1, fill="172747", line=ORANGE)
add_text(slide, "01", 1.1, 3.4, 0.7, 0.45, size=28, color=ORANGE, bold=True, font="Aptos Display")
add_text(slide, "那 1% 不该像人的红线", 2.0, 3.37, 3.6, 0.32, size=17, color=WHITE, bold=True)
add_text(slide, "退款金额超限？\n身份验证失败？\n结果没有回读？", 2.0, 3.9, 2.8, 0.78, size=12, color=ICE)
round_rect(slide, 7.0, 3.05, 5.45, 2.1, fill="172747", line=CYAN)
add_text(slide, "02", 7.35, 3.4, 0.7, 0.45, size=28, color=CYAN, bold=True, font="Aptos Display")
add_text(slide, "API 与权限吃透到什么程度", 8.25, 3.37, 3.8, 0.32, size=17, color=WHITE, bold=True)
add_text(slide, "能否读？\n能否写？\n失败如何补偿？", 8.25, 3.9, 2.8, 0.78, size=12, color=ICE)
add_text(slide, "Sierra 不是 AI 客服公司。\n它把企业核心业务流程代码化。", 2.0, 5.92, 9.4, 0.68, size=20, color=ORANGE, bold=True, align="center")
footer(slide, 24, "INSIGHT", dark=True)

# P25
slide = base_slide("SOURCES & BOUNDARIES", "来源与证据边界", 25, "SOURCES", dark=False, subtitle="商业数字、客户指标和内部实现必须分开标注；本页保留可追溯入口。")
source_groups = [("A / 官方", ["Horizon 产品页", "Context Engine 产品页", "Context Engineering", "Agency 工程文章"], BLUE), ("B / 客户与行业", ["Brex / Ramp / SoFi / Rocket Mortgage", "金融 Agent 案例材料", "合规与集成公开叙述"], ORANGE), ("D / 架构推断", ["三层职责抽象", "ADP 混合关系表示", "Context Block 治理字段", "Horizon 与 Agency 接缝"], PURPLE)]
for i, (t, items, col) in enumerate(source_groups):
    x = 0.75 + i*4.2
    round_rect(slide, x, 1.85, 3.65, 3.35, fill=WHITE, line=LINE)
    circle(slide, x+0.28, 2.18, 0.68, fill=col, line=col)
    add_text(slide, t, x+1.12, 2.28, 2.1, 0.22, size=15, color=col, bold=True)
    for j, item in enumerate(items):
        dot(slide, x+0.36, 3.0+j*0.43, col, 0.08)
        add_text(slide, item, x+0.58, 2.94+j*0.43, 2.75, 0.25, size=10, color=INK)
add_text(slide, "最重要的边界", 0.8, 5.75, 1.7, 0.25, size=12, color=ORANGE, bold=True)
add_text(slide, "公开产品能力 ≠ 已证实的内部数据库、规划算法或模块调用关系。", 2.2, 5.74, 9.9, 0.25, size=13, color=INK, bold=True)
source_note(slide, "本 PPT 根据用户提供的七章页纲、Sierra 官方公开材料和前述架构洞察制作。")


prs.save(OUT)
print(f"WROTE {OUT}")

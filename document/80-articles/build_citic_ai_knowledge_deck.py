from pptx import Presentation
from pptx.dml.color import RGBColor
from pptx.enum.shapes import MSO_AUTO_SHAPE_TYPE
from pptx.enum.text import PP_ALIGN, MSO_ANCHOR
from pptx.util import Inches, Pt


OUT = "/Users/andredw/workspace/dintal-document/architecture/90-articles/2026-06-26-从一线经验到银行知识大脑.pptx"

NAVY = "1E2761"
MIDNIGHT = "1A1A2E"
ICE = "CADCFC"
GOLD = "E0A33E"
WHITE = "FFFFFF"
PAPER = "F4F6FB"
INK = "1A1A2E"
MUTED = "5B6478"
LINE = "D9DEEA"
RED = "C0392B"
GREEN = "2E8B57"

W, H = 13.333, 7.5
FONT = "微软雅黑"


def rgb(hex_color):
    return RGBColor(int(hex_color[0:2], 16), int(hex_color[2:4], 16), int(hex_color[4:6], 16))


prs = Presentation()
prs.slide_width = Inches(W)
prs.slide_height = Inches(H)
blank = prs.slide_layouts[6]
prs.core_properties.title = "从一线经验，到银行知识大脑"
prs.core_properties.author = "DinTal 架构组"


def bg(slide, color):
    slide.background.fill.solid()
    slide.background.fill.fore_color.rgb = rgb(color)


def add_text(slide, text, x, y, w, h, size=18, color=INK, bold=False,
             align="left", valign="top", line_spacing=1.05, font=FONT):
    box = slide.shapes.add_textbox(Inches(x), Inches(y), Inches(w), Inches(h))
    tf = box.text_frame
    tf.clear()
    tf.word_wrap = True
    tf.margin_left = Inches(0.03)
    tf.margin_right = Inches(0.03)
    tf.margin_top = Inches(0.02)
    tf.margin_bottom = Inches(0.02)
    tf.vertical_anchor = {"top": MSO_ANCHOR.TOP, "middle": MSO_ANCHOR.MIDDLE, "bottom": MSO_ANCHOR.BOTTOM}.get(valign, MSO_ANCHOR.TOP)
    p = tf.paragraphs[0]
    p.text = text
    p.font.name = font
    p.font.size = Pt(size)
    p.font.bold = bold
    p.font.color.rgb = rgb(color)
    p.line_spacing = line_spacing
    p.alignment = {"left": PP_ALIGN.LEFT, "center": PP_ALIGN.CENTER, "right": PP_ALIGN.RIGHT}.get(align, PP_ALIGN.LEFT)
    return box


def rect(slide, x, y, w, h, fill, line=None, radius=False, transparency=0):
    shp_type = MSO_AUTO_SHAPE_TYPE.ROUNDED_RECTANGLE if radius else MSO_AUTO_SHAPE_TYPE.RECTANGLE
    shape = slide.shapes.add_shape(shp_type, Inches(x), Inches(y), Inches(w), Inches(h))
    shape.fill.solid()
    shape.fill.fore_color.rgb = rgb(fill)
    shape.fill.transparency = transparency
    if line:
        shape.line.color.rgb = rgb(line)
        shape.line.width = Pt(1)
    else:
        shape.line.fill.background()
    return shape


def line(slide, x1, y1, x2, y2, color=LINE, width=1.5):
    shp = slide.shapes.add_connector(1, Inches(x1), Inches(y1), Inches(x2), Inches(y2))
    shp.line.color.rgb = rgb(color)
    shp.line.width = Pt(width)
    return shp


def pill(slide, text, x, y, w, h, fill=ICE, color=NAVY, size=13, bold=True):
    rect(slide, x, y, w, h, fill, radius=True)
    add_text(slide, text, x + 0.08, y + 0.05, w - 0.16, h - 0.06, size=size, color=color, bold=bold, align="center", valign="middle")


def footer(slide, num, dark=False, act=""):
    color = ICE if dark else MUTED
    add_text(slide, "DinTal · 让 AI 用对知识", 0.55, 7.03, 4.2, 0.22, size=8.5, color=color)
    if act:
        add_text(slide, act, 5.0, 7.03, 3.5, 0.22, size=8.5, color=color, align="center")
    add_text(slide, str(num), 12.35, 7.02, 0.45, 0.24, size=9, color=color, align="right")


def title(slide, t, st, num, act=""):
    add_text(slide, t, 0.55, 0.42, 9.4, 0.55, size=24, color=INK, bold=True)
    add_text(slide, st, 0.57, 0.98, 9.0, 0.3, size=10.5, color=MUTED)
    rect(slide, 0.55, 1.34, 12.2, 0.02, GOLD)
    footer(slide, num, False, act)


def dark_section(num, section, heading, sub, act):
    slide = prs.slides.add_slide(blank)
    bg(slide, NAVY)
    add_text(slide, section, 0.75, 1.0, 1.5, 0.6, size=30, color=GOLD, bold=True)
    add_text(slide, heading, 0.75, 2.05, 9.5, 0.85, size=32, color=WHITE, bold=True)
    add_text(slide, sub, 0.78, 3.05, 7.5, 0.35, size=13, color=ICE)
    rect(slide, 0.78, 4.25, 3.1, 0.06, GOLD)
    add_text(slide, act, 0.78, 4.55, 4.5, 0.35, size=12, color=ICE)
    footer(slide, num, True)
    return slide


def card(slide, x, y, w, h, head, body, accent=GOLD):
    rect(slide, x, y, w, h, WHITE, LINE)
    rect(slide, x, y, 0.08, h, accent)
    add_text(slide, head, x + 0.28, y + 0.22, w - 0.45, 0.35, size=15, color=INK, bold=True)
    add_text(slide, body, x + 0.28, y + 0.75, w - 0.45, h - 0.9, size=11.5, color=MUTED)


def statement_slide(num, top, big, sub):
    slide = prs.slides.add_slide(blank)
    bg(slide, NAVY)
    add_text(slide, top, 0.8, 1.05, 8.5, 0.45, size=17, color=ICE, bold=True)
    add_text(slide, big, 0.8, 2.15, 10.8, 1.55, size=32, color=WHITE, bold=True, line_spacing=0.96)
    rect(slide, 0.82, 4.23, 3.2, 0.06, GOLD)
    add_text(slide, sub, 0.82, 4.65, 9.6, 0.55, size=14, color=ICE)
    footer(slide, num, True)


# 1
s = prs.slides.add_slide(blank)
bg(s, NAVY)
for i, (x, y, w, h, c, tr) in enumerate([
    (8.7, 0.55, 3.5, 0.08, GOLD, 0), (9.5, 1.05, 2.2, 0.08, ICE, 20),
    (7.6, 5.9, 4.6, 0.08, GOLD, 0), (0.9, 6.15, 2.4, 0.08, ICE, 20)
]):
    rect(s, x, y, w, h, c, transparency=tr)
add_text(s, "从一线经验，", 0.78, 1.25, 7.6, 0.75, size=34, color=WHITE, bold=True)
add_text(s, "到银行知识大脑", 0.78, 2.05, 8.5, 0.9, size=42, color=WHITE, bold=True)
add_text(s, "让 AI 用对知识：组织治理、个人助理与经验上升机制", 0.82, 3.16, 8.6, 0.36, size=15, color=ICE)
for i, txt in enumerate(["个人经验", "冲突中心", "组织共识", "AI 执行", "业务复利"]):
    pill(s, txt, 0.82 + i * 2.15, 4.65, 1.55, 0.45, fill="2B3A7A", color=WHITE, size=11)
    if i < 4:
        line(s, 2.37 + i * 2.15, 4.88, 2.83 + i * 2.15, 4.88, GOLD, 2)
add_text(s, "DinTal 架构组", 0.82, 6.75, 2.4, 0.25, size=10.5, color=ICE)
add_text(s, "面向中信银行中高层汇报", 9.5, 6.75, 2.6, 0.25, size=10.5, color=ICE, align="right")

# 2
s = prs.slides.add_slide(blank)
bg(s, PAPER)
title(s, "一家银行最值钱的知识，在哪里？", "不只在制度、系统和数据仓库里，也藏在每个客户经理的判断里。", 2)
add_text(s, "不只在制度里，\n不只在系统里，\n也不只在数据仓库里。", 0.95, 1.95, 4.5, 1.5, size=24, color=NAVY, bold=True, line_spacing=1.0)
rect(s, 6.1, 1.75, 5.5, 2.2, WHITE, LINE)
add_text(s, "它还藏在每个客户经理的判断里。", 6.55, 2.26, 4.5, 0.5, size=23, color=INK, bold=True)
add_text(s, "哪个客户怕风险、哪个客户季末好谈、哪个产品该先讲、哪种话术不能碰。", 6.58, 3.02, 4.45, 0.55, size=12.5, color=MUTED)
rect(s, 0.95, 4.72, 10.65, 0.68, NAVY)
add_text(s, "银行并不缺系统，缺的是把“组织规则”和“一线经验”接起来。", 1.2, 4.9, 10.05, 0.32, size=17, color=WHITE, bold=True, align="center")

# 3
dark_section(3, "01", "组织：先让 AI 守住银行的知识秩序", "权威、规则、生效、审计，先有秩序，再谈智能。", "ACT 1 — Governed Knowledge")

# 4
s = prs.slides.add_slide(blank); bg(s, PAPER); title(s, "中信不缺知识，缺的是 AI 能用对的知识", "多分行、多产品、多人员，让知识的口径和执行同时承压。", 4, "ACT 1 · 组织")
card(s, 0.75, 1.78, 3.65, 3.05, "多分行", "各地打法不同\n口径不一致\n最佳实践沉不下去", GOLD)
card(s, 4.85, 1.78, 3.65, 3.05, "多产品", "产品规则变化快\n适当性、风险匹配、合规口径容易错\n客户经理记不全", ICE)
card(s, 8.95, 1.78, 3.65, 3.05, "多人员", "Top Sales 靠经验\n新人靠摸索\n组织能力被个人天花板锁住", GREEN)
rect(s, 0.75, 5.55, 11.85, 0.62, NAVY)
add_text(s, "问题不是“有没有知识”，而是“AI 到底该听谁的知识”。", 1.0, 5.73, 11.35, 0.28, size=17, color=WHITE, bold=True, align="center")

# 5
s = prs.slides.add_slide(blank); bg(s, PAPER); title(s, "只解决“找得到”，还不等于“用得对”", "检索增强是重要底座，但银行级 AI 还需要权威、生效、裁决和留痕。", 5, "ACT 1 · 组织")
rect(s, 0.75, 1.65, 3.0, 4.28, WHITE, LINE)
add_text(s, "知识输入", 1.0, 1.9, 1.6, 0.3, size=14, color=NAVY, bold=True)
for i, t in enumerate(["制度文件", "产品说明", "合规规则", "营销话术", "客户笔记", "历史案例", "外部政策"]):
    pill(s, t, 1.0, 2.35 + i * 0.42, 1.85, 0.28, fill=PAPER, color=INK, size=9.5, bold=False)
rect(s, 4.45, 2.75, 2.05, 1.05, NAVY, radius=True)
add_text(s, "检索增强\n大模型问答", 4.65, 2.94, 1.65, 0.55, size=15, color=WHITE, bold=True, align="center", valign="middle")
line(s, 3.75, 3.27, 4.45, 3.27, GOLD, 2)
line(s, 6.5, 3.27, 7.25, 3.27, GOLD, 2)
rect(s, 7.25, 1.65, 5.25, 4.28, WHITE, LINE)
add_text(s, "仅靠检索增强难以完全回答：", 7.55, 1.9, 3.5, 0.3, size=14, color=NAVY, bold=True)
qs = ["哪一条知识更权威？", "哪一条规则当前生效？", "哪些只是个人经验，不能当组织规则？", "经验互相冲突时，谁来裁决？", "AI 建议如何留痕、审计和追责？"]
for i, q in enumerate(qs):
    add_text(s, f"{i+1}", 7.55, 2.44 + i * 0.54, 0.25, 0.22, size=10, color=GOLD, bold=True)
    add_text(s, q, 7.9, 2.38 + i * 0.54, 4.25, 0.3, size=12, color=INK)

# 6
s = prs.slides.add_slide(blank); bg(s, PAPER); title(s, "这是知识治理问题，不是模型调参问题", "模型能力越强，越需要明确它应该听谁、何时听、怎么留痕。", 6, "ACT 1 · 组织")
items = [("无分层", "知识、规则、经验混在一起"), ("无生效", "不知道哪条规则当前有效"), ("无权威", "不知道谁签发、谁负责"), ("无场景", "不知道适用哪些客户、产品、地区"), ("无裁决", "个人经验冲突时没有机制"), ("无留痕", "AI 建议无法解释、无法审计")]
for idx, (h, b) in enumerate(items):
    x = 0.75 + (idx % 3) * 4.05
    y = 1.75 + (idx // 3) * 1.55
    card(s, x, y, 3.45, 1.12, h, b, GOLD if idx < 3 else ICE)
rect(s, 1.35, 5.35, 10.6, 0.72, NAVY)
add_text(s, "银行把知识当“内容”管理，但 AI 需要的是“可执行的知识秩序”。", 1.65, 5.55, 10.0, 0.28, size=16, color=WHITE, bold=True, align="center")

# 7
s = prs.slides.add_slide(blank); bg(s, PAPER); title(s, "三中心：把银行知识拆成三类，才能治理", "知识负责知道，规则负责约束，经验负责会做。", 7, "ACT 1 · 组织")
centers = [("知识中心", "我知道什么", "法规 / 监管 / 制度\n产品 / 行业知识\n权威收录", GOLD), ("规则中心", "我必须怎么做", "适当性 / 双录 / 风控\n反洗钱 / 内部流程\n当前生效", RED), ("经验中心", "通常怎么做", "成交打法 / 客户偏好\n场景方案 / 项目复盘\n业务实践", GREEN)]
for i, (h, sub, body, c) in enumerate(centers):
    x = 0.75 + i * 4.1
    rect(s, x, 1.8, 3.35, 3.05, WHITE, LINE)
    rect(s, x, 1.8, 3.35, 0.18, c)
    add_text(s, h, x+0.28, 2.23, 2.8, 0.35, size=18, color=NAVY, bold=True, align="center")
    add_text(s, sub, x+0.28, 2.72, 2.8, 0.28, size=12, color=c, bold=True, align="center")
    add_text(s, body, x+0.35, 3.35, 2.65, 0.9, size=12, color=MUTED, align="center")
    if i < 2:
        line(s, x+3.35, 3.28, x+4.1, 3.28, c, 2)
rect(s, 1.25, 5.55, 10.85, 0.58, NAVY)
add_text(s, "先分清类型，才能决定准入、权限、生效、调用和回流。", 1.55, 5.72, 10.25, 0.25, size=15, color=WHITE, bold=True, align="center")

# 8
s = prs.slides.add_slide(blank); bg(s, PAPER); title(s, "外规内化：让监管要求变成银行可执行的家规", "红线不能靠模型理解，必须由规则中心执行。", 8, "ACT 1 · 组织")
steps = [("外部法规 / 监管要求", GOLD), ("专家解读 / 合规审查", ICE), ("内部规则 / 控制点", RED), ("AI 执行 / 人工确认", GREEN), ("留痕审计 / 版本归档", NAVY)]
for i, (t, c) in enumerate(steps):
    x = 0.75 + i * 2.45
    rect(s, x, 2.2, 1.9, 0.85, c, radius=True)
    add_text(s, t, x+0.12, 2.43, 1.66, 0.28, size=11.5, color=WHITE if c in [RED, GREEN, NAVY] else INK, bold=True, align="center")
    if i < 4:
        line(s, x+1.9, 2.62, x+2.45, 2.62, GOLD, 2)
add_text(s, "外规不是直接扔给模型读，而是被解读、内化、签发，成为当前生效的企业规则。", 1.45, 4.22, 10.4, 0.45, size=18, color=INK, bold=True, align="center")
add_text(s, "Agent 执行时看的是“当前生效规则”，不是网上搜来的材料。", 2.0, 5.02, 9.2, 0.35, size=13, color=MUTED, align="center")

# 9
statement_slide(9, "组织知识证明的，不是“我们有知识库”", "而是 AI 可以在银行的规则秩序里工作。", "权威有来源，规则有生效，经验有归属，执行有留痕。")

# 10
dark_section(10, "02", "个人：让一线先用起来，知识才会长出来", "个人先受益，经验才会持续产生。", "ACT 2 — Personal Intelligence")

# 11
s = prs.slides.add_slide(blank); bg(s, PAPER); title(s, "老王的经验，是银行最贵也最脆弱的资产", "一线判断往往没有进入银行系统，却直接影响经营结果。", 11, "ACT 2 · 个人")
rect(s, 0.75, 1.7, 5.35, 3.8, NAVY)
add_text(s, "老王是客户经理，干了十二年。", 1.15, 2.15, 4.4, 0.38, size=20, color=WHITE, bold=True)
add_text(s, "他知道哪个客户季末好谈，哪个客户怕风险，哪个客户适合先讲流动性，哪个客户不能直接推复杂产品。", 1.16, 2.92, 4.45, 1.0, size=15, color=ICE)
rect(s, 6.75, 1.7, 5.55, 3.8, WHITE, LINE)
add_text(s, "但这些经验常常：", 7.15, 2.05, 2.6, 0.3, size=16, color=NAVY, bold=True)
for i, t in enumerate(["写在备忘录里", "藏在聊天记录里", "留在个人脑子里", "退休、调岗、离职就消失"]):
    pill(s, t, 7.15, 2.58 + i*0.55, 2.95, 0.34, fill=PAPER, color=INK, size=10.5, bold=False)
rect(s, 1.7, 6.02, 9.9, 0.52, GOLD)
add_text(s, "银行最值钱的判断网，往往没有进入银行系统。", 2.0, 6.16, 9.3, 0.24, size=15, color=INK, bold=True, align="center")

# 12
s = prs.slides.add_slide(blank); bg(s, PAPER); title(s, "个人知识不是数据库，是一本 LLM Wiki", "对一线来说，够用和好用比严谨完备更重要。", 12, "ACT 2 · 个人")
for i, (h, b) in enumerate([("松散", "一句话、一段笔记、一个文档都能进"), ("概率性", "允许“通常”“大概率”“我觉得”"), ("够用", "先服务当前客户经营"), ("零摩擦", "不要求一线填表、建模、走审批")]):
    card(s, 0.75 + i*3.05, 1.65, 2.55, 1.55, h, b, GOLD if i % 2 == 0 else ICE)
rect(s, 2.05, 4.08, 4.2, 1.55, WHITE, LINE)
rect(s, 7.05, 4.08, 4.2, 1.55, NAVY)
add_text(s, "组织知识", 2.35, 4.35, 3.5, 0.28, size=15, color=NAVY, bold=True, align="center")
add_text(s, "严谨 · 权威 · 审批 · 可执行", 2.35, 4.92, 3.5, 0.28, size=13, color=MUTED, align="center")
add_text(s, "个人知识", 7.35, 4.35, 3.5, 0.28, size=15, color=WHITE, bold=True, align="center")
add_text(s, "轻量 · 够用 · 随手记 · 可调用", 7.35, 4.92, 3.5, 0.28, size=13, color=ICE, align="center")

# 13
s = prs.slides.add_slide(blank); bg(s, PAPER); title(s, "客户经理不需要后台系统，需要一个随身 AI", "个人知识是“用”出来的，不是“管”出来的。", 13, "ACT 2 · 个人")
rect(s, 0.8, 1.75, 3.25, 3.9, WHITE, LINE)
add_text(s, "输入", 1.1, 2.05, 1.0, 0.3, size=16, color=NAVY, bold=True)
for i, t in enumerate(["拜访笔记", "客户偏好", "历史沟通", "产品理解", "成交复盘"]):
    add_text(s, t, 1.15, 2.6 + i*0.5, 2.4, 0.24, size=12.5, color=MUTED)
rect(s, 5.1, 2.45, 3.1, 1.5, NAVY, radius=True)
add_text(s, "个人 AI 助理", 5.45, 2.95, 2.4, 0.35, size=20, color=WHITE, bold=True, align="center")
rect(s, 9.35, 1.75, 3.25, 3.9, WHITE, LINE)
add_text(s, "输出", 9.65, 2.05, 1.0, 0.3, size=16, color=NAVY, bold=True)
for i, t in enumerate(["拜访策略", "产品推荐提醒", "风险提示", "话术草稿", "下次跟进计划"]):
    add_text(s, t, 9.7, 2.6 + i*0.5, 2.4, 0.24, size=12.5, color=MUTED)
line(s, 4.05, 3.18, 5.1, 3.18, GOLD, 2); line(s, 8.2, 3.18, 9.35, 3.18, GOLD, 2)
rect(s, 2.0, 6.02, 9.3, 0.5, GOLD)
add_text(s, "不是让一线维护知识库，而是在干活时随手记、随手用。", 2.25, 6.15, 8.8, 0.22, size=14, color=INK, bold=True, align="center")

# 14
s = prs.slides.add_slide(blank); bg(s, PAPER); title(s, "先利己，才会贡献；先好用，才有沉淀", "不是从一线抽取经验，而是让一线在使用中自然留下经验。", 14, "ACT 2 · 个人")
steps = [("先利己", "为了下次更好成交\n不是给总部填资料", GOLD), ("再提纯", "AI 后台抽取对象、场景、行为模式\n不打断一线工作流", ICE), ("后上升", "反复验证的经验进入冲突中心\n专家裁决后成为组织资产", GREEN)]
for i, (h, b, c) in enumerate(steps):
    x = 0.95 + i * 4.05
    rect(s, x, 2.0, 3.25, 2.45, WHITE, LINE)
    add_text(s, f"0{i+1}", x+0.28, 2.25, 0.55, 0.28, size=14, color=c, bold=True)
    add_text(s, h, x+0.9, 2.2, 2.1, 0.38, size=19, color=NAVY, bold=True)
    add_text(s, b, x+0.35, 3.05, 2.55, 0.75, size=12, color=MUTED, align="center")
    if i < 2:
        line(s, x+3.25, 3.22, x+4.05, 3.22, GOLD, 2)
rect(s, 1.7, 5.6, 9.9, 0.55, NAVY)
add_text(s, "一线愿意用，组织才有新的知识供给。", 2.0, 5.76, 9.3, 0.24, size=15, color=WHITE, bold=True, align="center")

# 15
statement_slide(15, "个人 AI 证明的，不是“每人一个助手”", "而是银行终于有办法捕捉一线判断。", "个人先受益，经验才会持续产生；经验持续产生，组织才有东西可沉淀。")

# 16
dark_section(16, "03", "桥梁：让个人经验长成组织共识", "冲突不是噪声，是组织知识上升的信号。", "ACT 3 — Consensus Engine")

# 17
s = prs.slides.add_slide(blank); bg(s, PAPER); title(s, "一千个老王，各有各的小九九，谁来裁决？", "个人经验如何上升，而不污染组织，是整套系统最难也最值钱的部分。", 17, "ACT 3 · 桥梁")
rect(s, 0.9, 1.9, 4.45, 3.2, WHITE, LINE)
add_text(s, "如果直接收上来", 1.25, 2.3, 3.6, 0.35, size=19, color=RED, bold=True, align="center")
add_text(s, "个人经验污染组织知识\n合规风险不可控", 1.25, 3.2, 3.6, 0.65, size=16, color=MUTED, align="center")
rect(s, 7.95, 1.9, 4.45, 3.2, WHITE, LINE)
add_text(s, "如果完全不收", 8.3, 2.3, 3.6, 0.35, size=19, color=NAVY, bold=True, align="center")
add_text(s, "Top Sales 经验无法复制\n新人永远重新摸索", 8.3, 3.2, 3.6, 0.65, size=16, color=MUTED, align="center")
rect(s, 5.75, 2.75, 1.85, 1.0, NAVY, radius=True)
add_text(s, "桥", 6.28, 3.0, 0.75, 0.35, size=24, color=WHITE, bold=True, align="center")
line(s, 5.35, 3.25, 5.75, 3.25, GOLD, 2); line(s, 7.6, 3.25, 7.95, 3.25, GOLD, 2)

# 18
s = prs.slides.add_slide(blank); bg(s, PAPER); title(s, "冲突中心：把矛盾当信号，而不是噪声", "AI 负责发现，人负责裁决，系统负责生效和留痕。", 18, "ACT 3 · 桥梁")
steps = [("个人经验", GOLD), ("AI 蒸馏", ICE), ("冲突发现", RED), ("证据补齐", ICE), ("专家裁决", NAVY), ("组织上升", GREEN)]
for i, (t, c) in enumerate(steps):
    x = 0.65 + i * 2.05
    rect(s, x, 2.25, 1.58, 0.78, c, radius=True)
    add_text(s, t, x+0.1, 2.49, 1.38, 0.24, size=10.7, color=WHITE if c in [RED, NAVY, GREEN] else INK, bold=True, align="center")
    if i < 5:
        line(s, x+1.58, 2.64, x+2.05, 2.64, GOLD, 2)
details = ["松散、各人各的", "聚类、归纳、去重", "老王 vs 老李", "客户类型、频次、结果", "谁对？是否场景不同？", "经验中心 → 规则中心"]
for i, d in enumerate(details):
    add_text(s, d, 0.58 + i * 2.05, 3.35, 1.75, 0.42, size=9.5, color=MUTED, align="center")
rect(s, 1.6, 5.25, 10.05, 0.58, NAVY)
add_text(s, "冲突中心不是汇总池，而是个人经验通往组织共识的提纯管道。", 1.9, 5.42, 9.45, 0.24, size=15, color=WHITE, bold=True, align="center")

# 19
s = prs.slides.add_slide(blank); bg(s, PAPER); title(s, "红线在底，个人在上", "放大人的经验，但不放松银行的底线。", 19, "ACT 3 · 桥梁")
rect(s, 1.15, 1.85, 11.0, 1.55, WHITE, LINE)
rect(s, 1.15, 3.75, 11.0, 1.55, NAVY)
add_text(s, "个人打法层", 1.55, 2.12, 2.0, 0.35, size=18, color=NAVY, bold=True)
add_text(s, "客户偏好 / 拜访节奏 / 话术策略 / 机会判断", 3.75, 2.16, 7.5, 0.3, size=16, color=MUTED, align="center")
add_text(s, "组织红线层", 1.55, 4.02, 2.0, 0.35, size=18, color=WHITE, bold=True)
add_text(s, "合规规则 / 风险匹配 / 适当性 / 反洗钱 / 双录要求", 3.75, 4.06, 7.5, 0.3, size=16, color=ICE, align="center")
line(s, 1.15, 3.58, 12.15, 3.58, RED, 3)
add_text(s, "个人 AI 可以千人千面，但所有建议必须先过组织红线。", 2.25, 6.08, 8.8, 0.32, size=17, color=INK, bold=True, align="center")

# 20
s = prs.slides.add_slide(blank); bg(s, NAVY)
add_text(s, "钉一根楔子，长一张知识网", 0.78, 0.75, 7.5, 0.55, size=28, color=WHITE, bold=True)
add_text(s, "建议从财富经营 / 存款到期再配置切入：高频、高价值、有 KPI、有合规边界、有一线经验。", 0.82, 1.42, 9.6, 0.36, size=13, color=ICE)
phases = [("P1 首楔子", "一家分行 × 一个财富经营场景\n验收：愿意用，建议可追溯"), ("P2 投影", "投影 3-5 家分行\n验收：总行规则当天生效"), ("P3 上升", "经验进入冲突中心\n验收：形成可裁决组织经验"), ("P4 织网", "扩展到流失挽留、交叉销售、对公经营\n验收：能力互触发，知识回流")]
for i, (h, b) in enumerate(phases):
    x = 0.82 + i * 3.05
    rect(s, x, 2.3, 2.55, 1.75, "2B3A7A", ICE)
    add_text(s, h, x+0.18, 2.55, 2.15, 0.26, size=14, color=GOLD, bold=True, align="center")
    add_text(s, b, x+0.18, 3.1, 2.15, 0.55, size=10.4, color=WHITE, align="center")
add_text(s, "让每个客户经理，", 1.0, 5.0, 6.0, 0.62, size=30, color=WHITE, bold=True)
add_text(s, "站在全行经验上工作。", 1.0, 5.65, 7.3, 0.68, size=34, color=WHITE, bold=True)
add_text(s, "组织守住红线，个人贡献经验，冲突中心生成共识。\n这不是一个 RAG 项目，而是一家银行知识复利的起点。", 8.2, 5.18, 3.7, 0.78, size=12.3, color=ICE)
footer(s, 20, True)

prs.save(OUT)
print(OUT)

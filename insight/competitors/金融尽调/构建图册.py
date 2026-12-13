from pathlib import Path
from 功能图册 import gallery
from urllib.parse import unquote
from html import escape as esc
import csv, hashlib, json, os, re, subprocess

HERE = Path(__file__).resolve().parent
os_cwd = Path.cwd()

DIMS = [
    ("身份", "身份与受益所有人"), ("外部", "外部数据采集"), ("文档", "文档处理"),
    ("本体", "本体与关系穿透"), ("勾稽", "确定性财务勾稽"), ("作业流", "信贷作业流"),
    ("成文", "报告或备忘录"), ("AI证据", "AI辅助与证据引用"), ("审计", "历史记录与来源"),
    ("合规", "合规或部署形态"),
]
RCLS = {"A": "r-strong", "B": "r-mid", "C": "r-part"}

TEMPLATE = '<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><title>金融尽调竞品研究图册</title><meta name="viewport" content="width=device-width,initial-scale=1">\n<style>\n*{box-sizing:border-box}\nbody{margin:0;background:#f6f7f6;color:#19303a;font:15px/1.72 -apple-system,BlinkMacSystemFont,"PingFang SC","Microsoft YaHei",sans-serif}\na{color:#006b62;text-underline-offset:4px}\nbutton,input,select{font:inherit;color:inherit;border:1px solid #ccd6d8;border-radius:6px;background:#fff;padding:8px 11px;cursor:pointer}\nbutton:hover,a:hover{color:#008578}\nheader{position:sticky;top:0;z-index:5;min-height:60px;padding:0 22px;display:flex;gap:18px;align-items:center;background:#102834;color:#fff;flex-wrap:nowrap}\nheader a{color:#d6eee9;text-decoration:none;font-size:14px}\nheader a:first-child{font-size:18px;font-weight:700;color:#fff;margin-right:auto;white-space:nowrap}\n#nav{position:fixed;top:60px;left:0;bottom:0;z-index:4;width:270px;padding:18px 12px 48px;overflow:auto;background:#fff;border-right:1px solid #d8e2e3}\n#nav a,#nav summary{display:flex;align-items:center;gap:10px;text-align:left;border:none;text-decoration:none;color:#324e59;font-size:14px;line-height:1.45;width:100%;padding:9px 11px;background:none;border-radius:6px}\n#nav summary{font-weight:650;color:#183946;list-style:none}\n#nav summary::-webkit-details-marker{display:none}\n#nav summary:after{content:"";width:6px;height:6px;transform:rotate(-45deg);border:solid #69848a;border-width:0 1.6px 1.6px 0;margin-left:auto}\n#nav details[open] summary:after{transform:rotate(45deg)}\n#nav details{margin:10px 0 0;border-top:1px solid #e5ebec;padding-top:8px}\n#nav a:hover,#nav summary:hover{background:#f1f6f6}\n#nav [aria-current]{color:#00665b;background:#def2ed;font-weight:650;box-shadow:inset 3px 0 #008578}\n#nav small{margin-left:auto;font:12px ui-monospace,monospace;color:#607b80}\n#layout{margin-left:270px}\nmain{padding:28px clamp(18px,3vw,48px) 80px;max-width:1280px}\nh1,h2,h3{line-height:1.35;letter-spacing:-.02em}\nh1{font-size:clamp(24px,3vw,36px);margin:12px 0}\nh2{font-size:22px;margin:30px 0 12px}\np{margin:10px 0 16px}\n.muted,small{color:#546c77;font-size:13px}\n.eyebrow{color:#007067;font:600 13px/1.6 ui-monospace,monospace;letter-spacing:1.2px}\n.chips,.bar{display:flex;gap:10px;flex-wrap:wrap;margin:18px 0 14px;align-items:center}\n.bar input{flex:1;min-width:190px;cursor:text}\n.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(100%,320px),1fr));gap:17px}\n.card{display:block;background:#fff;border:1px solid #dce3e3;border-radius:9px;overflow:hidden;text-decoration:none;color:inherit;padding:16px 18px}\n.card:hover{border-color:#2b9186;box-shadow:0 4px 18px #19303a14}\n.card .top{display:flex;justify-content:space-between;align-items:center;gap:8px}\n.card strong{display:block;font-size:20px;margin:8px 0 4px}\n.card p{margin:4px 0;font-size:14px}\n.pill{display:inline-block;border:1px solid #c8dcda;background:#eef6f4;text-decoration:none;font-size:12px;border-radius:999px;padding:4px 10px}\n.ev{font:700 12px ui-monospace,monospace;border-radius:5px;padding:2px 7px}\n.ev-B{background:#e7f4ec;color:#1a7a4f;border:1px solid #bfe3cd}\n.ev-D{background:#fdf0e3;color:#9a5a12;border:1px solid #f0d3ad}\n.dots{display:flex;gap:6px;flex-wrap:wrap;margin-top:10px}\n.dot{font-size:12px;border-radius:5px;padding:2px 8px;border:1px solid transparent}\n.r-strong{background:#e7f4ec;color:#1a7a4f;border-color:#bfe3cd}\n.r-mid{background:#e6f0f6;color:#2b6f92;border-color:#c3dbe8}\n.r-part{background:#fdf0e3;color:#8f5a19;border-color:#f0d3ad}\n.r-weak{background:#eef1f2;color:#7a878d;border-color:#dde3e5}\n.detail-head{display:flex;justify-content:space-between;align-items:flex-start;gap:16px;flex-wrap:wrap}\n.dims{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(100%,300px),1fr));gap:10px;margin:18px 0}\n.dim{border:1px solid #e0e7e8;border-radius:8px;padding:10px 13px;background:#fff}\n.dim b{display:block;font-size:14px;font-weight:600;margin-bottom:6px;color:#2c4a55}\n.panel{border:1px solid #dbe2e3;border-radius:8px;background:#fff;padding:16px 18px;margin:14px 0}\n.panel h3{margin:0 0 8px;font-size:15px;color:#126961}\n.back{margin-bottom:10px}\narticle h1,article h2,article h3{scroll-margin-top:70px}\ntable{border-collapse:collapse;width:100%;margin:14px 0;font-size:14px;display:block;overflow-x:auto}\nth,td{border:1px solid #dde5e5;padding:7px 10px;text-align:left;vertical-align:top}\nth{background:#eef4f4;font-weight:600}\nblockquote{border-left:3px solid #bcd6d2;margin:12px 0;padding:2px 14px;color:#4a636c;background:#f7fbfa}\ncode{background:#eef1f1;border-radius:4px;padding:1px 5px;font-size:13px}\npre{background:#12242c;color:#d9e7e5;padding:14px;border-radius:8px;overflow:auto}\npre code{background:none;color:inherit;padding:0}article img{max-width:100%;height:auto;border:1px solid #dbe2e3;border-radius:8px;margin:10px 0;background:#fff}.mermaid{background:#fff;border:1px solid #dbe2e3;border-radius:8px;padding:14px;margin:14px 0;overflow:auto;text-align:center}\ndetails.mm-src{margin:-6px 0 16px}details.mm-src summary{cursor:pointer;color:#546c77;font-size:13px}\narticle summary{cursor:pointer;color:#006b62}figure{margin:16px 0}figcaption{color:#546c77;font-size:13px;margin-top:4px;line-height:1.5}\n.flow{background:#eef4f4;border:1px dashed #b9cfcb;border-radius:8px;padding:12px 14px;margin:12px 0;color:#2c4a55}\n/* 静态优先：每个视图默认隐藏，:target 显示；无 hash 时显示首页 */\n.view{display:none}\n#view-home{display:block}\n.view:target{display:block}\nbody:has(.view:target) #view-home{display:none}\nbody:has(#view-home:target) #view-home{display:block}\n@media(max-width:900px){#layout{margin:0}#nav{position:static;width:auto;height:auto;border-right:none;border-bottom:1px solid #d8e2e3}main{padding:18px 16px 60px}}\n@media(max-width:560px){header a.hl,header a[download]{display:none}}\n@media print{#nav,header{display:none}#layout{margin:0}.view{display:block!important}}\n\n.view{scroll-margin-top:80px}.view,.panel,.card{overflow-wrap:anywhere}.lead a{display:inline-block}.lead p{max-width:56em}\ntable{line-height:1.6}td{min-width:8em}td:first-child{min-width:6em}\narticle h2{padding-top:16px;border-top:1px solid #ccdcd7}\n.ev{color:#076457;background:#e5f1ee;white-space:nowrap}\n.lead{border-top:3px solid #1e766a;background:#eaf3f0;padding:22px 26px 16px;margin:16px 0 20px}\n.lead h2{margin:5px 0;font-size:clamp(20px,2.2vw,28px);color:#11394a}\n.lead a{font-weight:600;margin-right:1em}\n.lead p{max-width:56em}\n#nav summary{cursor:pointer}.card .muted{color:#3a5960}\nfigure img{display:block}.card .dot{color:#245b58;background:#edf4f2}\n@media(max-width:900px){#nav{max-height:156px;overflow:auto}td{min-width:7em}header{padding:0 15px}.lead{padding:15px}}\n@media print{.view{display:none!important}.view:target{display:block!important}body:not(:has(.view:target)) #view-home{display:block!important}header,#nav,.back,.bar{display:none}table{display:table;table-layout:fixed;font-size:10pt}td{min-width:0;overflow-wrap:anywhere}tr,figure{break-inside:avoid}main{padding:0}}\n</style><noscript><style>.bar{display:none}</style></noscript></head><body>\n<header><a href="#view-home">金融尽调\u3000/\u3000竞品研究</a><a href="#view-home">功能与截图</a><a class="hl" href="#vendors">按厂商浏览</a><a class="hl" href="#doc-综合研究报告">综合研究报告</a><a href="研究矩阵.csv" download>研究矩阵 ↓</a></header>\n<nav id="nav" aria-label="研究导航">@@NAV@@</nav>\n<div id="layout"><main>@@MAIN@@</main></div>\n<script>\n(function(){\n  var q=document.getElementById(\'q\'),status=document.getElementById(\'status\');\n  if(!q)return;\n  var cards=[].slice.call(document.querySelectorAll(\'#vendors .card\'));\n  function active(){\n  const id = decodeURIComponent(location.hash.slice(1)) || \'view-home\';\n  document.querySelectorAll(\'#nav a\').forEach(a=>{\n    if (decodeURIComponent(a.hash.slice(1))===id) a.setAttribute(\'aria-current\',\'page\');\n    else a.removeAttribute(\'aria-current\');\n  });\n}\nactive();\nwindow.addEventListener(\'hashchange\',active);\nq.oninput=function(){\n    var s=q.value.toLowerCase().trim(),n=0;\n    cards.forEach(function(c){var m=!s||(c.textContent+\' \'+c.dataset.key).toLowerCase().indexOf(s)>-1;c.style.display=m?\'\':\'none\';if(m)n++;});\n    if(status)status.textContent=n+\' 组\';\n  };\n})();\n</script>\n\n</body></html>'


def fix_links(s, p):
    s = re.sub(r'\]\((?:\.\./)?index\.html#', '](#', s)
    def replace(match):
        path = (p.parent / match[2]).resolve()
        if path in routes:
            return match[1] + '#doc-' + routes[path]
        return match[1] + path.relative_to(HERE).as_posix()
    # Local captures stay with the researcher's archive. Keep captions in a text-only checkout.
    def capture(m):
        alias, rel = m.groups()
        tag = f'<img src="{rel}" alt="{esc(alias)}" onerror="this.replaceWith(document.createTextNode(this.alt + &quot; · 本地采集件未随稿附送，见来源索引&quot;))">'
        if rel.endswith('/sheet.jpg'):
            items = ''.join(f'<figure><figcaption>第 {n} 帧</figcaption>' + tag.replace('sheet.jpg',f'frame-{n:02}.jpg').replace('alt=', 'loading="lazy" alt=')+'</figure>' for n in range(1,9))
            tag += '<details><summary>展开此段的 8 帧原图</summary>'+items+'</details>'
        return tag
    s = re.sub(r'^\[在本地图册看原图\]\(.+?\) · ', '', s, flags=re.M)
    s = re.sub(r'<!--capture (.*?) ([^ ]+) -->', capture, s)
    return re.sub(r'(\]\(|src="|href=")((?![a-z]+:|#)[^"()\s<>]+\.(?:md|jpg|png|svg|csv|html|pdf))(?=[")])', replace, s)


def dim_html(card, key, label):
    v = card[key]
    return f'<div class="dim"><b>{esc(label)}</b><span class="dot {RCLS.get(v,"r-weak")}">{esc(v)}</span></div>'


try:
    os.chdir(HERE)
    CORE = HERE.parents[2] / "core"  # cognitive/core (node_modules/marked)

    rows = list(csv.reader(open("data/卡片数据.csv", encoding="utf-8-sig", newline="")))
    header = rows[0]
    cards = [dict(zip(header, r)) for r in rows[1:] if any(c.strip() for c in r)]
    assert len(cards) == 8, len(cards)

    def key_of(p: Path, kind: str) -> str:
        return {"report": "综合研究报告", "source": "证据来源", "test": "验证实验设计"}.get(kind, p.stem.split("-", 1)[-1])

    feature_nav, feature_views = gallery(cards)
    feature_css, feature_js = Path('data/功能图册.html').read_text().split('<script>', 1)
    TEMPLATE = TEMPLATE.replace('</head>', feature_css + '</head>').replace('</body>', '<script>' + feature_js + '</body>')

    md_files = [("report", HERE / "综合研究报告.md")]
    md_files += [("topic", p) for p in sorted((HERE / "专题").glob("*.md"))]
    md_files += [("round", p) for p in sorted((HERE / "研读").glob("*.md"))]
    md_files += [("source", HERE / "data" / "证据来源.md")]
    md_files += [("test", HERE / "data" / "验证实验设计.md")]

    md_files += [("main", HERE / name) for name in ("能力地图.md","研究周报.md")]
    routes = {p: key_of(p,kind) for kind,p in md_files}
    assert len(set(routes.values())) == len(md_files)
    texts, meta = [], []
    for kind, p in md_files:
        texts.append(fix_links(p.read_text(encoding="utf-8"), p))
        meta.append((kind, key_of(p, kind), p))

    # 选图始终由 gallery 校验。只有本地完整归档才包含各厂商的网页和未入选图片。
    with open("data/图像索引.csv", encoding="utf-8-sig", newline="") as inventory:
        for entry in csv.DictReader(inventory):
            rel = Path(entry["相对路径"])
            if (rel.parts[:2] != ("data", "evidence") or len(rel.parts) < 5
                    or rel.parts[3] != "screenshots" or ".." in rel.parts):
                raise ValueError(f"原图应指向厂商目录 {rel}")
            path = HERE / rel
            if not path.exists() and not (HERE / "data" / "evidence" / rel.parts[2] / "pages").exists():
                continue
            if not path.is_file() or hashlib.sha256(path.read_bytes()).hexdigest() != entry["SHA-256"]:
                raise ValueError(f"Missing or changed capture: {path}")

    node = (
        "import {marked} from 'marked';import fs from 'node:fs';\n"
        "console.log(JSON.stringify(JSON.parse(fs.readFileSync(0,'utf8')).map(s=>marked(s))))"
    )
    html_list = json.loads(subprocess.check_output(
        ["node", "--input-type=module", "-e", node], input=json.dumps(texts), text=True, cwd=CORE))
    docs = {k: h for (kind, k, p), h in zip(meta, html_list)}
    topics = [k for (kind, k, p) in meta if kind == "topic"]
    rounds = [k for (kind, k, p) in meta if kind == "round"]

    # ---- nav ----
    def link(k):
        return f'<a href="#doc-{esc(k)}">{esc(k)}</a>'

    nav = [feature_nav, '<a href="#vendors">按厂商浏览 <small>8 组</small></a>']
    nav += [link(k) for k in ("综合研究报告", "能力地图", "全局架构与元模型", "六视角研究矩阵","验证实验设计", "研究周报")]
    nav.append('<details open><summary>办案专题</summary>' + ''.join(link(k) for k in topics[1:7]) + '</details>')
    nav.append('<details open><summary>竞品研读</summary>' + ''.join(link(k) for k in rounds) + '</details>')
    nav.append('<details open><summary>方法与出处</summary>' + ''.join(link(k) for k in ("实体消歧的技术证据","研究协议与证据口径","证据来源")) + '</details>')
    nav.append('<details><summary>数据下载</summary>' + ''.join(f'<a href="{path}" download>{Path(path).stem} ↓</a>' for path in ("研究矩阵.csv","screenshots/截图索引.csv","screenshots/覆盖清单.csv","竞品矩阵.csv","六视角.csv","data/卡片数据.csv","data/图像索引.csv","data/V09-表税版次对照.csv","data/V10-股权摘录对照.csv")) + '</details>')
    nav_html = "".join(nav)

    # ---- home ----
    grid = []
    for c in cards:
        dots = "".join(f'<span class="dot {RCLS.get(c[k],"r-weak")}">{esc({"身份":"身份","外部":"外部数据","文档":"文档","本体":"关系","勾稽":"勾稽","作业流":"流程","成文":"报告","AI证据":"AI 引用","审计":"来源","合规":"部署"}[k])} {esc(c[k])}</span>'
                       for k, l in DIMS if c[k]!="—")
        grid.append(
            f'<a class="card" data-key="{esc(c["最值得借鉴"]+c["与我方差距"]+c["证据编号"])}" href="#c-{esc(c["编号"])}">'
            f'<div class="top"><span class="pill">{esc(c["类别"])}</span>'
            f'<span class="ev">{esc(c["证据等级"])}</span></div>'
            f'<strong>{esc(c["竞品"])}</strong>'
            f'<p class="muted">{esc(c["区域"])}　·　{esc(c["卡片一句话"])}</p>'
            f'<div class="dots">{dots}</div></a>')
    home = (
        '<section class="view" id="vendors">'
        '<div class="eyebrow">COMPETITIVE RESEARCH　/　2026.12.13</div>'
        '<h1>金融尽调研究</h1>'
        '<div class="lead"><div class="eyebrow">本期复核题　/　股权与时间</div>'
        '<h2>“截至 2024 年 3 月 31 日，股东持股 75%。”这句话能签吗？</h2>'
        '<p>两项信息都能在接口里找到，却分属不同年份的记录。顺着一笔续贷，查看客户经理怎样核对来源、补证和签字。</p>'
        '<p><a href="#doc-综合研究报告">读综合报告 →</a> <a href="#doc-Sayari接口与界面互证">对照接口原例</a> <a href="#doc-验证实验设计">22 行复算</a></p></div>'
        '<div class="chips">' + ''.join(f'<a class="pill" href="#doc-{k}">{k}</a>' for k in ("能力地图","全局架构与元模型","六视角研究矩阵","Sayari教程视频逐条拆解","实体消歧的技术证据","证据来源","研究周报")) + '</div>'
        f'<p class="muted">8 组 · 9 家厂商 · {len(topics)} 个专题 · {len(rounds)} 篇研读　｜　A 接口　B 文档及案例　C 画面　横线表示缺证。标记只说明资料来源。</p>'
        '<div class="bar"><input id="q" aria-label="搜索" placeholder="搜索竞品、类别、借鉴点">'
        '<span class="muted" id="status" aria-live="polite"></span></div>'
        f'<div class="grid">{"".join(grid)}</div></section>')

    # ---- card detail sections ----
    card_sections = []
    with open('data/功能条目.csv', encoding='utf-8-sig', newline='') as stream:
        related = list(csv.DictReader(stream))
    for c in cards:
        links = ''.join(f'<a class="pill" href="#{r["编号"]}">{r["编号"]} {esc(r["功能"])}</a> ' for r in related if r['组']==c['编号'])
        dims = "".join(dim_html(c, k, l) for k, l in DIMS)
        card_sections.append(
            f'<section class="view" id="c-{esc(c["编号"])}">'
            '<div class="back"><a class="pill" href="#vendors">← 厂商列表</a></div>'
            f'<div class="eyebrow">{esc(c["区域"])}　/　{esc(c["类别"])}</div>'
            f'<div class="detail-head"><h1>{esc(c["竞品"])}</h1>'
            f'<span class="ev">证据 {esc(c["证据等级"])}</span></div>'
            f'<p>{esc(c["卡片一句话"])} · {esc(c["证据编号"])}</p><p class="muted">A 接口　B 文档及案例　C 画面　横线表示缺证。图中标记不作评分。</p>'
            f'<div class="chips">{links}</div><div class="dims">{dims}</div>'
            f'<div class="panel"><h3>最值得借鉴</h3><p>{esc(c["最值得借鉴"])}</p></div>'
            f'<div class="panel"><h3>待复核的问题</h3><p>{esc(c["与我方差距"])}</p></div>'
            '<div class="panel"><h3>来源与研读</h3>'
            f'<p><a target="_blank" rel="noopener" href="{esc(c["来源"])}">{esc(c["来源"])} ↗</a></p>'
            f'<a class="pill" href="#doc-{esc(c["研读key"])}">查看研读 · {esc(c["竞品"])} →</a></div></section>')

    # ---- doc sections ----
    doc_sections = []
    for (kind, k, p), html in zip(meta, html_list):
        extra = '' if k == "综合研究报告" else ' <a class="pill" href="#doc-综合研究报告">综合研究报告</a>'
        doc_sections.append(
            f'<section class="view" id="doc-{esc(k)}"><article>'
            f'<div class="back"><a class="pill" href="#view-home">← 功能与截图</a>{extra}</div>'
            f'{html}</article></section>')

    main_html = feature_views + home + "".join(card_sections) + "".join(doc_sections)
    out = TEMPLATE.replace("@@NAV@@", nav_html).replace("@@MAIN@@", main_html)
    ids = re.findall(r' id="([^"]+)"',out)
    assert len(ids) == len(set(ids)), "duplicate anchor"
    for ref in re.findall(r' href="#([^"]+)"', out):
        if unquote(ref) not in ids:
            raise ValueError("Unknown route: "+ref)
    (HERE / "index.html").write_text(out, encoding="utf-8")
    print(f"cards={len(cards)} docs={len(docs)} topics={len(topics)} rounds={len(rounds)} html={len(out)}")
finally:
    os.chdir(os_cwd)

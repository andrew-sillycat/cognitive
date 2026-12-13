"""从功能条目与逐图索引构建离线目录。所有文件列都以金融尽调目录为基准。"""
import csv
import hashlib
from collections import defaultdict
from pathlib import Path
from html import escape as e

AREAS = '收件与整理 检索与取证 主体识别 股权与控制 关系分析 材料核验 财务分析 报告与引用 办理与跟踪'.split()


def read(file):
    with open(file, encoding='utf-8-sig', newline='') as f:
        return list(csv.DictReader(f))


def output(file, rows):
    with open(file, 'w', encoding='utf-8-sig', newline='') as f:
        writer = csv.DictWriter(f, fieldnames=list(rows[0]), lineterminator='\n')
        writer.writeheader()
        writer.writerows(rows)


def external(url, title):
    return f'<a target="_blank" rel="noopener" href="{e(url)}">{e(title)} ↗</a>'


def image(p, prefix='', lazy=True):
    path = prefix + p['文件']
    alt = p['图号'] + ' · ' + p['图注']
    loading = 'lazy' if lazy else 'eager'
    return (f'<img loading="{loading}" decoding="async" src="{e(path)}" alt="{e(alt)}" '
            'onerror="this.replaceWith(document.createTextNode(this.alt + &quot; · 本地未附，请查来源&quot;))">')


def options(items):
    return ''.join(f'<option value="{e(k)}">{e(v)}</option>' for k, v in items)


def figure(p, i, count):
    source = external(p['文档'], '来源页')
    if p['原图链接']:
        source += '　' + external(p['原图链接'], '官方图')
    return (f'<figure class="shot" id="{p["图号"]}"><a class="stage" href="{e(p["文件"])}" target="_blank" rel="noopener">'
            + image(p) + f'</a><figcaption><div><b>{i} / {count}　{e(p["图注"])}</b>'
            f'<br>{p["图号"]} · {e(p["类型"])} · {e(p["出处"])} · {e(p["分辨率"])}</div>'
            f'<span>{external(p["文件"],"查看原图")}　{source}</span></figcaption></figure>')


def detail(f, photos, scene, doc):
    key = f['编号']
    images = ''.join(figure(p, j, len(photos)) for j, p in enumerate(photos, 1))
    if len(photos) > 1:
        thumbs = ''.join(f'<a href="#{p["图号"]}" title="{e(p["图注"])}">{image(p)}</a>' for p in photos)
        images += f'<div class="strip" aria-label="切换图片">{thumbs}<small>← → 切图</small></div>'
    if not photos:
        label = '打开课件对应页' if f['状态']=='原文页码' else '查看案例或产品说明'
        images = f'<div class="notice">{f["状态"]} · 未附本地截图　{external(f["参考页"],label)}</div>'
    return f'''<section id="{key}" class="view feature">
    <div class="turn"><a class="return" href="#view-home">← 返回功能列表</a>
    <span><a class="previous" href="#view-home">上一项</a>　<a class="next" href="#view-home">下一项</a></span></div>
    <div class="eyebrow">{key}　/　{e(f["功能域"])}　/　{e(f["厂商"])}　·　{e(f["模块"])}</div>
    <h1>{e(f["功能"])}</h1><p class="question">{e(f["任务"])}</p>
    <div class="viewer">{images}</div>
    <div class="feature-notes"><div><b>可核实的内容</b><p>{e(f["可核实内容与边界"])}</p></div>
    <div><b>工作台设计建议</b><p>{e(f["设计建议"])}</p></div>
    <div><b>建议验收场景 · 待测</b><p>{e(f["验收条件"])}</p></div></div>
    <p class="context"><a href="#doc-{e(doc)}">厂商研读</a><a href="#doc-{e(scene)}">专题 · {e(scene)}</a>
    <a href="#doc-验证实验设计">对照实验</a><a href="研究矩阵.csv" download>研究矩阵 ↓</a></p></section>'''


def gallery(cards):
    entries = read('data/功能条目.csv')
    photos = read('screenshots/截图索引.csv')
    scenes = {s['编号']:s for s in read('六视角.csv')}
    groups = {c['编号']:c for c in cards}
    by_id = {f['编号']:f for f in entries}
    assert len(by_id)==len(entries) and set(AREAS)=={f['功能域'] for f in entries}
    assert len(photos)==len({p['SHA-256'] for p in photos})==len({p['图号'] for p in photos})
    per, counts = defaultdict(list), defaultdict(list)
    for p in photos:
        f = by_id[p['编号']]
        assert all(f[x]==p[x] for x in ('功能域','厂商','功能','模块')), p
        path = Path(p['文件'])
        if (path.parts[:2] != ('data','evidence') or len(path.parts) < 5
                or path.parts[3] != 'screenshots' or '..' in path.parts):
            raise ValueError(f'选图应指向厂商原图目录 {path}')
        if not path.is_file() or hashlib.sha256(path.read_bytes()).hexdigest()!=p['SHA-256']:
            raise ValueError(f'截图校验失败 {path}')
        per[f['编号']].append(p)
    coverage, research, tiles, sections = [], [], [], []
    for f in entries:
        key = f['编号']
        counts[f['功能域']].append(f)
        pics = per[key]
        scene = scenes[f['专题']]
        assert (f['状态']=='已收图') == bool(pics)
        common = {k:f[k] for k in ('编号','功能域','功能','厂商','模块')}
        common.update({'收录数':len(pics), '状态':f['状态'], '参考页':f['参考页'], '详情':'index.html#'+key})
        coverage.append(common)
        item = dict(common, 主专题=scene['场景'], 任务=f['任务'], 画面或文档与边界=f['可核实内容与边界'],
                    工作台建议=f['设计建议'], 建议验收场景=f['验收条件'], 验收状态='待测')
        item.update({'银行设计·'+k:v for k,v in scene.items() if k not in ('编号','场景','证据')})
        research.append(item)
        extra = ' '.join([f['模块'],scene['场景'],f['可核实内容与边界']]+[p['图注']+' '+p['类型']+' '+p['图号'] for p in pics])
        visual = image(pics[0], lazy=len(tiles)>=6) if pics else f'<span>{e(f["模块"])}</span>'
        status = str(len(pics))+' 图' if pics else f['状态']
        tiles.append(f'''<a class="tile" href="#{key}" data-area="{e(f['功能域'])}" data-topic="{f['专题']}"
        data-company="{e(f['厂商'])}" data-kind="{f['状态']}" data-count="{len(pics)}" data-text="{e(extra)}">
        <div class="preview">{visual}</div><div class="tilebody"><div class="meta"><span>{key} · {e(f["功能域"])}</span><span>{status}</span></div>
        <strong>{e(f["功能"])}</strong><p>{e(f["任务"])}</p><small>{e(f["厂商"])}　/　{e(pics[0]["类型"] if pics else f["状态"])}</small></div></a>''')
        sections.append(detail(f,pics,scene['场景'],groups[f['组']]['研读key']))
    output('screenshots/覆盖清单.csv',coverage)
    output('研究矩阵.csv',research)
    companies = list(dict.fromkeys(f['厂商'] for f in entries))
    n = len(entries)
    summary = f'{len(AREAS)} 个功能域　·　{n} 项功能　·　{len(photos)} 张图　·　{len(companies)} 家厂商'
    categories = ''.join(f'<a href="#view-home" data-group="{a}">{a}<small>{len(counts[a])}</small></a>' for a in AREAS)
    side = (f'<a href="#view-home" data-group="">全部功能与截图<small>{n}</small></a>'
            f'<div class="groups">{categories}</div><a href="screenshots/index.html">原图索引<small>{len(photos)} ↗</small></a>')
    home = f'''<section class="view" id="view-home"><div class="eyebrow">金融尽调　/　<span>{summary}</span></div>
    <h1>功能与截图</h1>
    <div class="filters"><input type="search" id="term" aria-label="搜索功能" placeholder="搜功能、图注、厂商或编号">
    <select id="area" aria-label="功能域"><option value="">全部功能域</option>{options((a,a) for a in AREAS)}</select>
    <select id="company" aria-label="厂商"><option value="">全部厂商</option>{options((v,v) for v in companies)}</select>
    <select id="topic" aria-label="专题"><option value="">六个专题</option>{options((k,v["场景"]) for k,v in scenes.items())}</select>
    <select id="kind" aria-label="图片状态"><option value="">全部资料</option>{options((x,x) for x in ("已收图","原文页码","仅文档"))}</select>
    <button id="reset">重置</button></div>
    <div class="summary"><span id="hits" aria-live="polite">{summary}</span>
    <div><a href="screenshots/index.html">逐图浏览 ↗</a>　<a download href="screenshots/覆盖清单.csv">覆盖清单 ↓</a></div></div>
    <div class="catalog">{''.join(tiles)}</div><p hidden id="empty">没有符合条件的功能。可以放宽筛选或重置后再查。</p>
    <p class="muted">教程帧、产品演示和案例标注图均保留出处。原文页码需联网打开。未收图只表示本次材料的范围。</p></section>'''
    indexes(summary,counts,per)
    print(summary)
    return side, home + ''.join(sections)


def indexes(summary, counts, per):
    marker = '<!-- 功能索引由构建图册.py生成 -->'
    path = Path('能力地图.md')
    md = [path.read_text().split(marker)[0].rstrip(), '', marker, '', '## 按功能查界面', '', summary, '',
          '[筛选功能](index.html#view-home) · [原图索引](screenshots/index.html) · [覆盖清单](screenshots/覆盖清单.csv) · [研究矩阵](研究矩阵.csv)',
          '', '编号进入图册详情。数字链接直达本地原图，页码项跳到厂商课件，文档项查阅原始案例。', '']
    nav = '　'.join(f'<a href="#{a}">{a}</a>' for a in AREAS)
    wall = [f'''<!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
    <title>金融尽调 · 原图索引</title><style>body{{font:15px/1.65 system-ui;color:#173443;background:#f3f6f6;max-width:1440px;margin:auto;padding:22px}}a{{color:#00675e;text-underline-offset:4px}}
    .pics{{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(310px,100%),1fr));gap:16px}}figure{{margin:0;background:white;padding:14px;border:1px solid #d8e5e4;border-radius:8px}}
    img{{display:block;width:100%;height:200px;object-fit:contain;background:#edf2f4}}small{{color:#466068}}h2{{border-top:1px solid #ccdcdb;padding-top:18px}}
    nav{{line-height:2}}figcaption{{margin-top:8px}}</style><body id="top"><a href="../index.html">← 筛选功能</a>　<a href="截图索引.csv">截图索引 ↓</a>　<a href="覆盖清单.csv">覆盖清单 ↓</a>
    <h1>按功能查原图</h1><p>{summary}。点击图片看原件，点击图号看功能及其证据。</p><nav>{nav}</nav>''']
    for a in AREAS:
        md += ['### '+a,'','| 功能 | 厂商 | 复核问题 | 图序或文档 |','|---|---|---|---|']
        wall.append(f'<h2 id="{a}">{a}　<small><a href="#top">回页首 ↑</a></small></h2><div class="pics">')
        for f in counts[a]:
            key = f['编号']
            pics = per[key]
            links = ' · '.join(f'[{i}]({p["文件"]})' for i,p in enumerate(pics,1)) or f'[{f["状态"]}]({f["参考页"]})'
            md.append(f'| [{key} {f["功能"]}](index.html#{key}) | {f["厂商"]} | {f["任务"]} | {links} |')
            for p in pics:
                wall.append(f'''<figure><a href="../{e(p["文件"])}">{image(p,'../')}</a>
                <figcaption><a href="../index.html#{p["图号"]}">{p["图号"]}　{e(f["功能"])}</a>
                <br>{e(p["图注"])}<br><small>{e(f["厂商"])} · {p["类型"]} · {external(p["文档"],"出处")}</small></figcaption></figure>''')
            if not pics:
                wall.append(f'<figure><a href="../index.html#{key}">{key}　{f["功能"]}</a><p>{e(f["厂商"])} · {f["状态"]}</p>{external(f["参考页"],f["模块"])}</figure>')
        md.append('')
        wall.append('</div>')
    path.write_text('\n'.join(md))
    Path('screenshots/index.html').write_text('\n'.join(wall)+'</body></html>\n')

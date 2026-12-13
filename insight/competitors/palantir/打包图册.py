"""将图册及数据打成离线阅读包，保留研究结论，不附产品源码。"""
from pathlib import Path
import json, re, sys, zipfile, os, csv, hashlib
from urllib.parse import unquote
out=Path(sys.argv[1]).resolve()
os.chdir(Path(__file__).parent)
html=Path('index.html').read_text()
before,tail=html.split(',docs=',1)
docs,n=json.JSONDecoder().raw_decode(tail)
def local_link(match):
    url,label=match.groups()
    target=unquote(url.split('#')[0])
    if target.startswith('../') or target.endswith(('.py','.go.txt')):
        return label+'（源码未随包附送）'
    return match.group()
for key in docs:
    docs[key]=re.sub(r'<a href="([^"]+)"[^>]*>(.*?)</a>',local_link,docs[key],flags=re.S)
html=before+',docs='+json.dumps(docs,ensure_ascii=False,separators=(',',':')).replace('</','<\\/')+tail[n:]
assert '/Users/' not in html and '../../../core/' not in html
files=[Path('六视角.csv'),Path('研究矩阵.csv')]
files += [Path('全局')/name for name in ('全局视图.html','全局视图.pdf','全局架构.svg','全局元模型.svg','元模型.json')]
files += [p for p in Path('data').iterdir() if p.suffix in ('.csv','.json') or p.name.startswith('研读')]
files += [Path('screenshots')/name for name in ('index.html','截图索引.csv','覆盖清单.csv')]
with Path('screenshots/截图索引.csv').open(encoding='utf-8-sig') as f:
    for r in list(csv.reader(f))[1:]:
        p=Path('screenshots')/r[5]
        assert hashlib.sha256(p.read_bytes()).hexdigest()==r[9]
        files.append(p)
assert len(files)==len(set(files))
with zipfile.ZipFile(out,'w',compression=zipfile.ZIP_DEFLATED) as z:
    z.writestr('Palantir/index.html',html)
    z.writestr('Palantir/先读我.txt','请先完整解压，再双击 index.html。请保留同级文件夹。\n全局架构与元模型可直接阅读 全局/全局视图.pdf。原图见 screenshots/index.html。\n研究结论、Cognitive 对照与模拟测试仅供评审。源码及运行脚本未附送，公开来源需联网。\n截图来自公开资料，版权归原权利人所有，保留各图出处。')
    for p in sorted(files):
        assert not p.is_symlink() and p.resolve().is_relative_to(Path.cwd())
        z.write(p,'Palantir/'+p.as_posix())
with zipfile.ZipFile(out) as z:
    assert z.testzip() is None
    print(out,len(z.namelist()),out.stat().st_size)

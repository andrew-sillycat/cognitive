from pathlib import Path
from urllib.parse import quote
import csv,hashlib,json,subprocess,re,os
os.chdir(Path(__file__).parent)
base=Path('../../reports/2026-12-12-Palantir-功能截图')
def rows(f):
    with open(f,encoding='utf-8-sig',newline='') as fh:
        return list(csv.reader(fh))[1:]
matrix=rows('研究矩阵.csv')
views=rows('六视角.csv')
assert len(matrix)==len(views)==150
for r,v in zip(matrix,views):
    assert v[:3]==[r[0],r[3],r[2]] and all(v[3:9])
    assert v[3:5]+v[7:]==[r[20],r[21],r[22],r[23],r[4],r[18]]
pics=rows(base/'截图索引.csv')
assert len(matrix)==150 and len(pics)==366
records=[]
for r in matrix:
    images=[]
    for x in pics:
        if x[2]!=r[3]:continue
        path=base/x[5]
        assert hashlib.sha256(path.read_bytes()).hexdigest()==x[9]
        images.append([quote(str(path)),x[4] or x[3],x[7],x[6],x[8]])
    assert len(images)==int(r[4])
    records.append([*r,images,*views[len(records)][5:7]])
assert sum(len(r[25]) for r in records)==len(pics)
files=[Path(s+'.md') for s in ['六模块','跨域架构与案例','Cognitive对照','GLOSSARY','属性变更','模型切换','动作执行','工具边界','语义上下文','属性血缘','时间语义','技术洞察','专利地图']]+sorted(Path('专题').glob('*.md'))
rounds=sorted(Path('研读').glob('*.md'))
files+=rounds
texts=[]
for f in files:
    s=f.read_text()
    if f.parent.name in ('专题','研读'):
        s=s.replace('](../','](')
    if f.stem=='技术洞察':
        s=s.replace('](专利地图.md)','](#d/专利地图)')
    texts.append(s)
node="""import {marked} from 'marked';import fs from 'node:fs';
console.log(JSON.stringify(JSON.parse(fs.readFileSync(0,'utf8')).map(s=>marked(s))))"""
html=json.loads(subprocess.check_output(['node','--input-type=module','-e',node],input=json.dumps(texts),text=True,cwd=Path("../../../core")))
docs={}
for f,h in zip(files,html):
    key=f.stem.split('-',1)[-1]
    h=h.replace('href="Cognitive%E5%AF%B9%E7%85%A7.md"','href="#d/Cognitive对照"').replace('href="Cognitive对照.md"','href="#d/Cognitive对照"')
    docs[key]=h
def encode(data):
    return json.dumps(data,ensure_ascii=False,separators=(',',':')).replace('</','<\\/')
template=Path('data/图册模板.html').read_text()
out=template.replace('@@ROUNDS@@',encode([p.stem for p in rounds])).replace('@@TOPICS@@',encode([f.stem.split('-',1)[-1] for f in files if f.parent.name=='专题'])).replace('@@DATA@@',encode(records)).replace('@@DOCS@@',encode(docs))
Path('index.html').write_text(out)
print(len(records),len(pics),len(docs))

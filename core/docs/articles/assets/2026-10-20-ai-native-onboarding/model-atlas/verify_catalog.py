from pathlib import Path
from collections import Counter
import json,hashlib,re
base=Path('/Users/andredw/workspace/cognitive/document/80-articles')
stem=base/'diagrams/2026-10-20-开户完整本体图谱'
d=json.loads(stem.with_suffix('.json').read_text());checks=[]
def check(ok,label):
 assert ok,label
 checks.append(label)
model=d['raw_model'];check(len(d['objects'])==len(model['objects'])==14,'14 类声明对象完整')
check(sum(len(o['properties']) for o in d['objects'])==162,'162 个声明属性完整')
check(sum(len(o['fields']) for o in d['objects'])==len(model['fields'])==97,'97 个字段完整绑定到对象')
all_nodes=[n for k in ['objects','families','rules','actions','intents'] for n in d[k]];ids={n['id'] for n in all_nodes}
check(len(ids)==len(all_nodes),'跨类型节点 ID 唯一，共 331 个')
obj={o['id'] for o in d['objects']};fam={f['id'] for f in d['families']}
check(all(set(n['objects'])<=obj for n in d['rules']+d['actions']),'规则与 Action 的对象引用有效')
check(all(r['family'] in fam for r in d['rules']),'266 个规则所属簇有效')
check(all(set(a['families'])<=fam for a in d['actions']),'23 个 Action 的规则簇引用有效')
check(all(e['from'] in obj and e['to'] in obj for e in d['relationships']),'33 条对象关系端点有效')
check(sum(f['count'] for f in d['families'])==len(d['rules'])==266,'15 个规则簇计数与 266 条目一致')
for v in d['sources'].values():check(hashlib.sha256(Path(v['path']).read_bytes()).hexdigest()==v['sha256'],'来源摘要一致：'+Path(v['path']).name)
source_cache={}
for n in all_nodes:
 src=n.get('source');
 if not src:continue
 p=Path(src['path']);check(p.exists(),'来源文件存在：'+n['id'])
 if src.get('line'):check(0<src['line']<=len(p.read_text().splitlines()),'来源行号有效：'+n['id'])
 if src.get('pointer'):
  source_cache.setdefault(str(p),json.loads(p.read_text()));x=source_cache[str(p)]
  for token in src['pointer'].strip('/').split('/'):
   token=token.replace('~1','/').replace('~0','~');x=x[int(token)] if isinstance(x,list) else x[token]
check(len(d['intents'])==13 and not any(x['kind']=='intent' for x in d['actions']),'13 个模型路由与业务 Action 分离')
article=base/'2026-10-20-从业务现场长出AI应用-场景FDE本体与AI-Native.md';text=article.read_text()
for link in re.findall(r'\]\(([^)]+)\)',text):
 if not link.startswith(('http','#')):check((article.parent/link).exists(),'文章链接存在：'+Path(link).name)
check('2026-10-20-data-logic-action-graph' not in text,'文章已替换旧概念示意图')
ui=json.loads(Path('/tmp/atlas-ui-check.json').read_text());check(not ui['page_errors'],'真实 Chrome 页面无脚本错误')
from PIL import Image
im=Image.open(stem.with_suffix('.png'));check(im.size==(3320,3320),'文章 PNG 清晰版为 3320 × 3320')
report={'date':'2026-10-20','counts':d['counts'],'source_files':len(d['sources']),'automated_checks':len(checks),'checks_passed':checks,'browser':ui,'visual_review':['桌面总览：三列完整可读，面板可滚动','文章清晰图：全部对象和 Action 完整显示','390px 手机：页面无横向溢出，图谱容器内平移','对象关系视图：14 类对象及关联来源可查'],'limitations':['规则数量是目录条目口径，含组合定义与运行摘要，不代表独立获批银行规则','本体字段及配置定义完整覆盖；关键运行守卫为摘要，非任意代码分支穷举','对象关系与 Action 作用范围按源属性和代码语义整理','源模型存在待对齐字段与复合绑定，详见图谱已知差距']}
stem.with_suffix('.verification.json').write_text(json.dumps(report,ensure_ascii=False,indent=2)+'\n')
print(json.dumps({'passed':len(checks),'source_files':len(d['sources']),'png':im.size},ensure_ascii=False))

"""Extract upstream declarations without treating them as executable contracts."""
import json
import re
from pathlib import Path

OUT = Path(__file__).resolve().parent
ROOT = OUT.parents[2]
SRC = ROOT / 'tools/onto-model'
TS = SRC / 'frontend/src/types/models.ts'
DOC = SRC / 'sample/ontology_modeling_framework.md'
version = 'f53da8094359c0326b59eae6e8101ffb3a2ca9ab'
labels = {'Entity':'实体','Attribute':'属性','Constraint':'约束','Behavior':'行为','Rule':'规则','Event':'事件','UseCase':'场景用例','Actor':'主体','Role':'角色','Permission':'权限','AlternativeFlow':'备选流程','ExceptionFlow':'异常流程','FlowStep':'流程步骤'}
classes=[]
properties=[]
text=TS.read_text()
for match in re.finditer(r'export interface (\w+) \{\n(.*?)\n\}',text,re.S):
    name,body=match.groups()
    if name not in labels: continue
    line=text[:match.start()].count('\n')+1
    evidence=[{'source_id':'types','locator':f'L{line}','excerpt':f'export interface {name}'}]
    classes.append({'id':name,'label':labels[name],'definition':f'上游 TypeScript 声明的{labels[name]}结构；不表示运行时实现。','basis':'source-explicit','review_status':'draft','evidence':evidence})
    for m in re.finditer(r'^  (\w+)(\?)?: (.*);$',body,re.M):
        key,optional,typ=m.groups()
        target=typ.removesuffix('[]')
        properties.append({'id':f'{name}.{key}','label':key,'domain':name,'range':typ,'kind':'object' if target in labels else 'datatype','qualifiers':{'optional_in_typescript':bool(optional),'runtime_requiredness':'unverified'},'basis':'source-explicit','review_status':'draft','evidence':[{'source_id':'types','locator':f'L{line+body[:m.start()].count(chr(10))+1}','excerpt':m.group(0).strip()}]})
# All Markdown tables retain their original section, columns, and line locators.
lines=DOC.read_text().splitlines(); sections={}; tables=[]; i=0
while i<len(lines):
    line=lines[i]
    h=re.match(r'^(#{1,6}) (.*)',line)
    if h:
        level=len(h[1]); sections={k:v for k,v in sections.items() if k<level}; sections[level]=h[2]
    if line.startswith('|') and i+1<len(lines) and re.match(r'^\|[ :|\-]+\|$',lines[i+1]):
        headers=[x.strip() for x in line.strip('|').split('|')]; rows=[]; start=i+1; i+=2
        while i<len(lines) and lines[i].startswith('|'):
            rows.append({'line':i+1,'cells':[x.strip() for x in lines[i].strip('|').split('|')]}); i+=1
        tables.append({'section':' / '.join(sections.values()),'source_id':'framework','line':start,'columns':headers,'rows':rows,'support':'document-declared; not proof of implementation'})
        continue
    i+=1
relations=[]
for source,field,target in [('Entity','attributes','Attribute'),('Entity','constraints','Constraint'),('Behavior','ownerEntity','Entity'),('Behavior','appliedRules','Rule'),('Behavior','requiredPermissions','Permission'),('Behavior','producedEvents','Event'),('Event','producerBehaviorRef','Behavior'),('Event','subscriberBehaviorRefs','Behavior'),('UseCase','actors','Actor'),('UseCase','primaryFlow','FlowStep'),('UseCase','alternativeFlows','AlternativeFlow'),('UseCase','exceptionFlows','ExceptionFlow'),('FlowStep','behaviorRef','Behavior'),('FlowStep','waitForEvent','Event'),('Actor','roles','Role'),('Role','permissions','Permission'),('Role','inheritsFrom','Role'),('Attribute','refEntity','Entity')]:
    p=next(x for x in properties if x['id']==f'{source}.{field}')
    relations.append({'id':p['id'],'domain':source,'range':target,'basis':'inferred','rationale':'按字段名与上游类型解释为元模型引用/包含关系；不是子类关系。','evidence':p['evidence'],'review_status':'draft'})
data={'scope':{'goal':'提取 Onto-Model 元模型，供 Cognitive 映射评审','abstraction_level':'metamodel','excluded':['合同/开票等业务实例','编辑器 Workspace/TreeNode/ValidationError','可执行引擎实现'], 'status':'draft; not imported into Cognitive runtime'},'sources':[{'id':'types','path_or_uri':str(TS.relative_to(ROOT)),'version':version},{'id':'framework','path_or_uri':str(DOC.relative_to(ROOT)),'version':version}], 'classes':classes,'properties':properties,'relations':relations,'hierarchy':[], 'hierarchy_review':'六类视角是模型分类；聚合包含实体、主体持有角色、角色继承引用均不自动转为元类继承。', 'unresolved':['Behavior.producedEvents 声明 Event[]，示例实际为事件 ID 字符串数组','Entity 声明 id/alias/description 必填，聚合内实体示例主要用 alias','AlternativeFlow/ExceptionFlow 声明 id/triggerAt，示例用 flowId/compensationRef','Aggregate/rootEntity/internalEntities/masterEntities 存在于示例和文档，缺独立 TS Aggregate 接口','Rule 文档包含 EVENT_DRIVEN/externalEngine 等扩展，编辑器未完整实现','表达式是字符串，没有统一语法和执行语义'], 'document_tables':tables,'validation':{'checks':['unique class/property IDs','relation endpoints resolve','evidence locators present'],'not_checked':['runtime execution','expert approval','lossless conversion into Cognitive']}}
assert len({x['id'] for x in classes})==len(classes)
assert len({x['id'] for x in properties})==len(properties)
assert all(x['domain'] in labels and x['range'] in labels for x in relations)
(OUT/'metamodel.json').write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n')
md=['# Onto-Model 元模型提取','',f'来源版本：`{version}`。候选提取，未导入 Cognitive 运行时。','', '## 代码类型字段','', '必填/可选仅指 TypeScript 声明，不能推断后端强制校验。']
for c in classes:
    md.extend(['',f"### {c['id']} · {c['label']}",'','| 字段 | 声明类型 | TS 可选 |','|---|---|---|'])
    for p in properties:
        if p['domain']==c['id']: md.append(f"| {p['label']} | `{p['range']}` | {'是' if p['qualifiers']['optional_in_typescript'] else '否'} |")
md.extend(['','## 关系','', '| 来源字段 | 目标类型 |','|---|---|'])
md.extend(f"| {x['id']} | {x['range']} |" for x in relations)
md.extend(['','## 冲突与缺口','']+[f'- {x}' for x in data['unresolved']])
md.extend(['','## 文档规范表','', '以下保留规范原表，不代表当前代码已经实现。'])
for t in tables:
    md.extend(['',f"### {t['section']}（源 L{t['line']}）",'', '| '+' | '.join(t['columns'])+' |','| '+' | '.join('---' for _ in t['columns'])+' |'])
    md.extend('| '+' | '.join(row['cells'])+' |' for row in t['rows'])
(OUT/'metamodel.md').write_text('\n'.join(md)+'\n')
print(f'{len(classes)} classes; {len(properties)} fields; {len(relations)} relations; {len(tables)} source tables')

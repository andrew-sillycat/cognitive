from pathlib import Path
from html import escape as esc
import os,json
os.chdir(Path(__file__).parent)
models=[r.split('|') for r in Path('模型.txt').read_text().splitlines()]
edges=[r.split() for r in Path('关系.txt').read_text().splitlines()]
names={r[1]:r[0] for r in models}
assert len(models)==len(names)==40
assert all(a in names and b in names and l in '1?*+' and h in '1?*+' for a,b,v,l,h in edges)
arch=[r.split('|') for r in """来源系统|Source|租赁台账 · 合同原件|输入|M2 · 租约第 3 页
接入与加工|Batch|连接器 · 质量检查 · 映射|集成|记录来源批次 B18
本体与身份|Object|类型 · 关系 · 断言 · 裁决|语义|核对权证后关联 F7
事实与索引|Fact|有效期 · 录入时间 · 血缘|数据|保留旧值与材料版本
对象查询|Context|对象集 · 遍历 · 函数|查询|按时间和权限选取事实
智能体运行环境|Run|LLM · 工具 · 证据核对|推理|无依据时说明无法确认
核验工作台|Answer|对象视图 · 报告 · 助手|应用|展示结论、日期和引文
业务审核人|Principal|查看证据 · 判断是否复核|用户|审核员 U7 确认目标
动作入口|ActionType|参数 · 版本 · 前置条件|动作|提交 F7 的复核申请
授权与审批|Decision|主体 · 用途 · 对象范围|治理|只放行已获准的操作
领域服务|Command|命令去重 · 状态变更 · 事件|执行|用 K17 关联每次尝试
外部派单系统|Receipt|接收申请 · 确认单号|外部|回传工单 W8 的回执""".splitlines()]
def start(title,subtitle,num,h):
 global elements,H
 H=h
 elements=[f'''<svg xmlns="http://www.w3.org/2000/svg" width="1680" height="{h}" viewBox="0 0 1680 {h}" role="img" aria-label="{title}">
<style>text{{font-family:"PingFang SC","Microsoft YaHei",sans-serif;fill:#142f46}}.node:hover rect,.node:focus rect{{stroke:#087f79;stroke-width:3}}.node:focus{{outline:none}}</style>
<defs><marker id="arrow" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto"><path d="M0 0L8 4L0 8Z" fill="#486378"/></marker></defs>
<rect width="100%" height="100%" fill="#f5f8fa"/><path d="M0 0H1680V8H0Z" fill="#107771"/>''']
 text(54,48,'COGNITIVE    /    PALANTIR  研究     •     参考设计',17,'#107771',650)
 text(1626,48,'2026.12.12      /      '+num,17,'#4c6477',550,'end')
 text(54,105,title,42,weight=700)
 text(54,146,subtitle,22,'#486378')
def text(x,y,s,z=19,c='#142f46',weight=450,anchor='start'):
 elements.append(f'<text x="{x}" y="{y}" font-size="{z}" style="fill:{c}" text-anchor="{anchor}" font-weight="{weight}">{esc(s)}</text>')
def rect(x,y,w,h,fill,stroke='none',dash=False):
 elements.append(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="12" fill="{fill}" stroke="{stroke}" stroke-width="1.6" stroke-dasharray="{"7 4" if dash else "none"}"/>')
def line(d,dash=False):
 elements.append(f'<path d="{d}" stroke="#486378" stroke-width="2" stroke-dasharray="{"7 5" if dash else "none"}" marker-end="url(#arrow)" fill="none"/>')
def node(k):
 elements.append(f'<g class="node" data-key="{k}" tabindex="0" role="button" aria-label="{names[k]}">')
def finish(name):
 text(54,H-25,'依据  /  二十轮研究、公开文献与 Cognitive 分段实测     ·     逻辑设计建议，未验证完整生产链路',17,'#526b7f')
 elements.append('</svg>')
 Path(name+'.svg').write_text('\n'.join(elements))
 return '\n'.join(elements)
start('全局架构  /  从合同原件到复核回执','沿箭头阅读三条路径。数据进入本体，助手读取获准的事实，审核人确认后才发起业务变更。','01',1120)
pos=[62,485,908,1331]
labs=['原始材料','候选记录','确认事实','授权结果','附据答复','核验展示','校验请求','批准命令','异步派单']
for j,(title,tag) in enumerate([('01    数据接入与本体构建','源行缺失或身份冲突  →  对应记录转人工核验'),('02    授权查询与决策辅助','每次查询重新授权  /  材料不可用时不推断事实'),('03    业务变更与外部确认','审批拒绝即停止  /  回执超时先按命令编号对账')]):
 y=211+j*235
 text(62,y-16,title,22,'#126961',650)
 text(1618,y-16,tag,18,'#9b4237',500,'end')
 for i in range(4):
  n=4*j+i
  x=pos[3-i if j==1 else i]
  a,k,b,c,d=arch[n]
  ext=n in [0,11]
  node(k)
  rect(x,y,287,149,'#fcece9' if ext else ['#ebf3fc','#e8f6f2','#fff4e5'][j], '#bc695c' if ext else '#b6cbd4',ext)
  text(x+18,y+30,f'{n+1:02d}   /   '+c,16,'#526b7f',600)
  text(x+18,y+67,a,26,weight=700)
  text(x+18,y+101,b,18)
  text(x+18,y+131,d,17,'#496475')
  elements.append('</g>')
  if i<3:
   xx=x-136 if j==1 else x+287
   line(f'M{xx+128 if j==1 else xx+8} {y+82}h{-120 if j==1 else 120}',n==10)
   text(xx+68,y+68,labs[j*3+i],17,'#3e596e',550,'middle')
# 跨行连接在卡片侧边绕行
line('M1619 290H1651V522H1622')
line('M61 525H29V759H58')
line('M1475 837V866H1053V840',True)
text(1264,890,'回传业务回执',17,'#496475',550,'middle')
rect(62,906,1556,133,'#142f46')
for i,(k,title,b) in enumerate([('Release','版本与发布','模型、映射、工具目录一起校验'),('Policy','授权与用途','读取、原件、写入分别判定'),('Trace','审计与追溯','对象版本、引文和回执相互关联'),('Evaluation','评测与恢复','重放旧请求，检查撤权与补证')]):
 x=84+i*388
 node(k);text(x,956,title,22,'#86dbcd',650);text(x,998,b,18,'white');elements.append('</g>')
text(62,1072,'实线为数据或操作方向，虚线为异步消息，红色框为外部系统。跨行转折分别表示读取与人工确认。接口协议待定。',17,'#486378')
a=finish('全局架构')
start('全局元模型  /  定义、事实与执行记录','每行展示一条主要关系。箭头从左向右，两端标明数量。跨行关系在交互版中按节点展开。','02',1658)
lanes=['类型定义','数据接入','业务事实','语义契约','智能体','业务执行','授权治理','证据回放','应用分析','方案交付']
mult={'1':'1','?':'0..1','*':'0..n','+':'1..n'}
for j,lane in enumerate(lanes):
 y=185+j*134
 c=['#eaf2fd','#edf2f6','#e7f6f1','#eaf2fd','#fff3df','#fff3df','#edf2f6','#e7f6f1','#eaf2fd','#edf2f6'][j]
 text(49,y+42,f'{j+1:02d}',17,'#107771',700)
 text(49,y+75,lane,20,weight=650)
 for i in range(4):
  idx=j*4+i
  n,k,fields,d,ex=models[idx]
  x=160+i*401
  node(k);rect(x,y,267,112,c,'#c4d4dd')
  text(x+15,y+29,k,17,'#436578',600)
  text(x+15,y+63,n,24,weight=700)
  text(x+15,y+93,' · '.join(fields.split(',')[:2]),16,'#345367')
  elements.append('</g>')
  if i<3:
   a1,b,v,lo,hi=next(r for r in edges if r[0]==k and r[1]==models[idx+1][1])
   xx=x+267
   line(f'M{xx+6} {y+58}h121')
   text(xx+67,y+42,v,17,'#135e5a',600,'middle')
   text(xx+8,y+84,mult[lo],15);text(xx+126,y+84,mult[hi],15,anchor='end')
text(48,1545,'1  恰好一个       0..1  可选       0..n  零到多个       1..n  至少一个       /       每端的数量以另一端的一个实例为基准。',18,'#426076')
text(48,1588,'跨行示例    属性定义 → 事实断言    ·    工具定义 → 动作类型 → 业务命令    ·    上下文快照 → 事实断言 → 证据',20,'#107771',600)
m=finish('全局元模型')
cards={k:dict(name=n,fields=f.split(','),meaning=d,example=e,group=lanes[i//4]) for i,(n,k,f,d,e) in enumerate(models)}
links=[dict(left=l,right=r,verb=v,leftCount=mult[lc],rightCount=mult[rc]) for l,r,v,lc,rc in edges]
payload=dict(concepts=cards,relations=links)
Path('元模型.json').write_text(json.dumps(payload,ensure_ascii=False,indent=2)+'\n')
mer=['flowchart LR']
for j,title in enumerate(lanes):
 mer+=['  subgraph G'+str(j)+'["'+title+'"]']+['    '+k+'["'+n+' · '+k+'"]' for n,k,*_ in models[j*4:j*4+4]]+['  end']
mer+=['  '+l+' -->|"'+mult[lc]+' '+v+' '+mult[rc]+'"| '+r for l,r,v,lc,rc in edges]
Path('全局元模型.mmd').write_text('\n'.join(mer)+'\n')
page=Path('浏览模板.html').read_text()
Path('全局视图.html').write_text(page.replace('@@ARCH@@',a).replace('@@MODEL@@',m.replace('id="arrow"','id="arrow2"').replace('#arrow','#arrow2')).replace('@@DATA@@',json.dumps(payload,ensure_ascii=False)))

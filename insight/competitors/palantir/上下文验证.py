"""用合成数据捕获全局助手传给模拟模型的 JSON。"""
from pathlib import Path
import csv, json, subprocess, tempfile
root = Path(__file__).resolve().parent
core = root.parents[2] / 'core'
with tempfile.TemporaryDirectory() as tmp:
    overlay = Path(tmp) / 'overlay.json'
    overlay.write_text(json.dumps({'Replace': {
        str(core / 'aip/copilot/context_research_test.go'): str(root / 'data/上下文探针.go.txt')}}))
    p = subprocess.run(['go','test','-overlay',str(overlay),'-count=1','-v',
                        './aip/copilot','-run',
                        '^(TestResearchContext|TestPublishedOntologyAndHistory)$'],
                       cwd=core,stdout=subprocess.PIPE,text=True)
    if p.returncode or p.stdout.count('--- PASS: Test') != 2:
        raise SystemExit(p.stdout)
rows = [line.split('CTX|')[1].split('|') for line in p.stdout.splitlines() if 'CTX|' in line]
raw = dict(line.split('RAW|')[1].split('|',1) for line in p.stdout.splitlines() if 'RAW|' in line)
assert len(rows)==11 and len(raw)==9
with (root/'data/上下文实测.csv').open('w',encoding='utf-8-sig',newline='') as f:
    w=csv.writer(f,lineterminator='\n')
    w.writerow(['场景','追问模型调用数','携带历史轮数','服务结果'])
    w.writerows(rows)
(root/'data/模拟提示词.json').write_text(json.dumps({k:json.loads(v) for k,v in raw.items()},ensure_ascii=False,indent=2)+'\n')

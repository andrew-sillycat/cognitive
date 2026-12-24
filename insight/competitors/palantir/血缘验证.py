"""回读 Supabase 对象和属性证据，另跑场景助手投影测试。"""
from pathlib import Path
import csv, json, subprocess, tempfile
root = Path(__file__).resolve().parent
core = root.parents[2] / 'core'
with tempfile.TemporaryDirectory() as tmp:
    overlay = Path(tmp) / 'overlay.json'
    overlay.write_text(json.dumps({'Replace': {
        str(core / 'foundry/gateway/tool_research_test.go'): str(root / 'data/血缘探针.go.txt')}}))
    p = subprocess.run(['go','test','-overlay',str(overlay),'-count=1','-v',
                        './foundry/gateway','./aip/copilot','-run',
                        '^(TestResearchLineage|TestSceneModelUsesOnePublishedProjectionByExplicitRequest)$'],
                       cwd=core,stdout=subprocess.PIPE,text=True)
    if p.returncode or p.stdout.count('--- PASS: Test') != 2:
        raise SystemExit(p.stdout)
rows = [line.split('LIN|')[1].split('|') for line in p.stdout.splitlines() if 'LIN|' in line]
assert len(rows) == 9
with (root/'data/血缘实测.csv').open('w',encoding='utf-8-sig',newline='') as f:
    w=csv.writer(f,lineterminator='\n')
    w.writerow("场景 步骤 输入材料 报错 回读状态 版本 证据数 含M2 属性查询材料".split())
    w.writerows(rows)

"""对照业务时间查询和附加记录截止时间的研究查询。"""
from pathlib import Path
import csv, json, subprocess, tempfile
root = Path(__file__).resolve().parent
core = root.parents[2] / 'core' / 'ontology'
with tempfile.TemporaryDirectory() as tmp:
    overlay = Path(tmp) / 'overlay.json'
    overlay.write_text(json.dumps({'Replace': {
        str(core / 'store/supabase/time_research_test.go'): str(root / 'data/时态探针.go.txt')}}))
    p = subprocess.run(['go','test','-overlay',str(overlay),'-count=1','-v',
                        './store/supabase','-run',
                        '^(TestResearchTime|TestFactStoreReadsFactAtBusinessTime)$'],
                       cwd=core,stdout=subprocess.PIPE,text=True)
    if p.returncode or p.stdout.count('--- PASS: Test') != 2:
        raise SystemExit(p.stdout)
rows = [line.split('TIME|')[1].split('|') for line in p.stdout.splitlines() if 'TIME|' in line]
assert len(rows) == 10
with (root/'data/时态实测.csv').open('w',encoding='utf-8-sig',newline='') as f:
    w=csv.writer(f,lineterminator='\n')
    w.writerow("阶段 业务日 记录截止日 At结果 双时间对照 一致".split())
    w.writerows(rows)

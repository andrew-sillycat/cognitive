"""复用工作台 HTTP 契约测试，并在临时 overlay 中检查 MCP 动态目录。"""
from pathlib import Path
import csv, json, subprocess, tempfile
root = Path(__file__).resolve().parent
core = root.parents[2] / 'core'
with tempfile.TemporaryDirectory() as tmp:
    overlay = Path(tmp) / 'overlay.json'
    overlay.write_text(json.dumps({'Replace': {
        str(core / 'aip/mcp/tool_research_test.go'): str(root / 'data/工具探针.go.txt')}}))
    p = subprocess.run(['go','test','-overlay',str(overlay),'-count=1','-v',
                        './aip/mcp','./platform/transport','-run',
                        '^(TestResearchTool|TestFunctionModesAndOntologyReadContracts)$'],
                       cwd=core,stdout=subprocess.PIPE,text=True)
    if p.returncode or p.stdout.count('--- PASS: Test') != 2:
        raise SystemExit(p.stdout)
rows = [line.split('CAT|')[1].split('|') for line in p.stdout.splitlines() if 'CAT|' in line]
assert len(rows) == 6
with (root/'data/工具实测.csv').open('w',encoding='utf-8-sig',newline='') as f:
    w=csv.writer(f,lineterminator='\n')
    w.writerow(['阶段','工具数量','动态工具名'])
    w.writerows(rows)
print('工作台与工具目录验证通过')

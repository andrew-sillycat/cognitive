"""通过 Go overlay 运行研究探针，不写入产品源码或生产数据库。"""
from pathlib import Path
import csv, json, subprocess, tempfile
root = Path(__file__).resolve().parent
core = root.parents[2]/'core'
with tempfile.TemporaryDirectory() as tmp:
    overlay = Path(tmp)/'overlay.json'
    replacements = {str(core/'aip'/pkg/'action_research_test.go'): str(root/'data'/file)
                    for pkg, file in [('capability','动作探针.go.txt')]}
    overlay.write_text(json.dumps({'Replace':replacements}))
    p = subprocess.run(['go','test','-overlay',str(overlay),'-count=1','-v',
                        './aip/capability','-run',
                        '^TestResearchAction$'],cwd=core,stdout=subprocess.PIPE,text=True)
    if p.returncode:
        raise SystemExit(p.stdout)

def write(marker, name, header, expected):
    rows=[l.split(marker,1)[1].split('|',len(header)-1) for l in p.stdout.splitlines() if marker in l]
    assert len(rows)==len(set(tuple(r[:2]) for r in rows))==expected
    with (root/'data'/name).open('w',encoding='utf-8-sig',newline='') as f:
        w=csv.writer(f,lineterminator='\n')
        w.writerow(header)
        w.writerows(rows)
    print(name,len(rows))
write('ACT|','动作实测.csv',['场景','次数','沿用首次运行ID','运行状态','规则数','本次运行累计日志','日志状态','响应日志数'],10)

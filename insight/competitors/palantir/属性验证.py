"""通过 Go overlay 运行研究探针，不写入产品源码或生产数据库。"""
from pathlib import Path
import csv, json, subprocess, tempfile
root = Path(__file__).resolve().parent
core = root.parents[2]/'core'
with tempfile.TemporaryDirectory() as tmp:
    overlay = Path(tmp)/'overlay.json'
    replacements = {str(core/'foundry'/pkg/'impact_research_test.go'): str(root/'data'/file)
                    for pkg, file in [('ontologydesign','属性变更探针.go.txt'),('gateway','必填值探针.go.txt')]}
    overlay.write_text(json.dumps({'Replace':replacements}))
    p = subprocess.run(['go','test','-overlay',str(overlay),'-count=1','-v',
                        './foundry/ontologydesign','./foundry/gateway','-run',
                        '^TestResearch(PropertyImpact|RequiredValues)$'],cwd=core,stdout=subprocess.PIPE,text=True)
    if p.returncode:
        raise SystemExit(p.stdout)

def write(marker, name, header, expected):
    rows=[l.split(marker,1)[1].split('|',len(header)-1) for l in p.stdout.splitlines() if marker in l]
    assert len(rows)==len(set(tuple(r[:-2]) for r in rows))==expected
    with (root/'data'/name).open('w',encoding='utf-8-sig',newline='') as f:
        w=csv.writer(f,lineterminator='\n')
        w.writerow(header)
        w.writerows(rows)
    print(name,len(rows))
write('RESULT|','属性变更实测.csv',['场景','操作','修订号增量','服务返回'],32)
write('CHECK|','必填值实测.csv',['输入','ValidateEntity','validateProps'],5)

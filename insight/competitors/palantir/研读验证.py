"""按轮次运行隔离测试，保留测试名与观测结果，省略耗时和临时路径。"""
import json, subprocess, sys, tempfile
from pathlib import Path
root=Path(__file__).resolve().parent
core=root.parents[2]/'core'
cases={
'09':('foundry/gateway','ResearchIdentity'),
'10':('foundry/ontologydesign','StructDraftLifecycle|NestedStructReferencesAndCycles|DraftRejectsBadChangesAndDependencies'),
'11':('ontology/conflict','ConflictResolution_.*'),
'12':('platform/transport','HandleInstanceGraphTimeline.*|SchemaGraphDefinitionProjection'),
'13':('platform/transport','FactoryEvidenceUsesVerifiedFactoryPermission|FactoryWorkspaceAndCognitionRoutesUseVerifiedPermissions'),
'14':('aip/capability','UndeclaredAction_.*|DeclaredAction_.*|RuntimeActionGating'),
'15':('aip/copilot','SceneModelUsesOnePublishedProjectionByExplicitRequest|PublishedOntologyAndHistory'),
'16':('aip/copilot','ConcurrentTurnAndCancelledReply|BoundedRecentTurns'),
'17':('foundry/snapshot','Compat_.*|T025_.*'),
'21':('cmd/cognitive','ResearchMetric')}
probes={'09':('research_id_test.go','身份探针.go.txt'),
        '21':('research_metric_test.go','指标探针.go.txt')}
for n in sys.argv[1:] or cases:
    pkg,pattern=cases[n]
    with tempfile.TemporaryDirectory() as tmp:
        overlay=Path(tmp)/'overlay.json'
        replace={}
        if n in probes:
            filename,probe=probes[n]
            source=core/pkg/filename
            if source.exists():
                raise SystemExit(f'拒绝覆盖已有测试 {source}')
            replace[str(source)]=str(root/'data'/probe)
        overlay.write_text(json.dumps({'Replace':replace}))
        p=subprocess.run(['go','test','-overlay',str(overlay),'-count=1','-v','.','-run','^Test('+pattern+')$'],cwd=core/pkg,stdout=subprocess.PIPE,text=True)
        lines=[]
        for line in p.stdout.splitlines():
            if n=='21' and ': LTV ' in line:
                lines.append(line.split(': ',1)[1])
            elif line.startswith('--- PASS: Test') or ('ID ' in line and 'equal=' in line) or 'CLUSTER ' in line:
                lines.append(line.strip().split(' (')[0])
        if p.returncode or not any(l.startswith('--- PASS: Test') for l in lines):raise SystemExit(p.stdout)
        (root/'data'/f'研读{n}.txt').write_text(pkg+'\n'+'\n'.join(lines)+'\n')
        print(n,len(lines))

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
'17':('foundry/snapshot','Compat_.*|T025_.*')}
for n in sys.argv[1:] or cases:
    pkg,pattern=cases[n]
    with tempfile.TemporaryDirectory() as tmp:
        overlay=Path(tmp)/'overlay.json'
        overlay.write_text(json.dumps({'Replace':{str(core/pkg/'research_id_test.go'):str(root/'data/身份探针.go.txt')} if n=='09' else {}}))
        p=subprocess.run(['go','test','-overlay',str(overlay),'-count=1','-v','.','-run','^Test('+pattern+')$'],cwd=core/pkg,stdout=subprocess.PIPE,text=True)
        lines=[l.strip().split(' (')[0] for l in p.stdout.splitlines() if l.startswith('--- PASS: Test') or 'ID ' in l and 'equal=' in l or 'CLUSTER ' in l]
        if p.returncode or not lines:raise SystemExit(p.stdout)
        (root/'data'/f'研读{n}.txt').write_text(pkg+'\n'+'\n'.join(lines)+'\n')
        print(n,len(lines))

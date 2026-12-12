// Keep negative bounds and three-state evaluation covered after sharing the editor.
import assert from 'node:assert/strict';
import fs from 'node:fs';
import vm from 'node:vm';
const sandbox={window:{},document:{readyState:'loading',addEventListener(){}},console};
vm.createContext(sandbox);
for(const file of ['logic-fixture.js','logic-workbench.js'])vm.runInContext(fs.readFileSync(new URL(file,import.meta.url),'utf8'),sandbox);
const {normalize,semanticTab,governanceGap,dryStatusLabel,evaluateRules}=sandbox.window.CognitiveLogicWorkbench;
const logics=sandbox.window.CognitiveLogicFixtures;
assert.ok(logics.length>=6);
for(const l of logics){
  for(const field of ['prohibitions','boundaries','reviewWhen','exclusiveWith'])assert.ok(Array.isArray(l[field]),`${l.id}.${field}`);
  assert.ok(Array.isArray(l.retrieval.cues));assert.equal(typeof l.stage.no,'number');
}
const bounded=logics.find(l=>l.prohibitions.length),html=semanticTab(normalize(bounded,true));
for(const text of ['禁止推理','边界与反例','转人工条件','何时被召回','流水线段','互斥事理','线索命中只决定'])assert.ok(html.includes(text),text);
assert.ok(html.includes(bounded.prohibitions[0]));
const gap={...normalize(bounded,true),prohibitions:[],reviewWhen:[]};
assert.equal(governanceGap(gap).length,2);assert.equal(governanceGap(normalize(bounded,true)).length,0);
assert.ok(semanticTab(gap).includes('智能裁决没有负向下界'));
assert.equal(dryStatusLabel('review'),'转人工');assert.equal(dryStatusLabel('unknown'),'转人工');assert.equal(dryStatusLabel('unmatched'),'未命中');
const rule={rules:[{fact:'Task.days',operator:'gt',value:'7'}],evidence:['source'],thenValue:'{"risk":"high"}'};
assert.equal(evaluateRules(rule,{'Task.days':8},'quoted evidence').status,'matched');
assert.equal(evaluateRules(rule,{'Task.days':8},'').status,'review','missing evidence must not silently pass');
assert.equal(evaluateRules(rule,{},'evidence').status,'review','missing input is undecidable');
assert.equal(evaluateRules(rule,{'Task.days':'abc'},'evidence').status,'review','invalid numeric input is undecidable');
assert.equal(evaluateRules(rule,{'Task.days':3},'evidence').status,'unmatched');
assert.equal(evaluateRules({...rule,complexCondition:true},{'Task.days':8},'evidence').status,'review','do not flatten ANY / NOT into ALL');
const injected=semanticTab({...normalize(bounded,true),intent:'<script>alert(1)</script>'});
assert.ok(!injected.includes('<script>'));assert.ok(injected.includes('&lt;script&gt;'));
const source=fs.readFileSync(new URL('./logic-workbench.js',import.meta.url),'utf8');
assert.ok(source.includes('未声明「禁止推理」的智能裁决同样不算就绪'));
assert.ok(source.includes('为什么转人工'));
console.log('verify-logic-negative-bounds: OK');

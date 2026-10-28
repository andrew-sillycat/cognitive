import assert from 'node:assert/strict';
import fs from 'node:fs';
import vm from 'node:vm';

const html = fs.readFileSync(new URL('./business-logic-builder.html', import.meta.url), 'utf8');
const catalogHtml = fs.readFileSync(new URL('./business-logic.html', import.meta.url), 'utf8');
const evaluationHtml = fs.readFileSync(new URL('./capability-evaluation.html', import.meta.url), 'utf8');
const scripts = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)];
assert.ok(scripts.length, 'business-logic-builder.html must contain an inline script');

class FakeClassList {
  constructor(owner) { this.owner = owner; }
  add(...names) { this.owner.className = [...new Set(`${this.owner.className} ${names.join(' ')}`.trim().split(/\s+/))].join(' '); }
  remove(...names) { this.owner.className = this.owner.className.split(/\s+/).filter(name => !names.includes(name)).join(' '); }
  toggle(name, force) {
    const enabled = force ?? !this.owner.className.split(/\s+/).includes(name);
    enabled ? this.add(name) : this.remove(name);
    return enabled;
  }
}

class FakeElement {
  constructor() {
    this.value = '';
    this.textContent = '';
    this.innerHTML = '';
    this.className = '';
    this.dataset = {};
    this.style = {};
    this.classList = new FakeClassList(this);
  }
  append() {}
  focus() {}
  remove() {}
  querySelector() { return new FakeElement(); }
}

const elements = new Map();
const storage = new Map();
const document = {
  body: new FakeElement(),
  createElement: () => new FakeElement(),
  getElementById(id) {
    if (!elements.has(id)) elements.set(id, new FakeElement());
    return elements.get(id);
  },
  querySelector(selector) {
    if (selector === 'input[name="template"]:checked') return Object.assign(new FakeElement(), { value: 'blank' });
    return null;
  },
  querySelectorAll: () => [],
};
const localStorage = {
  getItem: key => storage.has(key) ? storage.get(key) : null,
  setItem: (key, value) => storage.set(key, String(value)),
};
const context = vm.createContext({
  console,
  document,
  localStorage,
  location: { search: '', href: 'file:///business-logic-builder.html' },
  URL,
  URLSearchParams,
  Date,
  JSON,
  Math,
  setTimeout: callback => { callback(); return 1; },
});

vm.runInContext(scripts.at(-1)[1], context, { filename: 'business-logic-builder.inline.js' });

const evaluationScripts = [...evaluationHtml.matchAll(/<script>([\s\S]*?)<\/script>/g)];
const evaluationContext = vm.createContext({
  console,
  document,
  localStorage,
  location: { search: '', href: 'file:///capability-evaluation.html' },
  URL,
  URLSearchParams,
  Date,
  JSON,
  Math,
  setTimeout: callback => { callback(); return 1; },
});
vm.runInContext(evaluationScripts.at(-1)[1], evaluationContext, { filename: 'capability-evaluation.inline.js' });
const goalRevision = vm.runInContext(`intentRevision('目标')`, evaluationContext);
assert.equal(vm.runInContext(`intentState({intent_snapshot:'目标',intent_revision:'intent@fake'},[{id:'base',role:'baseline',intent_revision:'intent@fake'},{id:'candidate',role:'candidate',intent_revision:'intent@fake'}]).aligned`, evaluationContext), false);
assert.equal(vm.runInContext(`intentState({intent_snapshot:'目标',intent_revision:'${goalRevision}'},[{id:'base',role:'baseline',intent_revision:'${goalRevision}'},{id:'candidate',role:'candidate',intent_revision:'${goalRevision}'}]).aligned`, evaluationContext), true);
assert.equal(vm.runInContext(`releaseGateState({logic_ref:'logic://probe',intent_snapshot:'目标',intent_revision:'${goalRevision}',dataset:{snapshot:'data@1'},evalset:'eval@1',serviceVersions:[{id:'base',role:'baseline',intent_revision:'${goalRevision}',accuracy:90,evidence:95,refusal:95,p50:1,p95:2,cost:1,action:100,security:100},{id:'candidate',role:'candidate',intent_revision:'${goalRevision}',accuracy:80,evidence:95,refusal:95,p50:1,p95:2,cost:1,action:100,security:100}],report:{kind:'service',logic_ref:'logic://probe',intent_revision:'${goalRevision}',dataset:'data@1',evalset:'eval@1',versions:[{id:'base'},{id:'candidate'}]}}).ready`, evaluationContext), false);
storage.set('cognitive-logic-definitions-v1', JSON.stringify([{logic_ref:'logic://probe',intent:'最新目标',intent_revision:vm.runInContext(`intentRevision('最新目标')`, evaluationContext)}]));
const frozenProject = vm.runInContext(`normalizeProject({id:'frozen',logic_ref:'logic://probe',intent_snapshot:'目标',intent_revision:'${goalRevision}',dataset:{id:'d',snapshot:'s',records:1,split:'all'},evalset:'e',logicVersions:[{id:'lb',role:'baseline',intent_revision:'${goalRevision}'},{id:'lc',role:'candidate',intent_revision:'${goalRevision}'}],serviceVersions:[{id:'sb',role:'baseline',intent_revision:'${goalRevision}'},{id:'sc',role:'candidate',intent_revision:'${goalRevision}'}]})`, evaluationContext);
assert.equal(frozenProject.intent_snapshot, '目标', 'Reopening an Eval must preserve its frozen Intent snapshot');
assert.equal(frozenProject.intent_revision, goalRevision);
assert.equal(vm.runInContext(`normalizeProject({id:'incomplete',dataset:{id:'d',snapshot:'s'},logicVersions:[],serviceVersions:[]}).serviceVersions.length>=2`, evaluationContext), true);
storage.delete('cognitive-logic-definitions-v1');

const revisionSource = source => source.match(/function intentRevision\(value\)\{[^\n]+?\}/)?.[0];
const revisionProbe = '同一段 Intent 必须在所有页面获得相同 Revision';
const revisionVectors = [
  ['', 'intent@missing'],
  ['   ', 'intent@missing'],
  ['ASCII intent', 'intent@9dd23836'],
  ['中文目标', 'intent@fbdb845a'],
  ['line1\nline2', 'intent@42270570'],
  ['😀', 'intent@0650a71f'],
];
const revisionImplementations = [['builder', value => vm.runInContext(`intentRevision(${JSON.stringify(value)})`, context)]];
for (const [name, source] of [['catalog', catalogHtml], ['evaluation', evaluationHtml]]) {
  const implementation = revisionSource(source);
  assert.ok(implementation, `${name} must define intentRevision`);
  revisionImplementations.push([name, value => vm.runInNewContext(`${implementation}; intentRevision(${JSON.stringify(value)})`)]);
}
for (const [value, expected] of revisionVectors) {
  for (const [name, revision] of revisionImplementations) assert.equal(revision(value), expected, `${name} Intent Revision mismatch for ${JSON.stringify(value)}`);
}
const builderRevision = revisionImplementations[0][1](revisionProbe);

const catalogStorage = new Map();
const catalogLocalStorage = {
  getItem: key => catalogStorage.has(key) ? catalogStorage.get(key) : null,
  setItem: (key, value) => catalogStorage.set(key, String(value)),
};
const catalogLocation = { search: '', href: 'file:///business-logic.html' };
const catalogContext = vm.createContext({
  console,
  document,
  localStorage: catalogLocalStorage,
  location: catalogLocation,
  URL,
  URLSearchParams,
  Date,
  JSON,
  Math,
  setTimeout: callback => { callback(); return 1; },
});
const catalogScripts = [...catalogHtml.matchAll(/<script>([\s\S]*?)<\/script>/g)];
vm.runInContext(catalogScripts.at(-1)[1], catalogContext, { filename: 'business-logic.inline.js' });
document.getElementById('createName').value = '测试分派逻辑';
document.getElementById('createNamespace').value = 'business';
document.getElementById('createIntent').value = revisionProbe;
document.getElementById('createPath').value = '/业务构建/共享逻辑';
vm.runInContext('createLogic()', catalogContext);
const createdDefinition = JSON.parse(catalogStorage.get('cognitive-logic-definitions-v1')).at(0);
assert.equal(createdDefinition.intent, revisionProbe);
assert.equal(createdDefinition.intent_revision, builderRevision);
assert.match(catalogLocation.href, /intent=/);
assert.match(catalogLocation.href, /intent_revision=intent%40/);

assert.equal(vm.runInContext('llmIntentState(newLlm()).kind', context), 'missing');
vm.runInContext(`
  logicIntent = '根据工单内容与部门职责，给出有证据、可人工复核的分派建议。';
  document.getElementById('logicIntent').value = logicIntent;
  globalThis.contractBlock = newLlm();
  contractBlock.description = '形成分派建议';
  contractBlock.systemPrompt = '依据输入形成分派建议。';
  contractBlock.taskPrompt = '工单：/input';
  contractBlock.outputName = 'routing_decision';
  contractBlock.outputType = 'String';
  blocks = [contractBlock];
  functionOutput = {name:'result', type:'String', source:'routing_decision', description:'可复核的分派建议'};
`, context);

assert.equal(vm.runInContext('llmIntentState(newLlm()).kind', context), 'unaligned');
assert.equal(vm.runInContext('llmIntentState(contractBlock).kind', context), 'unaligned');
assert.ok(vm.runInContext(`validation().includes('Use LLM Prompt 未与当前 Intent 对齐')`, context));
vm.runInContext('confirmLlmPromptAlignment(contractBlock.id)', context);
assert.equal(vm.runInContext('llmIntentState(contractBlock).kind', context), 'aligned');
const firstIntentRevision = vm.runInContext('intentRevision()', context);

vm.runInContext(`onIntentChange('根据工单内容、部门职责和当前负载，给出有证据、可人工复核的分派建议。')`, context);
assert.equal(vm.runInContext('llmIntentState(contractBlock).kind', context), 'drift');
vm.runInContext('runPreview()', context);
assert.equal(storage.has('cognitive-logic-preview-runs-v1'), false, 'Preview must be blocked while Intent drifts');

vm.runInContext('alignLlmPrompt(contractBlock.id)', context);
assert.equal(vm.runInContext('llmIntentState(contractBlock).kind', context), 'aligned');
assert.notEqual(vm.runInContext('intentRevision()', context), firstIntentRevision);
const semanticRevision = vm.runInContext('implementationRevision()', context);
vm.runInContext("updateBlock(contractBlock.id,'model','gpt-5-mini')", context);
assert.equal(vm.runInContext('llmIntentState(contractBlock).kind', context), 'edited');
assert.ok(vm.runInContext(`validation().includes('Use LLM Prompt 在对齐后被修改，需重新确认')`, context));
vm.runInContext('runBulk()', context);
assert.equal(vm.runInContext(`bulkCases.every(item=>item.status==='ready')`, context), true, 'Bulk test must be blocked while LLM contract is edited');
vm.runInContext('confirmLlmPromptAlignment(contractBlock.id)', context);
assert.equal(vm.runInContext('llmIntentState(contractBlock).kind', context), 'aligned');
const alignedRevision = vm.runInContext('implementationRevision()', context);
assert.notEqual(alignedRevision, semanticRevision, 'Model changes must change Implementation Revision');
vm.runInContext('contractBlock.collapsed=true; confirmLlmPromptAlignment(contractBlock.id)', context);
assert.equal(vm.runInContext('implementationRevision()', context), alignedRevision, 'UI state and alignment timestamps must not change Implementation Revision');
assert.equal(vm.runInContext('validation().length', context), 0);

vm.runInContext('saveImplementation()', context);
const implementation = JSON.parse(storage.get('cognitive-logic-implementation-drafts-v1')).at(-1);
const definition = JSON.parse(storage.get('cognitive-logic-definitions-v1')).at(-1);
assert.equal(implementation.intent_snapshot, definition.intent);
assert.equal(implementation.intent_revision, definition.intent_revision);
assert.equal(implementation.runtime_contract.tool_description_source, 'LogicDef.Intent');
assert.equal(implementation.runtime_contract.reasoning_system_prompt_source, 'LogicDef.Intent');
assert.equal(implementation.block_graph.blocks[0].intentAnchor.intent_revision, implementation.intent_revision);
assert.equal(implementation.contract_ready, true);
assert.equal(implementation.release_ready, false, 'A structurally valid draft is not release-ready without a current Eval');

vm.runInContext('generateEvals(); confirmGeneratedEvals()', context);
const evalSuite = JSON.parse(storage.get('cognitive-logic-evals-v1')).at(0);
assert.equal(evalSuite.intent_revision, implementation.intent_revision);
assert.equal(evalSuite.intent_snapshot, implementation.intent_snapshot);
assert.equal(evalSuite.oracle.type, 'intent_satisfaction');
assert.equal(evalSuite.implementation_revision, vm.runInContext('implementationRevision()', context));
assert.equal(evalSuite.output_contract_revision, vm.runInContext('outputContractRevision()', context));
assert.deepEqual(evalSuite.case_blueprints.map(item => item.kind), ['goal', 'boundary', 'refusal']);
assert.equal(evalSuite.status, 'pending');
vm.runInContext("functionOutput.description='已变更的输出契约'", context);
assert.equal(vm.runInContext('evalSuiteMatchesCurrent()', context), false, 'Output Contract changes must invalidate Eval');
vm.runInContext("functionOutput.description='可复核的分派建议'", context);
assert.equal(vm.runInContext('evalSuiteMatchesCurrent()', context), true);
vm.runInContext('publishLogic()', context);
assert.equal(storage.has('cognitive-logic-releases-v1'), false, 'Generating cases alone must not allow publish');
vm.runInContext('runEvalSuite()', context);
assert.equal(vm.runInContext('evalSuitePassesCurrent()', context), true);

vm.runInContext('publishLogic()', context);
const release = JSON.parse(storage.get('cognitive-logic-releases-v1')).at(0);
const publishedImplementation = JSON.parse(storage.get('cognitive-logic-implementation-drafts-v1')).at(-1);
const publishedDefinition = JSON.parse(storage.get('cognitive-logic-definitions-v1')).at(-1);
assert.equal(release.intent_revision, evalSuite.intent_revision);
assert.equal(release.implementation_revision, evalSuite.implementation_revision);
assert.equal(release.eval_suite_id, evalSuite.id);
assert.equal(publishedImplementation.publish_status, 'published');
assert.equal(publishedDefinition.publish_status, 'published');

const reloadElements = new Map();
const reloadDocument = {
  ...document,
  body: new FakeElement(),
  getElementById(id) {
    if (!reloadElements.has(id)) reloadElements.set(id, new FakeElement());
    return reloadElements.get(id);
  },
};
const reloadContext = vm.createContext({
  console,
  document: reloadDocument,
  localStorage,
  location: { search: '?logic_ref=logic%3A%2F%2Fdraft%2Funnamed&from=demo&template=rag', href: 'file:///business-logic-builder.html' },
  URL,
  URLSearchParams,
  Date,
  JSON,
  Math,
  setTimeout: callback => { callback(); return 1; },
});
vm.runInContext(scripts.at(-1)[1], reloadContext, { filename: 'business-logic-builder.reload.inline.js' });
assert.equal(vm.runInContext('blocks.length', reloadContext), 1, 'Reopening a saved sample must not reload its template');
assert.equal(vm.runInContext('blocks[0].kind', reloadContext), 'llm');
assert.equal(vm.runInContext('evalSuite.id', reloadContext), evalSuite.id, 'Saved Eval Suite must be restored');

console.log('Logic Intent contract verification passed');

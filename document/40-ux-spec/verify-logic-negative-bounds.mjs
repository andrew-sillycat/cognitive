// 校验「逻辑定义」目录页真的渲染出负向下界与三态，而不只是数据里有字段。
// 契约：禁止推理 / 边界与反例 / 转人工条件 / 何时被召回 四块必须出现在业务定义 tab；
// 缺负向下界的 Logic 必须带治理缺口标；试跑结果必须能表达"转人工"。
import assert from 'node:assert/strict';
import fs from 'node:fs';
import vm from 'node:vm';

const html = fs.readFileSync(new URL('./business-map-logic.html', import.meta.url), 'utf8');
const scripts = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)];
assert.ok(scripts.length, 'business-map-logic.html must contain an inline script');

class FakeClassList {
  constructor(o) { this.o = o; }
  add(...n) { this.o.className = [...new Set(`${this.o.className} ${n.join(' ')}`.trim().split(/\s+/))].join(' '); }
  remove(...n) { this.o.className = this.o.className.split(/\s+/).filter(x => !n.includes(x)).join(' '); }
  contains(n) { return this.o.className.split(/\s+/).includes(n); }
}

class FakeElement {
  constructor(id) {
    this.id = id; this.value = ''; this.textContent = ''; this.innerHTML = '';
    this.className = ''; this.dataset = {}; this.style = {};
    this.classList = new FakeClassList(this);
  }
  scrollIntoView() {}
  querySelector() { return new FakeElement('q'); }
}

const elements = new Map();
const defaults = { q: '', statusFilter: 'all', sourceFilter: 'all', gapFilter: 'all', groupBy: 'ability' };
function el(id) {
  if (!elements.has(id)) {
    const e = new FakeElement(id);
    if (id in defaults) e.value = defaults[id];
    elements.set(id, e);
  }
  return elements.get(id);
}

const sandbox = {
  document: { getElementById: el, querySelector: () => new FakeElement('body') },
  localStorage: { getItem: () => '[]', setItem: () => {} },
  location: { search: '', href: '' },
  URLSearchParams, console, setTimeout: fn => fn(),
};
vm.createContext(sandbox);
// const/let 声明不会挂到 sandbox 全局上，末尾显式导出被测符号。
const exportTail = `
globalThis.__spec = { LOGICS, semanticTab, governanceGap, dryStatusLabel, assuranceTab };
`;
vm.runInContext(scripts.map(s => s[1]).join('\n') + exportTail, sandbox);
const spec = sandbox.__spec;
Object.assign(sandbox, spec);

const LOGICS = spec.LOGICS;
assert.ok(Array.isArray(LOGICS) && LOGICS.length >= 6, 'LOGICS fixture must be present');

// 1) 每条 Logic 都必须声明负向下界的四个字段（结构在，值可空但字段不能缺）。
for (const l of LOGICS) {
  for (const field of ['prohibitions', 'boundaries', 'reviewWhen', 'exclusiveWith']) {
    assert.ok(Array.isArray(l[field]), `${l.id}.${field} must be an array`);
  }
  assert.ok(l.retrieval && Array.isArray(l.retrieval.cues), `${l.id}.retrieval.cues must be an array`);
  assert.ok(l.stage && typeof l.stage.no === 'number', `${l.id}.stage must declare a pipeline position`);
}

// 2) 业务定义 tab 必须真的渲染出四块负向/召回内容。
const withBounds = LOGICS.find(l => l.prohibitions.length > 0);
assert.ok(withBounds, 'at least one fixture logic must declare prohibitions');
const semantic = sandbox.semanticTab(withBounds);
for (const block of ['禁止推理', '边界与反例', '转人工条件', '何时被召回', '流水线段', '互斥事理']) {
  assert.ok(semantic.includes(block), `semantic tab must render "${block}" block`);
}
assert.ok(semantic.includes(withBounds.prohibitions[0]), 'prohibition text must be rendered verbatim');
assert.ok(semantic.includes('线索命中只决定'), 'retrieval block must state cues do not decide the verdict');

// 3) 缺负向下界 → 治理缺口可被算出，且能被筛选。
const gapless = { ...withBounds, prohibitions: [], reviewWhen: [] };
assert.equal(sandbox.governanceGap(gapless).length, 2, 'missing prohibitions + review_when = 2 gaps');
assert.equal(sandbox.governanceGap(withBounds).length, 0, 'fully bounded logic must report no gap');
assert.ok(sandbox.semanticTab(gapless).includes('智能裁决没有负向下界'),
  'logic without prohibitions must be called out in the semantic tab');

// 4) 三态：试跑必须能表达"转人工"，且不能把它显示成未命中。
assert.equal(sandbox.dryStatusLabel('review'), '转人工');
assert.equal(sandbox.dryStatusLabel('unknown'), '转人工', 'legacy unknown must map to 转人工');
assert.equal(sandbox.dryStatusLabel('unmatched'), '未命中');
const reviewLogic = LOGICS.find(l => l.dry && l.dry.status === 'review');
assert.ok(reviewLogic, 'fixture must include a logic whose dry-run lands in review');
const assurance = sandbox.assuranceTab(reviewLogic);
assert.ok(assurance.includes('转人工'), 'assurance tab must surface the review state');
assert.ok(assurance.includes('为什么转人工'), 'review state must explain itself');

// 5) 目录页红线必须写明负向下界要求。
assert.ok(html.includes('未声明「禁止推理」的智能裁决同样不算就绪'),
  'product redline must state that reasoning without prohibitions is not ready');

console.log('verify-logic-negative-bounds: OK');

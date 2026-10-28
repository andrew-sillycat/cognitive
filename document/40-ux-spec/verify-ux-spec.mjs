// Verify the current reference library; historical assertions stay in bak1017.
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import vm from 'node:vm';

const root = path.dirname(fileURLToPath(import.meta.url));
const failures = [];
let links = 0;
let scripts = 0;
function filesAt(dir) {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap(entry => {
    if (entry.name === 'bak1017' || entry.name.startsWith('.')) return [];
    const file = path.join(dir, entry.name);
    return entry.isDirectory() ? filesAt(file) : [file];
  });
}
const active = filesAt(root);
function link(file, ref) {
  ref = ref.replaceAll('&amp;', '&');
  if (!ref || /^(?:[a-z][a-z\d+.-]*:|#)/i.test(ref)) return;
  let local = ref.split(/[?#]/)[0];
  if (!local) return;
  try { local = decodeURIComponent(local); } catch {}
  links++;
  if (!fs.existsSync(path.resolve(path.dirname(file), local))) {
    failures.push(`${path.relative(root, file)}: missing ${ref}`);
  }
}
for (const file of active) {
  const ext = path.extname(file);
  if (!['.html', '.md', '.js', '.mjs'].includes(ext)) continue;
  const source = fs.readFileSync(file, 'utf8');
  if (ext === '.html') {
    const markup = source.replace(/<script\b[^>]*>[\s\S]*?<\/script>/gi, '').replace(/<style\b[^>]*>[\s\S]*?<\/style>/gi, '');
    for (const match of markup.matchAll(/\s(?:href|src)=["']([^"']+)["']/g)) link(file, match[1]);
    const ids = [...markup.matchAll(/\sid=["']([^"']+)["']/g)].map(match => match[1]);
    const duplicates = [...new Set(ids.filter((id, i) => ids.indexOf(id) !== i))];
    if (duplicates.length) failures.push(`${path.basename(file)}: duplicate IDs ${duplicates.join(', ')}`);
    for (const match of source.matchAll(/<script\b([^>]*)>([\s\S]*?)<\/script>/gi)) {
      if (!match[2].trim() || /type=["'](?:application\/(?:ld\+)?json|importmap)["']/i.test(match[1])) continue;
      try { new vm.Script(match[2], { filename: path.basename(file) }); scripts++; }
      catch (error) { failures.push(`${path.basename(file)}: inline script: ${error.message}`); }
    }
  } else if (ext === '.md') {
    const prose = source.replace(/^```[^\n]*\n[\s\S]*?^```/gm, '');
    for (const match of prose.matchAll(/!?\[[^\]\n]*\]\(([^\s)]+)\)/g)) link(file, match[1]);
  } else if (ext === '.js') {
    try { new vm.Script(source, { filename: path.basename(file) }); scripts++; }
    catch (error) { failures.push(`${path.basename(file)}: ${error.message}`); }
    // Literal reference navigation targets; not arbitrary script expressions.
    for (const match of source.matchAll(/["']([\w./-]+\.(?:html|md)(?:[?#][\w./=&%:#-]*)?)["']/g)) link(file, match[1]);
  }
}
// Exercise reference routing without loading a browser or changing page state.
const navSource = fs.readFileSync(path.join(root, 'cognitive-nav.js'), 'utf8');
const navContext = vm.createContext({
  document: { readyState: 'loading', addEventListener() {} },
  window: {},
  location: { href: 'file:///ux/ontology-definition-library.html', hash: '' },
  URL,
  URLSearchParams,
});
vm.runInContext(navSource.replace("  if(document.readyState==='loading')", "  globalThis.referenceNav = { navigationGroups, routeGroups, activeKey, subActive };\n  if(document.readyState==='loading')"), navContext);
const nav = navContext.referenceNav;
const keys = new Set(nav.navigationGroups.flatMap(group => group.items.map(item => item.key)));
for (const [key, pages] of Object.entries(nav.routeGroups)) {
  assert.ok(keys.has(key), `Route group has no reference menu: ${key}`);
  for (const page of pages) {
    assert.equal(nav.activeKey(page), key, `Wrong active reference group: ${page}`);
    link(path.join(root, 'cognitive-nav.js'), page);
  }
}
assert.equal(nav.subActive('business-map-entity.html', 'entity-workbench.html', ''), true);
assert.equal(nav.subActive('business-map-relation.html', 'entity-workbench.html', ''), false);
assert.equal(nav.subActive('knowledge-into-graph.html?view=pipelines', 'knowledge-into-graph.html', 'pipelines'), true);
assert.equal(nav.subActive('knowledge-into-graph.html?view=pipelines', 'knowledge-into-graph.html', ''), false);
const inventory = JSON.parse(fs.readFileSync(path.join(root, 'ux-inventory-2026-10-17.json'), 'utf8'));
const { createHash } = await import('node:crypto');
const digest = file => createHash('sha256').update(fs.readFileSync(file)).digest('hex');
for (const item of inventory.files) {
  const file = path.join(root, item.current_path);
  if (!fs.existsSync(file)) { failures.push(`Inventory lost ${item.original_path}`); continue; }
  if (digest(file) !== item.current_sha256) failures.push(`Inventory hash out of date: ${item.current_path}`);
  if (item.decision === 'archived' && digest(file) !== item.original_sha256) failures.push(`Archive changed original: ${item.original_path}`);
}
for (const item of inventory.files) {
  const snapshot = path.join(root, 'bak1017', 'baseline', item.original_path);
  if (fs.existsSync(snapshot) && digest(snapshot) !== item.original_sha256) failures.push(`Baseline snapshot changed: ${item.original_path}`);
}
for (const file of active.filter(file => path.extname(file) === '.html')) {
  if (path.basename(file) === 'index.html') continue;
  assert.ok(fs.readFileSync(path.join(root, 'INDEX.md'), 'utf8').includes(path.basename(file)), `Uncatalogued prototype: ${file}`);
}
if (failures.length) {
  console.error(`UX reference verification failed (${failures.length})\n${failures.map(s => '- ' + s).join('\n')}`);
  process.exitCode = 1;
} else {
  console.log(`UX reference verification: OK (${active.filter(f => f.endsWith('.html')).length} HTML, ${links} local references, ${scripts} scripts, ${inventory.files.length} original files accounted for)`);
}

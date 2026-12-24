import { execFileSync } from 'node:child_process'
import { existsSync, readFileSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { parseArgs } from 'node:util'
import { fileURLToPath } from 'node:url'
import ts from 'typescript'

const root = fileURLToPath(new URL('../../../../', import.meta.url))
const read = file => readFileSync(new URL(file, import.meta.url), 'utf8')
const git = (...args) => execFileSync('git', args, { cwd: root, encoding: 'utf8', maxBuffer: 32 * 1024 * 1024 }).trimEnd()
const { values } = parseArgs({ options: {
  ref: { type: 'string' }, out: { type: 'string' }, check: { type: 'boolean' }
} })
const ref = git('rev-parse', '--verify', '--end-of-options', `${values.ref ?? 'HEAD'}^{commit}`)
const ledgerPath = 'core/docs/engineering/progress/ledger.json'
const committed = git('ls-tree', ref, '--', ledgerPath) ? git('show', `${ref}:${ledgerPath}`) : ''
const ledgerText = values.ref && committed ? committed : read('ledger.json').trimEnd()
const ledger = JSON.parse(ledgerText)
const { groups, sources, baseline } = ledger
const states = ['已实现', '部分实现', '受阻', '开发中', '规划中', '待评审', '已迁移', '已下线']
const kinds = ['新增', '调整', '更名', '迁移', '下线', '规划', '开发', '验收', '受阻', '恢复']
const router = 'core/web/src/router/index.ts'
const issues = []
const assert = (ok, message) => { if (!ok) throw new Error(message) }
const retired = state => ['已迁移', '已下线'].includes(state)
assert(git('rev-parse', '--is-shallow-repository') === 'false', '台账核对需要完整历史，请先运行 git fetch --unshallow')
const commits = git('log', '--format=%H%x09%as', ref).split('\n').map(line => line.split('\t'))
function resolveCommit(prefix) {
  assert(/^[a-f0-9]{7,40}$/.test(prefix), `无效提交号 ${prefix}`)
  const matches = commits.filter(([sha]) => sha.startsWith(prefix))
  assert(matches.length === 1, `提交不在当前历史或前缀不唯一：${prefix}`)
  return matches[0]
}
const [base] = resolveCommit(baseline)

// The first commit containing a +key owns it, including after a squash or rebase.
const origins = new Map()
const knownIds = new Set()
const history = git('log', '--full-history', '--no-merges', '--reverse', '--topo-order',
  '--diff-filter=AM', '--format=%H', ref, '--', ledgerPath)
for (const sha of history.split('\n').filter(Boolean)) {
  const snapshot = JSON.parse(git('show', `${sha}:${ledgerPath}`))
  assert(snapshot.baseline === baseline, `不能移动盘点基线 ${snapshot.baseline}`)
  for (const [id] of snapshot.features) knownIds.add(id)
  for (const key of [...snapshot.events.map(e => e[0]), ...Object.keys(snapshot.reviewed || {})]) {
    if (key.startsWith('+') && !origins.has(key)) origins.set(key, sha)
  }
}
const keys = new Set()
function eventCommit(key) {
  if (!key.startsWith('+')) return resolveCommit(key)
  assert(/^\+[a-z0-9][a-z0-9-]*$/.test(key) && !keys.has(key), `无效或重复的变更标记：${key}`)
  keys.add(key)
  if (origins.has(key)) return resolveCommit(origins.get(key))
  assert(ledgerText !== committed, `找不到变更标记的来源：${key}`)
  return [null, '未提交']
}

// Parse route declarations without running the application or its imports.
function getRoutes(text) {
  const src = ts.createSourceFile(router, text, ts.ScriptTarget.Latest, true)
  assert(!src.parseDiagnostics.length, '路由文件解析失败')
  const routes = new Map()
  function visit(node) {
    if (ts.isVariableDeclaration(node) && node.name.getText() === 'retiredWorkPaths') {
      for (const path of node.initializer.elements) routes.set(path.text, { kind: '退役', file: router })
    }
    if (ts.isObjectLiteralExpression(node)) {
      const fields = new Map(node.properties.map(p => [p.name?.getText(), p.initializer]))
      const path = fields.get('path')?.text
      if (path && path !== '/' && path !== '/cognitive') {
        const component = fields.get('component')
        const spec = component?.body?.arguments?.[0]?.text
        const file = spec?.startsWith('@/') ? `core/web/src/${spec.slice(2)}` : router
        assert(!routes.has(path), `路由重复 ${path}`)
        routes.set(path, { kind: fields.has('redirect') ? '重定向' : '页面', file })
      }
    }
    ts.forEachChild(node, visit)
  }
  visit(src)
  return routes
}
const routerText = git('show', `${ref}:${router}`)
const currentRouter = values.ref ? routerText : readFileSync(join(root, router), 'utf8').trimEnd()
const routes = getRoutes(currentRouter)
const paths = new Set()
if (values.ref) {
  for (const path of git('ls-tree', '-r', '-t', '-z', '--name-only', ref, '--', 'core', 'solutions').split('\0')) paths.add(path)
} else {
  const files = git('ls-files', '--cached', '--others', '--exclude-standard', '-z', '--', 'core', 'solutions')
  for (const file of files.split('\0').filter(Boolean)) {
    paths.add(file)
    let dir = file.slice(0, file.lastIndexOf('/'))
    while (dir && !paths.has(dir)) {
      paths.add(dir)
      dir = dir.split('/').slice(0, -1).join('/')
    }
  }
}
const tracked = new Set()
const items = new Map()
for (const [id, title, state, source, note, deps = '', replacement = ''] of ledger.features) {
  const group = id.split('.')[0]
  assert(/^[A-Z]+\.\d+$/.test(id) && groups[group] && !items.has(id), `重复或无效功能编号 ${id}`)
  assert(title?.trim() && note?.trim() && source?.trim() && states.includes(state), `功能字段不全：${id}`)
  const needs = deps.split(' ').filter(Boolean)
  assert(new Set(needs).size === needs.length && !needs.includes(id), `依赖重复或自引用：${id}`)
  items.set(id, { id, group, title, state, source, note, needs, replacement })
}
for (const id of knownIds) if (!items.has(id)) issues.push(`不能删除功能 ${id}，请保留编号并登记迁移或下线`)
for (const f of items.values()) {
  const { id, state, source, replacement } = f
  for (const dep of [...f.needs, replacement].filter(Boolean)) assert(items.has(dep), `${id} 引用未知编号 ${dep}`)
  assert(state !== '已迁移' || replacement, `${id} 缺迁移去向`)
  assert(id !== replacement, `${id} 不能迁移到自身`)
  if (replacement && (!retired(state) || retired(items.get(replacement).state))) {
    issues.push(`${id} 迁移或替代指向无效：${replacement}`)
  }
  if (source.startsWith('@')) {
    const key = source.slice(1)
    assert(!tracked.has(key), `重复登记路由 ${key}`)
    tracked.add(key)
    const route = routes.get(key)
    f.route = key.startsWith('/') ? key : `/cognitive/${key}`
    f.file = route?.file || router
    if (!route && !retired(state)) issues.push(`${id} 路由消失：${key}`)
    if (route && (route.kind === '页面') === retired(state)) {
      issues.push(`${id} 路由与状态不符：${route.kind} / ${state}`)
    }
  } else f.file = sources[source] || source
  if (!paths.has(f.file) || (!values.ref && !existsSync(join(root, f.file)))) issues.push(`${id} 依据不存在：${f.file}`)
  if (!retired(state)) for (const dep of f.needs) {
    if (retired(items.get(dep).state)) issues.push(`${id} 仍依赖旧能力 ${dep}`)
  }
}
for (const key of routes.keys()) if (!tracked.has(key)) issues.push(`未登记路由：${key}`)
const events = ledger.events.map(([key, ids, kind, note]) => {
  const [sha, date] = eventCommit(key)
  const related = ids.split(' ')
  assert(related.every(id => items.has(id)) && kinds.includes(kind) && note?.trim(), `无效变更：${key} ${ids}`)
  return { rev: sha?.slice(0, 8) ?? '本地', sha, date, ids: related, kind, note }
}).reverse().sort((a, b) => Number(!b.sha) - Number(!a.sha) || b.date.localeCompare(a.date))
const recorded = new Set(events.map(e => e.sha).filter(Boolean))
for (const [rev, reason] of Object.entries(ledger.reviewed || {})) {
  assert(reason.trim(), `未填写不计进度原因：${rev}`)
  const [sha] = eventCommit(rev)
  if (sha) recorded.add(sha)
}
for (const key of origins.keys()) if (!keys.has(key)) issues.push(`不能删除历史变更标记：${key}`)

// Compare local edits to HEAD; on a clean checkout check the incoming commit or PR.
let previous = committed
if (ledgerText === committed) {
  previous = git('ls-tree', `${ref}^1`, '--', ledgerPath) ? git('show', `${ref}^1:${ledgerPath}`) : ''
}
if (previous) {
  const before = JSON.parse(previous)
  const rows = new Map(before.features.map(row => [row[0], row]))
  const oldEvents = new Set(before.events.map(e => JSON.stringify(e)))
  const currentEvents = new Set(ledger.events.map(e => JSON.stringify(e)))
  for (const event of oldEvents) {
    if (!currentEvents.has(event)) issues.push(`不要改写历史事件，请追加更正：${JSON.parse(event)[0]}`)
  }
  const added = ledger.events.filter(e => !oldEvents.has(JSON.stringify(e)))
  for (const row of ledger.features) {
    const [id, , state] = row
    const old = rows.get(id)
    if (JSON.stringify(row) === JSON.stringify(old)) continue
    const exit = old?.[2] !== state && retired(state) ? state.slice(1) : ''
    if (!added.some(([, ids, kind]) => ids.split(' ').includes(id) && (!exit || kind === exit))) {
      issues.push(`${id} 需追加${exit}变更记录`)
    }
  }
}
// A changed file is a review candidate, never an automatic declaration of delivery.
const log = git('log', '--no-merges', '--format=%H%x09%as%x09%s', `${base}..${ref}`, '--',
  'core', 'solutions', ':(exclude)core/docs/engineering/progress')
const pending = log.split('\n').filter(Boolean).map(line => {
  const [sha, date, ...subject] = line.split('\t')
  return { sha, date, note: subject.join(' ') }
}).filter(c => !recorded.has(c.sha))
const data = { ref: ref.slice(0, 8), date: commits[0][1], local: ledgerText !== committed || currentRouter !== routerText,
  baseline, groups, states, routes: routes.size,
  features: [...items.values()], events, issues, pending }
const counts = Object.fromEntries(states.map(s => [s, data.features.filter(f => f.state === s).length]))
console.log(`${data.ref}: ${items.size} 项，${routes.size} 条路由，${events.length} 条变更，${pending.length} 个提交待核对`, counts)
for (const issue of issues) console.error(issue)
if (values.check) {
  for (const p of pending) console.error(`待核对 ${p.sha.slice(0, 8)} ${p.note}`)
  if (issues.length || pending.length) process.exitCode = 1
} else {
  const out = values.out || join(process.env.TUTTI_ARTIFACTS_DIR || tmpdir(), 'cognitive-progress.html')
  const payload = JSON.stringify({ data, icons: JSON.parse(read('lucide.json')) }).replaceAll('<', '\\u003c')
  const html = read('board.html').replace('/*PROGRESS_DATA*/', () => payload)
  writeFileSync(out, html)
  console.log(out)
}

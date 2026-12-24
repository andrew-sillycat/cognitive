import { strict as assert } from 'node:assert'
import { execFileSync, spawnSync } from 'node:child_process'
import { copyFileSync, mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'

function fixture(t) {
  const root = mkdtempSync(join(tmpdir(), 'cognitive-progress-'))
  t.after(() => rmSync(root, { recursive: true, force: true }))
  const dir = 'core/docs/engineering/progress'
  const env = { ...process.env, GIT_CONFIG_NOSYSTEM: '1', GIT_CONFIG_GLOBAL: '/dev/null' }
  for (const key of ['GIT_DIR', 'GIT_WORK_TREE', 'GIT_INDEX_FILE', 'GIT_COMMON_DIR']) delete env[key]
  const opts = { cwd: root, encoding: 'utf8', env }
  const git = (...args) => execFileSync('git', args, opts).trim()
  const write = (path, text) => {
    mkdirSync(dirname(join(root, path)), { recursive: true })
    writeFileSync(join(root, path), text)
  }
  const commit = message => {
    git('add', 'core', 'solutions')
    git('commit', '-qm', message)
    return git('rev-parse', 'HEAD')
  }
  git('init', '-q')
  git('config', 'user.name', 'Ledger Test')
  git('config', 'user.email', 'ledger@example.invalid')
  symlinkSync(fileURLToPath(new URL('../../../node_modules/', import.meta.url)), join(root, 'node_modules'), 'junction')
  const router = 'core/web/src/router/index.ts'
  write(router, 'const routes = []')
  write('solutions/fixture.yaml', 'name: test')
  const ledger = {
    baseline: commit('base'), groups: { FT: '测试' }, sources: {},
    features: [['FT.01', '示例', '已实现', 'solutions/fixture.yaml', '测试方案']],
    events: [['+first', 'FT.01', '新增', '登记示例']]
  }
  const save = () => write(`${dir}/ledger.json`, JSON.stringify(ledger))
  save()
  copyFileSync(new URL('build.mjs', import.meta.url), join(root, dir, 'build.mjs'))
  const check = (error, ...args) => {
    save()
    const p = spawnSync(process.execPath, [`${dir}/build.mjs`, '--check', ...args], opts)
    assert.equal(p.status, error ? 1 : 0, p.stderr + p.stdout)
    if (error) assert.match(p.stderr, error)
  }
  return { ledger, write, router, check, commit }
}

test('同提交登记、本地预览、漏登提示与旧版提交号补录', t => {
  const { ledger, write, check, commit } = fixture(t)
  write('core/feature.go', 'package fixture')
  check()
  const first = commit('new capability')
  check()
  write('solutions/fixture.yaml', 'name: revised')
  const later = commit('updated solution')
  check(/待核对 .*updated solution/)
  check(null, '--ref', first)
  ledger.events.push([later.slice(0, 8), 'FT.01', '调整', '更新方案'])
  check()
  commit('backfill ledger only')
  check()
})

test('非功能提交必须有具体理由，不能重复使用标记', t => {
  const { ledger, write, check, commit } = fixture(t)
  commit('initial ledger')
  write('core/docs/note.md', 'typo')
  ledger.reviewed = { '+first': '只修正错字' }
  check(/重复的变更标记/)
  ledger.reviewed = { '+typo': '  ' }
  check(/未填写不计进度原因/)
  ledger.reviewed['+typo'] = '只修正错字'
  check()
  commit('fix typo')
  check()
})

test('提交前检查真实路由、未跟踪组件与消失的入口', t => {
  const { ledger, write, router, check, commit } = fixture(t)
  commit('initial ledger')
  write(router, `const routes = [{ path: 'new', component: () => import('@/New.vue') }]`)
  check(/未登记路由：new/)
  ledger.features.push(['FT.02', '新入口', '已实现', '@new', '检查组件'])
  check(/依据不存在：core\/web\/src\/New.vue/)
  write('core/web/src/New.vue', '<template>test</template>')
  check(/FT.02 需追加变更记录/)
  ledger.events.push(['+page', 'FT.02', '新增', '新入口'])
  check()
  commit('add route and ledger')
  check()
  write(router, 'const routes = []')
  check(/FT.02 路由消失/)
})

test('保留编号和历史，不得移动基线或以旧事件冒充新变化', t => {
  const { ledger, check, commit } = fixture(t)
  const first = commit('initial ledger')
  const [row] = ledger.features
  ledger.features = []
  ledger.events = []
  check(/不能删除功能 FT.01/)
  ledger.features.push(row)
  row[1] = '更名'
  ledger.events.push(['+first', 'FT.01', '更名', '覆盖历史'])
  check(/不要改写历史事件/)
  ledger.baseline = first
  check(/不能移动盘点基线/)
})

test('迁移和下线必须有正确的事件、去向及下游依赖', t => {
  const { ledger, check, commit } = fixture(t)
  commit('initial ledger')
  const [row] = ledger.features
  row[2] = '已迁移'
  check(/FT.01 缺迁移去向/)
  row.push('', 'FT.02')
  ledger.features.push(['FT.02', '新功能', '部分实现', 'solutions', '试用', 'FT.01'])
  ledger.events.push(['+adjust', 'FT.01 FT.02', '调整', '调整入口'])
  check(/FT.01 需追加迁移变更记录/)
  ledger.events.push(['+move', 'FT.01', '迁移', '改用新功能'])
  check(/FT.02 仍依赖旧能力 FT.01/)
  ledger.features[1].pop()
  check()
  commit('migrate')
  ledger.features[1][2] = '已下线'
  check(/FT.01 迁移或替代指向无效/)
  row[2] = '已下线'
  row.pop()
  check(/需追加下线变更记录/)
  ledger.events.push(['+retire', 'FT.01 FT.02', '下线', '停止试用，保留旧数据'])
  check()
})

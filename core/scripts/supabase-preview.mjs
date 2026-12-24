// Run from core. Never reuse the developer's application database.
import { execFileSync, spawnSync } from 'node:child_process'

if (process.env.COGNITIVE_PREVIEW_CHILD !== '1') {
  execFileSync('bash', ['scripts/ensure-cypherlite.sh'], { stdio: 'inherit' })
  const child = spawnSync('go', ['run', './scripts/testdata/withsupabase', process.execPath, ...process.argv.slice(1)], {
    stdio: 'inherit'
  })
  if (child.error) throw child.error
  process.exit(child.status ?? 1)
}
if (!process.env.COGNITIVE_FIXTURE_DB_URL || process.env.COGNITIVE_FIXTURE_DB_URL !== process.env.SUPABASE_DB_URL) {
  throw new Error('Missing isolated Supabase service')
}

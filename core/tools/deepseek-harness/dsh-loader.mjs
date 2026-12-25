// Node ESM resolution hook for running Cognitive's DeepSeek Harness tools
// directly against a local DSH monorepo checkout (`DSH_ROOT`) without modifying
// `DSH_ROOT`. Falls back to `<DSH_ROOT>/node_modules/.pnpm/node_modules` when
// transitive workspace dependencies (such as `zod` or `yaml`) are imported by
// TypeScript source packages under `packages/<group>/<pkg>`.
import { registerHooks } from 'node:module'
import { existsSync } from 'node:fs'
import path from 'node:path'
import { pathToFileURL } from 'node:url'

const dshRoot = process.env.COGNITIVE_DSH_ROOT || process.cwd()
const fallbackParents = [
  path.join(dshRoot, 'node_modules', '.pnpm', 'node_modules', 'index.js'),
  path.join(dshRoot, 'packages', 'mcp', 'mcp-client', 'package.json'),
]
  .filter(p => existsSync(path.dirname(p)))
  .map(p => pathToFileURL(p).href)

if (fallbackParents.length > 0) {
  registerHooks({
    resolve(specifier, context, nextResolve) {
      try {
        return nextResolve(specifier, context)
      } catch (err) {
        const code = err && typeof err === 'object' && 'code' in err ? err.code : ''
        if (
          code === 'ERR_MODULE_NOT_FOUND'
          && !specifier.startsWith('.')
          && !specifier.startsWith('/')
          && !specifier.startsWith('file:')
          && !specifier.startsWith('node:')
        ) {
          for (const parentURL of fallbackParents) {
            try {
              return nextResolve(specifier, { ...context, parentURL })
            } catch {
              // try next fallback root
            }
          }
        }
        throw err
      }
    },
  })
}

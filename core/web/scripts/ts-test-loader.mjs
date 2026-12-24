import { existsSync, readFileSync, statSync } from 'node:fs'
import { registerHooks } from 'node:module'
import { dirname, resolve } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { transformSync } from 'esbuild'

const webRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const srcRoot = resolve(webRoot, 'src')

function resolveWithTsExtensions(candidatePath) {
  for (const suffix of ['', '.ts', '.mts', '.js', '.mjs', '/index.ts', '/index.js']) {
    const full = candidatePath + suffix
    if (existsSync(full) && statSync(full).isFile()) {
      return pathToFileURL(full).href
    }
  }
  return null
}

registerHooks({
  resolve(specifier, context, nextResolve) {
    if (specifier === '@dintal/auth') {
      return {
        shortCircuit: true,
        url: 'data:text/javascript,export const getToken = () => null; export const silentRefreshToken = async () => false;',
      }
    }
    try {
      return nextResolve(specifier, context)
    } catch (err) {
      if (err && typeof err === 'object' && 'url' in err && typeof err.url === 'string' && err.url.startsWith('file://')) {
        const hit = resolveWithTsExtensions(fileURLToPath(err.url))
        if (hit) return nextResolve(hit, context)
      }
      if (specifier.startsWith('@/')) {
        const hit = resolveWithTsExtensions(resolve(srcRoot, specifier.slice(2)))
        if (hit) return nextResolve(hit, context)
      }
      if ((specifier.startsWith('./') || specifier.startsWith('../')) && context.parentURL) {
        const base = fileURLToPath(new URL(specifier, context.parentURL))
        const hit = resolveWithTsExtensions(base)
        if (hit) return nextResolve(hit, context)
      }
      throw err
    }
  },
  load(url, context, nextLoad) {
    if (url.startsWith('file://')) {
      const cleanUrl = url.split('?')[0]
      if (/\.(vue|css|scss|less|svg|png|jpe?g|webp|woff2?)$/i.test(cleanUrl)) {
        return {
          format: 'module',
          shortCircuit: true,
          source: 'export default {}',
        }
      }
      if (cleanUrl.endsWith('.ts') || cleanUrl.endsWith('.mts')) {
        const filePath = fileURLToPath(cleanUrl)
        const raw = readFileSync(filePath, 'utf8')
        const { code } = transformSync(raw, {
          loader: 'ts',
          format: 'esm',
          target: 'esnext',
          sourcefile: filePath,
        })
        return {
          format: 'module',
          shortCircuit: true,
          source: code,
        }
      }
    }
    return nextLoad(url, context)
  },
})

// Package the same development-only Vue view for offline product reviews.
import { writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { build } from 'vite'
import vue from '@vitejs/plugin-vue'

const root = fileURLToPath(new URL('../', import.meta.url))
const entry = join(root, 'src/logic-review-entry.ts')
const result = await build({
  root,
  configFile: false,
  publicDir: false,
  plugins: [
    vue(),
    {
      name: 'logic-review-entry',
      resolveId(id) {
        if (id === entry) return id
      },
      load(id) {
        if (id === entry)
          return `
        import { createApp } from 'vue'
        import LogicStudio from './fde/components/logic-review/LogicStudio.vue'
        createApp(LogicStudio).mount('#studio')
      `
      }
    }
  ],
  build: { write: false, cssCodeSplit: false, rollupOptions: { input: entry, output: { format: 'iife' } } }
})
const script = result.output.find(item => item.type === 'chunk').code
const css = result.output.find(item => item.fileName.endsWith('.css')).source
const out = join(process.env.TUTTI_ARTIFACTS_DIR || tmpdir(), 'aip-logic-studio.html')
writeFileSync(
  out,
  `<!doctype html><html lang="zh-CN"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>AIP Logic · 合成案例评审</title>
<style>body{margin:0}${css}</style>
<div id="studio"></div><script>${script.replaceAll('</script', '<\\/script')}</script></html>`
)
console.log(out)

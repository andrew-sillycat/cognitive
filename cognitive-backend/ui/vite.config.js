import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import cssInjectedByJsPlugin from 'vite-plugin-css-injected-by-js'
import { resolve } from 'path'
import { fileURLToPath } from 'url'
import { dirname } from 'path'

const __filename = fileURLToPath(import.meta.url)
const __dirname = dirname(__filename)

export default defineConfig({
  plugins: [vue(), cssInjectedByJsPlugin()],
  resolve: {
    alias: [
      { find: '@', replacement: resolve(__dirname, 'src') },
    ]
  },
  define: {
    'process.env.NODE_ENV': JSON.stringify('production'),
  },
  build: {
    assetsInlineLimit: 4 * 1024 * 1024,
    lib: {
      entry: resolve(__dirname, 'src/index.js'),
      name: 'HarvestUI',
      fileName: 'bundle',
      formats: ['iife'],
    },
    rollupOptions: {
      external: ['vue', 'pinia'],
      output: {
        globals: {
          'vue': 'Vue',
          'pinia': 'Pinia',
        },
      },
    },
    cssCodeSplit: false,
    outDir: 'dist',
    emptyOutDir: true,
  },
})

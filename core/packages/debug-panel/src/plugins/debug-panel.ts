import type { App, Plugin } from 'vue'
import { h, render } from 'vue'
import type { DebugPanelOptions } from '../types'

/**
 * 调试面板 Vue 插件
 *
 * @example
 * ```ts
 * import { debugPanelPlugin } from '@dintal/debug-panel'
 *
 * app.use(debugPanelPlugin, {
 *   adapter: 'naive-ui' // or 'vant'
 * })
 * ```
 */
export const debugPanelPlugin: Plugin<DebugPanelOptions> = {
  install(app: App, options?: DebugPanelOptions) {
    // 创建调试面板容器
    const container = document.createElement('div')
    container.id = 'debug-panel-root'
    document.body.appendChild(container)

    // 动态导入适配器组件
    const adapter = options?.adapter || 'naive-ui'

    // 根据适配器类型加载对应的组件
    const loadAdapter = async () => {
      if (adapter === 'vant') {
        const { default: VantAdapter } = await import('../adapters/VantAdapter.vue')
        return VantAdapter
      } else {
        const { default: NaiveUIAdapter } = await import('../adapters/NaiveUIAdapter.vue')
        return NaiveUIAdapter
      }
    }

    // 异步挂载调试面板 - 使用主应用的上下文
    loadAdapter().then(AdapterComponent => {
      const vnode = h(AdapterComponent)
      vnode.appContext = app._context
      render(vnode, container)
    })
  }
}

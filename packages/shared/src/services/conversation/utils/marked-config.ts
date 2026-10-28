/**
 * Marked 配置
 *
 * 统一配置 Markdown 渲染器
 *
 * 注意:
 * - 链接默认添加 data-external-link 属性,方便事件委托处理
 * - 移动端链接点击应使用 useMarkdownLinks Composable 拦截
 */

import type { Tokens } from 'marked'
import { marked } from 'marked'

// 创建自定义渲染器
const renderer = new marked.Renderer()

// 处理链接: 添加 data-external-link 属性,方便事件委托
renderer.link = (token: Tokens.Link) => {
  const href = token.href || ''
  const title = token.title ? ` title="${token.title.replace(/"/g, '&quot;')}"` : ''
  const text = token.text || ''

  // 安全处理: 转义属性值,防止 XSS
  const escapedHref = href.replace(/"/g, '&quot;')

  // 添加 data-external-link 属性,用于事件委托识别
  // target="_blank" 仅用于 Web 端降级,移动端会被 useMarkdownLinks 拦截
  return `<a href="${escapedHref}"${title} data-external-link target="_blank" rel="noopener noreferrer">${text}</a>`
}

// 设置 marked 全局配置
marked.setOptions({
  renderer,
  breaks: true, // 支持 GFM 换行
  gfm: true // 启用 GitHub Flavored Markdown
})

// 导出配置后的 marked 实例
export { marked }

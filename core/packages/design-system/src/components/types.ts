/**
 * SvgIcon 组件 Props 类型定义
 */
export interface SvgIconProps {
  /**
   * 图标前缀
   * @default 'icon'
   */
  prefix?: string

  /**
   * 图标名称 (必填)
   * 示例: 'close_linear', 'view_linear'
   * 完整图标列表请参考 iconfont.js 文件
   */
  name: string

  /**
   * 图标尺寸
   * 支持: 数字 (px) 或字符串 (带单位)
   * @default '1em'
   * @example size={24} → 24px
   * @example size="2rem" → 2rem
   */
  size?: string | number

  /**
   * 图标颜色
   * 支持任何 CSS 颜色值
   * @default 'currentColor'
   * @example color="#333"
   * @example color="var(--color-primary)"
   */
  color?: string

  /**
   * ARIA role 属性
   * @default 'img'
   */
  role?: string

  /**
   * ARIA hidden 属性
   * @default false
   */
  ariaHidden?: boolean

  /**
   * ARIA label 属性
   * 用于辅助技术 (屏幕阅读器)
   */
  ariaLabel?: string
}

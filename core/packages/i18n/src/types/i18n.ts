/**
 * I18n 类型定义
 *
 * 提供翻译 key 的类型安全和自动补全
 */

import type zhCN from '../locales/zh-CN'

/**
 * 翻译资源 Schema
 * 基于中文翻译资源生成类型
 */
export type MessageSchema = typeof zhCN

/**
 * 扩展 vue-i18n 类型定义
 * 使翻译 key 具有类型安全和自动补全
 */
declare module 'vue-i18n' {
  /**
   * 定义翻译消息的类型
   */
  export interface DefineLocaleMessage extends MessageSchema {}

  /**
   * 日期时间格式定义 (暂未使用)
   */
  export interface DefineDateTimeFormat {}

  /**
   * 数字格式定义 (暂未使用)
   */
  export interface DefineNumberFormat {}
}

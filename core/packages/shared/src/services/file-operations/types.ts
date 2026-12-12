/**
 * 文件操作业务服务 - 类型定义
 * 参考: de-training/src/utils/file-utils.ts
 */

/**
 * 操作结果
 */
export interface OperationResult<T = any> {
  /** 是否成功 */
  success: boolean
  /** 消息 */
  message?: string
  /** 数据 */
  data?: T
}

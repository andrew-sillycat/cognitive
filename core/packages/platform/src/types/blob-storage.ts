/**
 * Blob 存储适配器接口
 * 用于存储大文本、文件内容、Base64 数据等
 *
 * 与 StorageAdapter 的区别:
 * - StorageAdapter: 存储结构化数据 (对象/数组),自动 JSON 序列化
 * - BlobStorageAdapter: 存储原始字符串,不进行序列化
 *
 * 使用场景:
 * - 文件上传后的文本内容
 * - 长文本内容 (几 MB 的文本)
 * - Base64 编码的图片/文件
 * - 临时缓存数据
 *
 * 设计说明:
 * - 不进行 JSON.stringify/parse,直接存储原始字符串
 * - 适合大文本,避免序列化带来的性能开销
 * - 支持动态键名 (如 'file-uuid')
 */
export interface BlobStorageAdapter {
  /**
   * 获取指定 key 的 Blob 数据
   * @param key - 存储键名
   * @returns Promise<string | null> - 原始字符串,不存在时返回 null
   */
  getItem(key: string): Promise<string | null>

  /**
   * 设置指定 key 的 Blob 数据
   * @param key - 存储键名
   * @param value - 原始字符串 (不会进行 JSON.stringify)
   */
  setItem(key: string, value: string): Promise<void>

  /**
   * 删除指定 key 的 Blob 数据
   * @param key - 存储键名
   */
  removeItem(key: string): Promise<void>

  /**
   * 列出所有 Blob 存储的键名
   * @returns Promise<string[]> - 所有键名的数组
   */
  keys(): Promise<string[]>

  /**
   * 清空所有 Blob 存储数据
   */
  clear(): Promise<void>
}

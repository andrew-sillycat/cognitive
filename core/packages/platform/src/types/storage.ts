/**
 * Storage 适配器接口
 * 提供跨平台的统一存储抽象
 *
 * 设计说明:
 * - 接口支持 any 类型,适配器内部自动序列化/反序列化
 * - 业务代码无需手动 JSON.stringify/parse
 */
export interface StorageAdapter {
  /**
   * 获取存储项
   * @param key 键名
   * @returns 值(不存在返回 null),自动反序列化
   */
  getItem<T = any>(key: string): Promise<T | null>

  /**
   * 设置存储项
   * @param key 键名
   * @param value 值(支持任意可序列化类型),自动序列化
   */
  setItem(key: string, value: any): Promise<void>

  /**
   * 移除存储项
   * @param key 键名
   */
  removeItem(key: string): Promise<void>

  /**
   * 清空所有存储项
   */
  clear(): Promise<void>
}

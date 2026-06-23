/**
 * 安全存储适配器接口
 * 用于存储敏感数据 (如 token、密码、密钥等)
 *
 * 平台实现:
 * - Web: localforage (与普通存储隔离的独立实例)
 * - Capacitor: @capacitor/preferences (iOS Keychain + Android 加密 SharedPreferences)
 * - Electron: safeStorage + electron-store (系统级加密)
 *
 * 使用场景:
 * - 认证 token (accessToken, refreshToken, idToken)
 * - 用户密码 (加密后)
 * - API 密钥
 * - 其他敏感配置
 *
 * 设计说明:
 * - 接口支持 any 类型,适配器内部自动序列化/反序列化
 * - 业务代码无需手动 JSON.stringify/parse
 */
export interface SecureStorageAdapter {
  /**
   * 获取指定 key 的值
   * @param key - 存储键名
   * @returns Promise<T | null> - 存储的值(自动反序列化),不存在时返回 null
   */
  getItem<T = any>(key: string): Promise<T | null>

  /**
   * 设置指定 key 的值
   * @param key - 存储键名
   * @param value - 要存储的值(支持任意可序列化类型,自动序列化)
   */
  setItem(key: string, value: any): Promise<void>

  /**
   * 删除指定 key 的值
   * @param key - 存储键名
   */
  removeItem(key: string): Promise<void>

  /**
   * 清空所有安全存储数据
   */
  clear(): Promise<void>
}

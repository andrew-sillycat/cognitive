/**
 * 环境变量工具函数
 * 统一处理 Vite 环境变量的读取和类型转换
 */

/**
 * 将环境变量转换为布尔值
 * @param key 环境变量的键名 (例如: 'VITE_LOG_ENABLED')
 * @param defaultValue 默认值,当环境变量未定义或为空字符串时返回
 * @returns 布尔值 (1 -> true, 0 -> false)
 *
 * @example
 * // .env.dev: VITE_LOG_ENABLED=0
 * getEnvBoolean('VITE_LOG_ENABLED', true) // -> false
 *
 * @example
 * // .env.prod: VITE_LOG_ENABLED=1
 * getEnvBoolean('VITE_LOG_ENABLED', true) // -> true
 */
export function getEnvBoolean(key: string, defaultValue = false): boolean {
  const value = import.meta.env[key as keyof ImportMetaEnv]

  // 环境变量未定义或为空字符串时,返回默认值
  if (value === undefined || value === '') {
    return defaultValue
  }

  // 转换规则: "1" -> true, "0" -> false
  // !!Number() 确保任何非 0 数字都转为 true
  return !!Number(value)
}

/**
 * 敏感关键词列表
 * 包含这些关键词的环境变量值将被脱敏处理
 */
const SENSITIVE_KEYWORDS = ['SECRET']

/**
 * 检查环境变量key是否包含敏感关键词
 *
 * @param key 环境变量的键名
 * @returns 是否为敏感信息
 */
export function isSensitiveKey(key: string): boolean {
  const upperKey = key.toUpperCase()
  return SENSITIVE_KEYWORDS.some(keyword => upperKey.includes(keyword))
}

/**
 * 脱敏处理字符串
 * 格式：前4位 + *** + 后4位
 *
 * @param value 需要脱敏的字符串
 * @returns 脱敏后的字符串
 *
 * @example
 * maskSensitive('QMqvk0fVOuMDLC8ZqtZQhn9ctJDd4EQc')
 * // => 'QMqv***4EQc'
 */
export function maskSensitive(value: string): string {
  if (!value || typeof value !== 'string') {
    return '***'
  }

  if (value.length <= 8) {
    return '***'
  }

  return value.substring(0, 4) + '***' + value.substring(value.length - 4)
}

/**
 * 处理环境变量值，对敏感信息进行脱敏
 *
 * @param key 环境变量的键名
 * @param value 环境变量的值
 * @returns 处理后的值（敏感信息已脱敏）
 */
export function maskEnvValue(key: string, value: any): any {
  if (isSensitiveKey(key) && typeof value === 'string') {
    return maskSensitive(value)
  }
  return value
}

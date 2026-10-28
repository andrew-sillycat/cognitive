/**
 * 生成唯一的请求 ID
 * 格式: req_{timestamp}_{random}
 * 示例: req_1703145600000_k7x9m2p4q
 */
export const generateRequestId = (): string => {
  const timestamp = Date.now()
  const random = Math.random().toString(36).substring(2, 11)
  return `req_${timestamp}_${random}`
}

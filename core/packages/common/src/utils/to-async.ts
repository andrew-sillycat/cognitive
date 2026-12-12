/**
 * 异步操作结果类型
 */
export interface AsyncResult<T> {
  error: Error | null
  data: T | null
}

/**
 * 将 Promise 转换为不抛出异常的形式
 * 灵感来自 de-webs 项目的 toAsyncAwait
 *
 * @param promise 要执行的 Promise
 * @returns { error, data } 对象
 *
 * @example
 * const { error, data } = await toAsync(fetchUser())
 * if (error) {
 *   console.error('请求失败:', error)
 *   return
 * }
 * console.log('用户数据:', data)
 */
export async function toAsync<T>(promise: Promise<T>): Promise<AsyncResult<T>> {
  try {
    const data = await promise
    return { error: null, data }
  } catch (error) {
    return { error: error as Error, data: null }
  }
}

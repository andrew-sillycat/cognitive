/**
 * 类型判断工具函数
 * @module @dintal/common/utils/is
 * @description 使用 Object.prototype.toString 进行精准类型判断,支持 TypeScript 类型守卫
 */

const opt = Object.prototype.toString

/**
 * 判断是否为数组
 */
export function isArray(obj: any): obj is any[] {
  return opt.call(obj) === '[object Array]'
}

/**
 * 判断是否为对象
 */
export function isObject(obj: any): obj is { [key: string]: any } {
  return opt.call(obj) === '[object Object]'
}

/**
 * 判断是否为字符串
 */
export function isString(obj: any): obj is string {
  return opt.call(obj) === '[object String]'
}

/**
 * 判断是否为数字
 */
export function isNumber(obj: any): obj is number {
  return opt.call(obj) === '[object Number]' && obj === obj // NaN !== NaN
}

/**
 * 判断是否为正则表达式
 */
export function isRegExp(obj: any): obj is RegExp {
  return opt.call(obj) === '[object RegExp]'
}

/**
 * 判断是否为 File 对象
 */
export function isFile(obj: any): obj is File {
  return opt.call(obj) === '[object File]'
}

/**
 * 判断是否为 Blob 对象
 */
export function isBlob(obj: any): obj is Blob {
  return opt.call(obj) === '[object Blob]'
}

/**
 * 判断是否为 undefined
 */
export function isUndefined(obj: any): obj is undefined {
  return obj === undefined
}

/**
 * 判断是否为 null
 */
export function isNull(obj: any): obj is null {
  return obj === null
}

/**
 * 判断是否为函数
 */
export function isFunction(obj: any): obj is (...args: any[]) => any {
  return typeof obj === 'function'
}

/**
 * 判断是否为空对象
 */
export function isEmptyObject(obj: any): boolean {
  return isObject(obj) && Object.keys(obj).length === 0
}

/**
 * 判断值是否存在 (非 null、undefined、空字符串,但 0 视为存在)
 */
export function isExist(obj: any): boolean {
  return obj || obj === 0
}

/**
 * 判断是否为 Window 对象
 */
export function isWindow(el: any): el is Window {
  return el === window
}

/**
 * 通用辅助工具函数
 * @module @dintal/common/utils/helpers
 * @description 提供 UUID 生成、睡眠、随机字符串、对象处理等通用辅助函数
 */

// ==================== UUID 生成 ====================

/**
 * 生成 UUID
 * @returns UUID 字符串
 *
 * @example
 * uuid() // '550e8400-e29b-41d4-a716-446655440000'
 */
export function uuid(): string {
  if (typeof crypto === 'object') {
    if (typeof crypto.randomUUID === 'function') return crypto.randomUUID()
    if (typeof crypto.getRandomValues === 'function' && typeof Uint8Array === 'function') {
      return `${[1e7]}-1e3${-4e3}${-8e3}${-1e11}`.replace(/[018]/g, c => {
        const num = Number(c)
        const values = crypto.getRandomValues(new Uint8Array(1))
        const value = values[0]
        if (value === undefined) return '0'
        return (num ^ (value & (15 >> (num / 4)))).toString(16)
      })
    }
  }
  let timestamp = Date.now()
  let now = (typeof performance !== 'undefined' && performance.now && performance.now() * 1000) || 0
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, c => {
    let random = Math.random() * 16
    if (timestamp > 0) {
      random = ((timestamp + random) % 16) | 0
      timestamp = Math.floor(timestamp / 16)
    } else {
      random = ((now + random) % 16) | 0
      now = Math.floor(now / 16)
    }
    return (c === 'x' ? random : (random & 0x3) | 0x8).toString(16)
  })
}

/**
 * 生成无连字符的 UUID
 * @returns 无连字符的 UUID 字符串
 *
 * @example
 * uuidCleaned() // '550e8400e29b41d4a716446655440000'
 */
export function uuidCleaned(): string {
  return uuid().replace(/-/g, '')
}

// ==================== 异步工具 ====================

/**
 * 睡眠指定时间
 * @param time 睡眠时间(毫秒)
 * @returns Promise
 *
 * @example
 * await sleep(1000) // 睡眠 1 秒
 */
export function sleep(time: number): Promise<void> {
  return new Promise(resolve => {
    const timer = setTimeout(() => {
      clearTimeout(timer)
      resolve()
    }, time)
  })
}

// ==================== 字符串工具 ====================

/**
 * 生成随机字符串
 * @param length 字符串长度,默认 8
 * @returns 随机字符串
 *
 * @example
 * randomStr() // 'aB3dE_-f'
 * randomStr(16) // 'aBcDeFgHiJkLmNoP'
 */
export function randomStr(length = 8): string {
  let ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'
  ALPHABET += 'abcdefghijklmnopqrstuvwxyz'
  ALPHABET += '0123456789-_'

  let str = ''
  for (let i = 0; i < length; ++i) {
    const rand = Math.floor(Math.random() * ALPHABET.length)
    str += ALPHABET.charAt(rand)
  }
  return str
}

/**
 * 获取文件后缀名
 * @param filename 文件名
 * @returns 文件后缀名
 *
 * @example
 * getSuffix('test.pdf') // 'pdf'
 * getSuffix('image.png') // 'png'
 */
export function getSuffix(filename: string): string {
  if (!filename) return ''
  const pos = filename.lastIndexOf('.')
  if (pos !== -1) {
    return filename.substring(pos + 1)
  }
  return ''
}

// ==================== 对象/数组工具 ====================

/**
 * 过滤对象中的空值(null/undefined/空字符串)
 * @param data 对象
 * @returns 过滤后的对象
 *
 * @example
 * filterNull({ a: 1, b: null, c: '', d: 0 })
 * // { a: 1, d: 0 }
 */
export function filterNull<T extends Record<string, any>>(data: T): Partial<T> {
  const result = { ...data }
  Object.keys(result).forEach(key => {
    if (!result[key]) delete result[key]
  })
  return result
}

/**
 * 解析 URL 参数为对象
 * @param url URL 字符串
 * @returns 参数对象
 *
 * @example
 * param2Obj('http://example.com?foo=bar&baz=qux')
 * // { foo: 'bar', baz: 'qux' }
 */
export function param2Obj(url: string): Record<string, string> {
  const search = decodeURIComponent(url.split('?')[1] || '').replace(/\+/g, ' ')
  if (!search) {
    return Object.create(null)
  }
  const obj: Record<string, string> = Object.create(null)
  const searchArr = search.split('&')
  searchArr.forEach(v => {
    const index = v.indexOf('=')
    if (index !== -1) {
      const name = v.slice(0, index)
      const val = v.slice(index + 1, v.length)
      obj[name] = val
    }
  })
  return obj
}

/**
 * 对象转 URL 参数字符串
 * @param obj 对象
 * @returns URL 参数字符串
 *
 * @example
 * obj2Param({ foo: 'bar', baz: 'qux' })
 * // 'foo=bar&baz=qux'
 */
export function obj2Param(obj: Record<string, any>): string {
  const arr = Object.keys(obj).reduce((prev: string[], cur) => {
    prev.push(`${cur}=${obj[cur]}`)
    return prev
  }, [])
  return arr.join('&')
}

/**
 * 扁平数组转树结构
 * @param parents 父节点数组
 * @param childrens 子节点数组
 * @param p_value 父节点字段名,默认 'parent'
 * @param needParent 是否在 children 中包含父节点本身,默认 false
 * @returns 树结构数组
 *
 * @example
 * const parents = [{ id: 1, name: 'Parent' }]
 * const children = [
 *   { id: 2, name: 'Child 1', parent: 1 },
 *   { id: 3, name: 'Child 2', parent: 1 }
 * ]
 * generateTreeData(parents, children)
 * // [{ id: 1, name: 'Parent', children: [...] }]
 */
export function generateTreeData<T extends { id: any; children?: T[] }>(
  parents: T[],
  childrens: T[],
  p_value = 'parent',
  needParent = false
): T[] {
  // 遍历父节点数据
  parents.forEach((parent: any) => {
    if (needParent) {
      parent.children = [{ ...parent }]
    }
    // 遍历子节点数据
    childrens.forEach((current: any) => {
      // 此时找到父节点对应的一个子节点
      if (current[p_value] === parent.id) {
        // 递归查找子节点的子节点
        generateTreeData([current], childrens, p_value, needParent)
        // 把找到子节点放入父节点的 children 属性中
        typeof parent.children !== 'undefined'
          ? parent.children.push(current)
          : (parent.children = [current])
      }
    })
  })
  return parents
}

// ==================== 数学/颜色工具 ====================

/**
 * RGB 转十六进制颜色
 * @param r 红色值 (0-255)
 * @param g 绿色值 (0-255)
 * @param b 蓝色值 (0-255)
 * @returns 十六进制颜色字符串
 *
 * @example
 * rgbToHex(255, 0, 0) // '#ff0000'
 * rgbToHex(0, 128, 255) // '#0080ff'
 */
export function rgbToHex(r: number, g: number, b: number): string {
  return '#' + ((1 << 24) + (r << 16) + (g << 8) + b).toString(16).slice(1)
}

/**
 * 交换两个变量的值 (使用异或运算)
 * 注意: 此函数修改传入的变量引用,但由于 JS 的值传递特性,实际使用中需要解构赋值
 * @param a 第一个值
 * @param b 第二个值
 *
 * @example
 * let a = 5, b = 10
 * [a, b] = [b, a] // 推荐使用 ES6 解构赋值
 */
export function exchange(a: any, b: any): void {
  a ^= b
  b ^= a
  a ^= b
}

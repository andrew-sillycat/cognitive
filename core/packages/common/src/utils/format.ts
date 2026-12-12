/**
 * 格式化工具函数
 * @module @dintal/common/utils/format
 */

import dayjs from 'dayjs'

/**
 * 格式化日期为 ISO 字符串
 * @param date Date 对象
 * @returns ISO 格式的日期字符串
 *
 * @example
 * formatDate(new Date()) // '2024-12-18T06:00:00.000Z'
 */
export function formatDate(date: Date): string {
  return date.toISOString()
}

/**
 * 格式化 Unix 时间戳为日期字符串
 * @param timestamp Unix 时间戳 (秒)
 * @param format 格式化模板,默认 'YYYY-MM-DD'
 * @returns 格式化后的日期字符串
 *
 * @example
 * formatTimestamp(1736899200) // '2025-01-15'
 * formatTimestamp(1736899200, 'YYYY-MM-DD HH:mm:ss') // '2025-01-15 00:00:00'
 * formatTimestamp(1736899200, 'YYYY/MM/DD') // '2025/01/15'
 * formatTimestamp(1736899200, 'MM-DD') // '01-15'
 */
export function formatTimestamp(timestamp: number, format = 'YYYY-MM-DD'): string {
  return dayjs.unix(timestamp).format(format)
}

/**
 * 格式化文件大小
 * @param bytes 文件大小 (字节)
 * @param decimals 小数位数,默认 1
 * @returns 格式化后的文件大小字符串
 *
 * @example
 * formatFileSize(0) // '0 B'
 * formatFileSize(1024) // '1.0 KB'
 * formatFileSize(1048576) // '1.0 MB'
 * formatFileSize(2411724) // '2.3 MB'
 * formatFileSize(1073741824) // '1.0 GB'
 * formatFileSize(1099511627776, 2) // '1.00 TB'
 */
export function formatFileSize(bytes: number, decimals = 1): string {
  if (bytes === 0) return '0 B'

  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))

  return `${Number.parseFloat((bytes / k ** i).toFixed(decimals))} ${sizes[i]}`
}

// ==================== 数字格式化 ====================

/**
 * 格式化数字为大单位 (K/M/G/T/P/E)
 * @param num 数字
 * @param digits 小数位数,默认 2
 * @returns 格式化后的字符串
 *
 * @example
 * formatNumber(1000) // '1K'
 * formatNumber(1500, 1) // '1.5K'
 * formatNumber(1000000) // '1M'
 * formatNumber(1000000000) // '1G'
 */
export function formatNumber(num: number, digits = 2): string {
  const si = [
    { value: 1e18, symbol: 'E' },
    { value: 1e15, symbol: 'P' },
    { value: 1e12, symbol: 'T' },
    { value: 1e9, symbol: 'G' },
    { value: 1e6, symbol: 'M' },
    { value: 1e3, symbol: 'K' }
  ]
  for (const item of si) {
    if (num >= item.value) {
      return (
        (num / item.value).toFixed(digits).replace(/\.0+$|(\.[0-9]*[1-9])0+$/, '$1') + item.symbol
      )
    }
  }
  return num.toString()
}

/**
 * 格式化数字为中文
 * @param num 数字
 * @returns 中文数字字符串
 *
 * @example
 * formatNumberToChinese(10) // '十'
 * formatNumberToChinese(11) // '十一'
 * formatNumberToChinese(123) // '一百二十三'
 */
export function formatNumberToChinese(num: number): string {
  const chineseNumbers = ['零', '一', '二', '三', '四', '五', '六', '七', '八', '九']
  const units = ['', '十', '百', '千', '万', '十万', '百万', '千万', '亿']

  if (num === 0) return '零'
  if (num < 0) return '负' + formatNumberToChinese(-num)
  if (num > 999999999) return '数字过大'

  const numStr = num.toString()
  const len = numStr.length
  let result = ''

  for (let i = 0; i < len; i++) {
    const char = numStr[i]
    if (!char) continue
    const digit = Number.parseInt(char, 10)
    const pos = len - i - 1

    if (digit !== 0) {
      // 处理"一十"的情况,直接显示"十"
      if (digit === 1 && pos === 1 && len === 2) {
        result += units[pos] || ''
      } else {
        result += chineseNumbers[digit] + (units[pos] || '')
      }
    } else if (pos > 0 && result && !result.endsWith('零')) {
      // 添加零,但避免连续零
      result += '零'
    }
  }

  // 清理末尾的零
  return result.replace(/零+$/, '').replace(/零+/, '零')
}

/**
 * 格式化货币金额 (万/亿)
 * @param num 数字
 * @param digits 小数位数,默认 2
 * @returns 格式化后的字符串
 *
 * @example
 * formatMoney(1234) // '1234元'
 * formatMoney(12345) // '1.23万'
 * formatMoney(123456789) // '1.23亿'
 */
export function formatMoney(num: number, digits = 2): string {
  const si = [
    { value: 1e8, symbol: '亿' },
    { value: 1e4, symbol: '万' }
  ]
  for (const item of si) {
    if (num >= item.value) {
      return (
        (num / item.value).toFixed(digits).replace(/\.0+$|(\.[0-9]*[1-9])0+$/, '$1') + item.symbol
      )
    }
  }
  return num.toString() + '元'
}

/**
 * 格式化数字为千分位分隔
 * @param num 数字
 * @returns 格式化后的字符串
 *
 * @example
 * formatThousand(10000) // '10,000'
 * formatThousand(1234567) // '1,234,567'
 */
export function formatThousand(num: number): string {
  return (+num || 0).toString().replace(/^-?\d+/g, m => m.replace(/(?=(?!\b)(\d{3})+$)/g, ','))
}

/**
 * 限制数字显示上限
 * @param num 数字
 * @param max 上限,默认 100
 * @returns 格式化后的字符串
 *
 * @example
 * formatNumberLimit(50) // 50
 * formatNumberLimit(100) // '99+'
 * formatNumberLimit(200, 500) // 200
 */
export function formatNumberLimit(num: number, max = 100): number | string {
  if (num < max) return num
  return `${max - 1}+`
}

// ==================== 字符串格式化 ====================

/**
 * 首字母大写
 * @param str 字符串
 * @returns 首字母大写的字符串
 *
 * @example
 * uppercaseFirst('hello') // 'Hello'
 */
export function uppercaseFirst(str: string): string {
  return str.charAt(0).toUpperCase() + str.slice(1)
}

// ==================== 文件类型识别 ====================

/**
 * 根据文件名识别文件类型
 * @param filename 文件名
 * @returns 文件类型字符串
 *
 * @example
 * getFileType('test.pdf') // 'PDF'
 * getFileType('image.jpg') // 'Image'
 * getFileType('document.docx') // 'Word'
 */
export function getFileType(filename: string): string {
  const ext = filename.split('.').pop()?.toLowerCase() || ''

  // 文档类型
  const documentTypes: Record<string, string> = {
    doc: 'Word',
    docx: 'Word',
    rtf: 'Word'
  }

  // 表格类型
  const spreadsheetTypes: Record<string, string> = {
    xls: 'Excel',
    xlsx: 'Excel',
    csv: 'Excel'
  }

  // 演示文稿类型
  const presentationTypes: Record<string, string> = {
    ppt: 'PPT',
    pptx: 'PPT'
  }

  // 图片类型
  const imageTypes: Record<string, string> = {
    jpg: 'Image',
    jpeg: 'Image',
    png: 'Image',
    gif: 'Image',
    svg: 'Image',
    webp: 'Image',
    avif: 'Image'
  }

  // 文本类型
  const textTypes: Record<string, string> = {
    txt: 'Text',
    md: 'Markdown',
    markdown: 'Markdown',
    json: 'JSON',
    xml: 'XML',
    html: 'HTML',
    htm: 'HTML',
    css: 'CSS',
    js: 'JavaScript',
    ts: 'TypeScript',
    py: 'Python',
    java: 'Java',
    cpp: 'C++',
    c: 'C',
    php: 'PHP',
    sql: 'SQL'
  }

  // 压缩包类型
  const archiveTypes: Record<string, string> = {
    zip: 'Archive',
    rar: 'Archive',
    '7z': 'Archive',
    tar: 'Archive',
    gz: 'Archive'
  }

  // 视频类型
  const videoTypes: Record<string, string> = {
    mp4: 'Video',
    avi: 'Video',
    mov: 'Video',
    wmv: 'Video',
    flv: 'Video',
    mkv: 'Video',
    webm: 'Video'
  }

  // 音频类型
  const audioTypes: Record<string, string> = {
    mp3: 'Audio',
    wav: 'Audio',
    flac: 'Audio',
    aac: 'Audio',
    ogg: 'Audio'
  }

  // PDF 类型
  const pdfTypes: Record<string, string> = {
    pdf: 'PDF'
  }

  // 检查所有类型映射
  if (documentTypes[ext]) return documentTypes[ext]
  if (spreadsheetTypes[ext]) return spreadsheetTypes[ext]
  if (presentationTypes[ext]) return presentationTypes[ext]
  if (imageTypes[ext]) return imageTypes[ext]
  if (textTypes[ext]) return textTypes[ext]
  if (archiveTypes[ext]) return archiveTypes[ext]
  if (videoTypes[ext]) return videoTypes[ext]
  if (audioTypes[ext]) return audioTypes[ext]
  if (pdfTypes[ext]) return pdfTypes[ext]

  // 默认返回
  return 'File'
}

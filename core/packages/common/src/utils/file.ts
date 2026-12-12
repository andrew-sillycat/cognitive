/**
 * 文件处理工具函数
 * @module @dintal/common/utils/file
 * @description 提供文件类型检测(Magic Number)、Blob 转换等功能
 */

/**
 * Blob 转十六进制字符串
 * @param blob Blob 对象
 * @returns Promise<string> 十六进制字符串
 *
 * @example
 * const hex = await blobToString(file.slice(0, 6))
 * // '47 49 46 38 39 61'
 */
export function blobToString(blob: Blob): Promise<string> {
  return new Promise(resolve => {
    const reader = new FileReader()
    reader.onload = () => {
      const buffer = new Uint8Array(reader.result as ArrayBuffer)
      const ret = Array.from(buffer)
        .map(v => v.toString(16).toUpperCase().padStart(2, '0'))
        .join(' ')
      resolve(ret)
    }
    reader.readAsArrayBuffer(blob)
  })
}

/**
 * Blob 转 DataURL
 * @param blob Blob 对象
 * @returns Promise<string> DataURL 字符串
 *
 * @example
 * const dataUrl = await blobToDataUrl(file)
 * // 'data:image/png;base64,...'
 */
export function blobToDataUrl(blob: Blob): Promise<string | ArrayBuffer | null> {
  return new Promise(resolve => {
    const reader = new FileReader()
    reader.onload = () => {
      resolve(reader.result)
    }
    reader.readAsDataURL(blob)
  })
}

/**
 * 检测是否为 GIF 图片 (通过 Magic Number)
 * @param file File 对象
 * @returns Promise<boolean>
 *
 * @example
 * if (await isGif(file)) {
 *   console.log('This is a GIF image')
 * }
 */
export async function isGif(file: File | Blob): Promise<boolean> {
  // GIF89a 和 GIF87a
  // 前面6个十六进制: '47 49 46 38 39 61' 或 '47 49 46 38 37 61'
  const ret = await blobToString(file.slice(0, 6))
  return ret === '47 49 46 38 39 61' || ret === '47 49 46 38 37 61'
}

/**
 * 检测是否为 PNG 图片 (通过 Magic Number)
 * @param file File 对象
 * @returns Promise<boolean>
 *
 * @example
 * if (await isPng(file)) {
 *   console.log('This is a PNG image')
 * }
 */
export async function isPng(file: File | Blob): Promise<boolean> {
  // PNG 文件头: '89 50 4E 47 0D 0A 1A 0A'
  const ret = await blobToString(file.slice(0, 8))
  return ret === '89 50 4E 47 0D 0A 1A 0A'
}

/**
 * 检测是否为 JPG 图片 (通过 Magic Number)
 * @param file File 对象
 * @returns Promise<boolean>
 *
 * @example
 * if (await isJpg(file)) {
 *   console.log('This is a JPG image')
 * }
 */
export async function isJpg(file: File | Blob): Promise<boolean> {
  // JPG 文件头: 'FF D8', 文件尾: 'FF D9'
  const len = file.size
  const start = await blobToString(file.slice(0, 2))
  const tail = await blobToString(file.slice(-2, len))
  return start === 'FF D8' && tail === 'FF D9'
}

/**
 * 检测是否为图片 (GIF/PNG/JPG)
 * @param file File 对象
 * @returns Promise<boolean>
 *
 * @example
 * if (await isImage(file)) {
 *   console.log('This is an image')
 * }
 */
export async function isImage(file: File | Blob): Promise<boolean> {
  return (await isJpg(file)) || (await isPng(file)) || (await isGif(file))
}

/**
 * 检测是否为 PDF 文件 (通过 Magic Number)
 * @param file File 对象
 * @returns Promise<boolean>
 *
 * @example
 * if (await isPDF(file)) {
 *   console.log('This is a PDF file')
 * }
 */
export async function isPDF(file: File | Blob): Promise<boolean> {
  // PDF 文件头: '25 50 44 46 2D 31 2E' (%PDF-1.)
  const ret = await blobToString(file.slice(0, 7))
  return ret === '25 50 44 46 2D 31 2E'
}

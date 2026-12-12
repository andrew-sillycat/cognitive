import { createLogger } from '@dintal/common'

const logger = createLogger('FilePreview')

/** 文件类型枚举 (对应 FileView 子组件) */
export const FileTypeEnum = {
  Pdf: 'pdf',
  Docx: 'docx',
  Doc: 'doc',
  Ppt: 'ppt',
  Sheet: 'sheet', // xlsx, xls, csv
  Image: 'image',
  Video: 'video',
  Audio: 'audio',
  Txt: 'txt',
  Unknown: 'unknown'
} as const

export type FileType = (typeof FileTypeEnum)[keyof typeof FileTypeEnum]

/** 解析后的文件数据 */
export interface ParsedFile {
  /** 文件名 */
  name: string
  /** 文件 URL */
  location: string
  /** 文件类型 */
  fileType: FileType
  /** 下载 URL (可选) */
  downloadUrl?: string
}

/** 文件扩展名到类型的映射表 */
const FILE_EXT_TO_TYPE_MAP: Record<string, FileType> = {
  // Office 文档
  docx: FileTypeEnum.Docx,
  doc: FileTypeEnum.Doc,
  ppt: FileTypeEnum.Ppt,
  pptx: FileTypeEnum.Ppt,

  // 表格
  xlsx: FileTypeEnum.Sheet,
  xls: FileTypeEnum.Sheet,
  csv: FileTypeEnum.Sheet,

  // PDF
  pdf: FileTypeEnum.Pdf,

  // 图片
  png: FileTypeEnum.Image,
  jpg: FileTypeEnum.Image,
  jpeg: FileTypeEnum.Image,
  gif: FileTypeEnum.Image,
  webp: FileTypeEnum.Image,

  // 视频
  mp4: FileTypeEnum.Video,
  mov: FileTypeEnum.Video,
  webm: FileTypeEnum.Video,
  avi: FileTypeEnum.Video,
  wmv: FileTypeEnum.Video,
  flv: FileTypeEnum.Video,

  // 音频
  mp3: FileTypeEnum.Audio,
  wav: FileTypeEnum.Audio,
  ogg: FileTypeEnum.Audio,
  aac: FileTypeEnum.Audio,
  flac: FileTypeEnum.Audio,

  // 文本
  txt: FileTypeEnum.Txt,
  md: FileTypeEnum.Txt
}

/**
 * 获取文件扩展名
 */
export function getFileExtension(filename: string): string {
  const match = filename.match(/\.([^.]+)$/)
  return match?.[1]?.toLowerCase() || ''
}

/**
 * 根据文件名判断文件类型
 */
export function getFileType(filename: string): FileType {
  const ext = getFileExtension(filename)
  return FILE_EXT_TO_TYPE_MAP[ext] || FileTypeEnum.Unknown
}

/**
 * 从 segment 中解析文件数据
 * @param segment - 完整的 segment 对象
 */
export function parseSegmentToFile(segment: any): ParsedFile | null {
  try {
    // 1. 解析 content (JSON 字符串)
    let contentData: any
    try {
      contentData = JSON.parse(segment.content || '[]')
    } catch {
      logger.error('Failed to parse segment content', { content: segment.content })
      return null
    }

    // 2. 提取第一个文件 (单文件预览)
    let fileData: any
    if (Array.isArray(contentData)) {
      fileData = contentData[0]
    } else {
      fileData = contentData
    }

    if (!fileData) {
      logger.warn('No file data found in segment')
      return null
    }

    // 3. 统一字段名称处理 (兼容 name 和 filename)
    const name = fileData.name || fileData.filename || fileData.file_name || '未知文件'
    const location = fileData.location || ''

    if (!location) {
      logger.warn('File data has no location', fileData)
      return null
    }

    return {
      name,
      location,
      fileType: getFileType(name),
      downloadUrl: fileData.download_url || fileData.downloadUrl
    }
  } catch (error) {
    logger.error('Failed to parse segment to file', { segment, error })
    return null
  }
}

/**
 * 从 segment 中解析多个文件数据
 * @param segment - 完整的 segment 对象
 * @returns 文件数组
 */
export function parseSegmentToFiles(segment: any): ParsedFile[] {
  try {
    // 1. 解析 content (JSON 字符串)
    let contentData: any
    try {
      contentData = JSON.parse(segment.content || '[]')
    } catch {
      logger.error('Failed to parse segment content', { content: segment.content })
      return []
    }

    // 2. 转换为数组
    const filesArray = Array.isArray(contentData) ? contentData : [contentData]

    // 3. 解析每个文件
    return filesArray
      .map(fileData => {
        // 统一字段名称处理
        const name = fileData.name || fileData.filename || fileData.file_name || '未知文件'
        const location = fileData.location || ''

        if (!location) {
          logger.warn('File data has no location', fileData)
          return null
        }

        return {
          name,
          location,
          fileType: getFileType(name),
          downloadUrl: fileData.download_url || fileData.downloadUrl
        }
      })
      .filter(Boolean) as ParsedFile[]
  } catch (error) {
    logger.error('Failed to parse segment to files', { segment, error })
    return []
  }
}

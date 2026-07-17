<template>
  <img class="file-icon" :src="iconSrc" :alt="altText" :style="iconStyle" @error="handleImageError" />
</template>

<script setup lang="ts">
import { createLogger } from '@dintal/common'
import { computed, ref } from 'vue'
import iconAvi from './images/file_avi.png'
import iconDoc from './images/file_doc.png'
import iconDocx from './images/file_docx.png'
import iconEpub from './images/file_epub.png'
import iconGif from './images/file_gif.png'
import iconJpeg from './images/file_jpeg.png'
import iconJpg from './images/file_jpg.png'
import iconM4a from './images/file_m4a.png'
import iconM4v from './images/file_m4v.png'
import iconMd from './images/file_md.png'
import iconMp3 from './images/file_mp3.png'
import iconMp4 from './images/file_mp4.png'
import iconMpeg from './images/file_mpeg.png'
import iconMpg from './images/file_mpg.png'
import iconPdf from './images/file_pdf.png'
import iconPng from './images/file_png.png'
// 导入所有文件类型图标
import iconPpt from './images/file_ppt.png'
import iconTxt from './images/file_txt.png'
import iconUnknown from './images/file_unknown.png'
import iconWav from './images/file_wav.png'
import iconWmv from './images/file_wmv.png'
import iconWps from './images/file_wps.png'
import iconXls from './images/file_xls.png'
import iconXlsx from './images/file_xlsx.png'
import iconZip from './images/file_zip.png'
import iconCode from './images/file_code.png'
import iconFile from './images/file_file.png'

const logger = createLogger('FileIcon')

export interface FileIconProps {
  /**
   * 自定义图标 URL (优先级最高)
   */
  icon?: string
  /**
   * 文件名 (通过扩展名自动匹配图标)
   */
  filename?: string
  /**
   * 文件扩展名 (直接指定扩展名)
   */
  extension?: string
  /**
   * 图标宽度 (未指定时继承父元素)
   */
  width?: string | number
  /**
   * 图标高度 (未指定时继承父元素)
   */
  height?: string | number
  /**
   * 图标加载失败时的替代文本
   */
  alt?: string
}

const props = withDefaults(defineProps<FileIconProps>(), {
  icon: undefined,
  filename: undefined,
  extension: undefined,
  width: undefined,
  height: undefined,
  alt: 'File Icon'
})

// 文件类型图标映射表
const iconMap: Record<string, string> = {
  // 文档类
  txt: iconTxt,
  md: iconMd,
  pdf: iconPdf,
  doc: iconDoc,
  docx: iconDocx,
  wps: iconWps,
  xls: iconXls,
  xlsx: iconXlsx,
  ppt: iconPpt,
  epub: iconEpub,

  // 图片类
  png: iconPng,
  jpg: iconJpg,
  jpeg: iconJpeg,
  gif: iconGif,

  // 音频类
  wav: iconWav,
  mp3: iconMp3,
  m4a: iconM4a,

  // 视频类
  avi: iconAvi,
  wmv: iconWmv,
  mp4: iconMp4,
  m4v: iconM4v,
  mpg: iconMpg,
  mpeg: iconMpeg,

  // 压缩文件类
  zip: iconZip,
  rar: iconZip,
  '7z': iconZip,
  tar: iconZip,
  gz: iconZip,

  // 代码文件类
  js: iconCode,
  ts: iconCode,
  vue: iconCode,
  jsx: iconCode,
  tsx: iconCode,
  html: iconCode,
  css: iconCode,
  scss: iconCode,
  sass: iconCode,
  less: iconCode,
  json: iconCode,
  xml: iconCode,
  yaml: iconCode,
  yml: iconCode,
  py: iconCode,
  java: iconCode,
  c: iconCode,
  cpp: iconCode,
  go: iconCode,
  rs: iconCode,
  sh: iconCode,
  bash: iconCode,
  sql: iconCode,

  // 通用文件类
  file: iconFile
}

// 图片加载失败标志
const imageLoadError = ref(false)

/**
 * 标准化扩展名 (移除前导点号,转换为小写)
 * @param ext 扩展名 (可能是 'md', '.md', 'MD', '.MD' 等格式)
 * @returns 标准化后的扩展名 (如 'md')
 */
const normalizeExtension = (ext: string): string => {
  if (!ext) return ''
  // 移除前导点号,转换为小写
  return ext.startsWith('.') ? ext.slice(1).toLowerCase() : ext.toLowerCase()
}

/**
 * 从文件名提取扩展名
 */
const extractExtension = (filename: string): string => {
  const ext = filename.split('.').pop() || ''
  return normalizeExtension(ext)
}

/**
 * 获取文件类型图标
 */
const getFileTypeIcon = (): string => {
  // 1. 优先使用自定义图标
  if (props.icon) {
    return props.icon
  }

  // 2. 使用 extension 属性
  if (props.extension) {
    const ext = normalizeExtension(props.extension)
    return iconMap[ext] || iconUnknown
  }

  // 3. 从 filename 提取扩展名
  if (props.filename) {
    const ext = extractExtension(props.filename)
    return iconMap[ext] || iconUnknown
  }

  // 4. 默认返回未知文件类型图标
  return iconUnknown
}

/**
 * 计算图标 src
 */
const iconSrc = computed(() => {
  if (imageLoadError.value) {
    return iconUnknown
  }
  return getFileTypeIcon()
})

/**
 * 计算图标样式
 */
const iconStyle = computed(() => {
  const style: Record<string, string> = {}

  if (props.width !== undefined) {
    style.width = typeof props.width === 'number' ? `${props.width}px` : props.width
  }

  if (props.height !== undefined) {
    style.height = typeof props.height === 'number' ? `${props.height}px` : props.height
  }

  return style
})

/**
 * 计算替代文本
 */
const altText = computed(() => {
  if (props.alt) {
    return props.alt
  }

  if (props.filename) {
    return props.filename
  }

  if (props.extension) {
    return `${props.extension} file`
  }

  return 'File Icon'
})

/**
 * 处理图片加载失败
 */
const handleImageError = () => {
  if (!imageLoadError.value) {
    imageLoadError.value = true
    logger.warn('Failed to load file icon:', {
      icon: props.icon,
      filename: props.filename,
      extension: props.extension
    })
  }
}
</script>

<style scoped>
.file-icon {
  flex-shrink: 0;
  object-fit: contain;
  vertical-align: middle;
  width: inherit;
  height: inherit;
}
</style>

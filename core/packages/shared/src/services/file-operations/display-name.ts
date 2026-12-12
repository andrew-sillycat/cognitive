import type { WorkspaceFileItem } from '../../types/workspace'
import {
  fileNameFieldConfigs,
  type FileNameFieldConfig
} from './file-name-config'

type SegmentRecord = Record<string, unknown>

const mimeTypeExtensionMap: Record<string, string> = {
  'application/pdf': '.pdf',
  'text/plain': '.txt',
  'text/markdown': '.md',
  'application/msword': '.doc',
  'application/vnd.openxmlformats-officedocument.wordprocessingml.document': '.docx',
  'application/vnd.ms-excel': '.xls',
  'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet': '.xlsx',
  'image/png': '.png',
  'image/jpeg': '.jpg',
  'image/jpg': '.jpg'
}

function getSegment(item: WorkspaceFileItem): SegmentRecord | null {
  if (!item.segment || typeof item.segment !== 'object') {
    return null
  }
  return item.segment
}

function extractValue(obj: unknown, path: string): unknown {
  if (!obj || !path) {
    return null
  }

  const keys = path.split('.')
  let value: unknown = obj

  for (const key of keys) {
    if (value == null) {
      return null
    }

    const arrayIndex = Number.parseInt(key, 10)
    if (!Number.isNaN(arrayIndex) && Array.isArray(value)) {
      value = value[arrayIndex]
      continue
    }

    if (typeof value === 'object' && key in (value as Record<string, unknown>)) {
      value = (value as Record<string, unknown>)[key]
      continue
    }

    return null
  }

  return value
}

function getConfig(item: WorkspaceFileItem): FileNameFieldConfig | null {
  const segment = getSegment(item)
  const segmentType = segment?.type

  if (typeof segmentType === 'string' && fileNameFieldConfigs[segmentType]) {
    return fileNameFieldConfigs[segmentType] ?? null
  }

  if (item.mime_type && fileNameFieldConfigs[item.mime_type]) {
    return fileNameFieldConfigs[item.mime_type] ?? null
  }

  if (item.extension && fileNameFieldConfigs[item.extension]) {
    return fileNameFieldConfigs[item.extension] ?? null
  }

  return fileNameFieldConfigs['*'] ?? null
}

function extractName(segment: SegmentRecord, config: FileNameFieldConfig): string {
  let nameFieldPath = config.nameField
  let fallbackFieldPath = config.fallbackField

  if (config.useDynamicType) {
    const segmentType = typeof segment.type === 'string' ? segment.type : ''
    nameFieldPath = nameFieldPath.replace('{type}', segmentType)
    if (fallbackFieldPath) {
      fallbackFieldPath = fallbackFieldPath.replace('{type}', segmentType)
    }
  }

  const primary = extractValue(segment, nameFieldPath)
  if (typeof primary === 'string' && primary.trim()) {
    return primary
  }

  if (fallbackFieldPath) {
    const fallback = extractValue(segment, fallbackFieldPath)
    if (typeof fallback === 'string' && fallback.trim()) {
      return fallback
    }
  }

  return ''
}

function getSegmentConfig(segment: SegmentRecord): FileNameFieldConfig | null {
  const segmentType = segment.type

  if (typeof segmentType === 'string' && fileNameFieldConfigs[segmentType]) {
    return fileNameFieldConfigs[segmentType] ?? null
  }

  return fileNameFieldConfigs['*'] ?? null
}

function hasExtension(filename: string): boolean {
  return /\.[^./\\]+$/.test(filename)
}

function normalizeExtension(extension?: string | null): string {
  if (!extension) {
    return ''
  }

  const trimmedExtension = extension.trim()
  if (!trimmedExtension) {
    return ''
  }

  return trimmedExtension.startsWith('.') ? trimmedExtension : `.${trimmedExtension}`
}

function getExtensionFromMimeType(mimeType?: string | null): string {
  if (!mimeType) {
    return ''
  }

  return mimeTypeExtensionMap[mimeType] || ''
}

function ensureDownloadFilename(filename: string, item: WorkspaceFileItem): string {
  const trimmedFilename = filename.trim()
  if (!trimmedFilename || hasExtension(trimmedFilename)) {
    return trimmedFilename
  }

  const extension = normalizeExtension(item.extension) || getExtensionFromMimeType(item.mime_type)
  if (!extension) {
    return trimmedFilename
  }

  return `${trimmedFilename}${extension}`
}

/**
 * 直接从 segment 对象解析展示名 (用于非 WorkspaceFileItem 场景, 如 OutFileShow)
 */
export function resolveSegmentDisplayName(segment: SegmentRecord, fallback?: string): string {
  if (segment && typeof segment === 'object') {
    const config = getSegmentConfig(segment)
    if (config) {
      const displayName = extractName(segment, config)
      if (displayName) {
        return displayName
      }
    }
  }

  return fallback || ''
}

export function resolveDisplayName(item: WorkspaceFileItem): string {
  const segment = getSegment(item)

  if (segment) {
    const config = getConfig(item)
    if (config) {
      const displayName = extractName(segment, config)
      if (displayName) {
        return displayName
      }
    }
  }

  return item.doc_title || item.original_filename || item.name || 'file'
}

export function resolveDownloadDisplayName(item: WorkspaceFileItem): string {
  const filename = item.original_filename?.trim() || resolveDisplayName(item)
  return ensureDownloadFilename(filename || 'file', item)
}

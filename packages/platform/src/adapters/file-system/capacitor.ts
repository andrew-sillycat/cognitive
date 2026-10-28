/**
 * Capacitor Platform File System Adapter
 * 使用 @capacitor/filesystem 和 @capacitor/share 实现移动端文件操作
 */

import { Directory, Filesystem } from '@capacitor/filesystem'
import { Share } from '@capacitor/share'
import { createLogger } from '@dintal/common'
import type {
	FileInfo,
	FileOperationResult,
	FileSystemAdapter,
	SaveFileOptions
} from '../../types/file-system'

const logger = createLogger('FileSystem:Capacitor')

/**
 * 单次经 Capacitor 桥传给原生的 base64 不宜过大 (Android Binder 等限制)，
 * 超过该阈值则分块 writeFile + appendFile。
 */
const FILE_WRITE_CHUNK_BYTES = 256 * 1024

/**
 * 检查并请求文件系统权限
 */
async function checkAndRequestPermissions(): Promise<boolean> {
  try {
    // 检查当前权限状态
    const permissionStatus = await Filesystem.checkPermissions()
    logger.info('Current filesystem permissions:', permissionStatus)

    // 如果没有权限,请求权限
    if (permissionStatus.publicStorage !== 'granted') {
      const requestResult = await Filesystem.requestPermissions()
      logger.info('Permission request result:', requestResult)
      return requestResult.publicStorage === 'granted'
    }

    return true
  } catch (error) {
    // 权限 API 可能在某些平台不可用,或者不需要权限 (应用内目录)
    logger.warn('Permission check/request failed (may not be required):', error)
    return true // 继续尝试操作
  }
}

/**
 * Blob 转 Base64
 */
function blobToBase64(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onloadend = () => {
      if (typeof reader.result === 'string') {
        // 移除 data:image/png;base64, 前缀
        const parts = reader.result.split(',')
        const base64 = parts[1]
        if (!base64) {
          reject(new Error('Invalid base64 data'))
          return
        }
        resolve(base64)
      } else {
        reject(new Error('Failed to convert blob to base64'))
      }
    }
    reader.onerror = reject
    reader.readAsDataURL(blob)
  })
}

/**
 * 分块写入二进制 Blob，避免单次 base64 过大导致 Android Java 层异常
 */
async function writeBlobChunked(
  blob: Blob,
  path: string,
  directory: Directory,
  recursive: boolean
): Promise<{ uri: string }> {
  if (blob.size === 0) {
    return Filesystem.writeFile({
      path,
      data: '',
      directory,
      recursive
    })
  }

  let first = true
  let lastUri = ''

  for (let offset = 0; offset < blob.size; offset += FILE_WRITE_CHUNK_BYTES) {
    const end = Math.min(offset + FILE_WRITE_CHUNK_BYTES, blob.size)
    const slice = blob.slice(offset, end)
    const base64Data = await blobToBase64(slice)

    if (first) {
      const result = await Filesystem.writeFile({
        path,
        data: base64Data,
        directory,
        recursive
      })
      lastUri = result.uri
      first = false
    } else {
      await Filesystem.appendFile({
        path,
        data: base64Data,
        directory
      })
    }
  }

  return { uri: lastUri }
}

/**
 * Base64 转 Blob
 */
function base64ToBlob(base64: string): Blob {
  const byteCharacters = atob(base64)
  const byteNumbers = new Array(byteCharacters.length)

  for (let i = 0; i < byteCharacters.length; i++) {
    byteNumbers[i] = byteCharacters.charCodeAt(i)
  }

  const byteArray = new Uint8Array(byteNumbers)
  return new Blob([byteArray])
}

/**
 * Capacitor 平台文件系统适配器
 */
export const capacitorFileSystemAdapter: FileSystemAdapter = {
  /**
   * 保存 Blob 文件到本地
   */
  async saveFile(blob: Blob, options: SaveFileOptions): Promise<FileOperationResult> {
    try {
      const { filename, directory = Directory.Documents, share = false } = options

      // 1. 检查并请求权限 (如果需要)
      const hasPermission = await checkAndRequestPermissions()
      if (!hasPermission) {
        logger.error('Filesystem permission denied by user')
        return {
          success: false,
          error: 'Filesystem permission denied'
        }
      }

      // 2. 保存到文件系统 (大文件分块，避免桥传超大 base64 触发 Java 异常)
      const saveDirectory = share ? Directory.Cache : directory
      const result =
        blob.size <= FILE_WRITE_CHUNK_BYTES
          ? await Filesystem.writeFile({
              path: filename,
              data: await blobToBase64(blob),
              directory: saveDirectory,
              recursive: true
            })
          : await writeBlobChunked(blob, filename, saveDirectory, true)

      if (blob.size > FILE_WRITE_CHUNK_BYTES) {
        logger.info('File saved in chunks (capacitor)', {
          filename,
          size: blob.size,
          chunkBytes: FILE_WRITE_CHUNK_BYTES
        })
      }

      logger.info('File saved successfully (capacitor):', { uri: result.uri, filename })

      // 4. 如果需要分享
      if (share) {
        await Share.share({
          title: filename,
          url: result.uri
        })
        logger.info('File shared successfully:', filename)
      }

      return {
        success: true,
        uri: result.uri
      }
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Unknown error'
      logger.error('Failed to save file (capacitor):', error)

      return {
        success: false,
        error: errorMessage
      }
    }
  },

  /**
   * 从 URL 下载文件
   */
  async downloadFromUrl(
    url: string,
    filename: string,
    options?: Omit<SaveFileOptions, 'filename'>
  ): Promise<FileOperationResult> {
    try {
      logger.info('Downloading file from URL (capacitor):', { url, filename })

      const response = await fetch(url)
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`)
      }

      const blob = await response.blob()
      return await this.saveFile(blob, { ...options, filename })
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Unknown error'
      logger.error('Failed to download file from URL (capacitor):', error)

      return {
        success: false,
        error: errorMessage
      }
    }
  },

  /**
   * 读取本地文件
   */
  async readFile(filename: string, directory: Directory = Directory.Documents): Promise<Blob> {
    try {
      const result = await Filesystem.readFile({
        path: filename,
        directory: directory
      })

      const base64Data = result.data as string
      const blob = base64ToBlob(base64Data)

      logger.info('File read successfully (capacitor):', filename)
      return blob
    } catch (error) {
      logger.error('Failed to read file (capacitor):', error)
      throw error
    }
  },

  /**
   * 删除本地文件
   */
  async deleteFile(filename: string, directory: Directory = Directory.Documents): Promise<void> {
    try {
      await Filesystem.deleteFile({
        path: filename,
        directory: directory
      })
      logger.info('File deleted successfully (capacitor):', filename)
    } catch (error) {
      logger.error('Failed to delete file (capacitor):', error)
      throw error
    }
  },

	/**
	 * 检查文件是否存在
	 */
	async fileExists(filename: string, directory: Directory = Directory.Documents): Promise<boolean> {
		try {
			await Filesystem.stat({
				path: filename,
				directory: directory
			})
			return true
		} catch {
			return false
		}
	},

	/**
	 * 列出目录下的文件
	 */
	async readdir(path: string, directory: Directory = Directory.Data): Promise<FileInfo[]> {
		try {
			const result = await Filesystem.readdir({
				path,
				directory
			})

			logger.info('Directory read successfully (capacitor):', { path, count: result.files.length })

			return result.files.map(file => ({
				name: file.name,
				size: file.size,
				mtime: file.mtime,
				uri: file.uri,
				type: file.type
			}))
		} catch (error) {
			logger.error('Failed to read directory (capacitor):', error)
			throw error
		}
	},

	/**
	 * 创建目录
	 */
	async mkdir(
		path: string,
		directory: Directory = Directory.Data,
		recursive = true
	): Promise<void> {
		try {
			await Filesystem.mkdir({
				path,
				directory,
				recursive
			})
			logger.info('Directory created successfully (capacitor):', path)
		} catch (error) {
			// 目录已存在时忽略错误
			const errorMessage = error instanceof Error ? error.message : ''
			if (errorMessage.includes('already exists') || errorMessage.includes('File exists')) {
				logger.debug('Directory already exists (capacitor):', path)
				return
			}
			logger.error('Failed to create directory (capacitor):', error)
			throw error
		}
	},

	/**
	 * 获取文件信息
	 */
	async stat(filename: string, directory: Directory = Directory.Data): Promise<FileInfo> {
		try {
			const result = await Filesystem.stat({
				path: filename,
				directory
			})

			logger.info('File stat retrieved successfully (capacitor):', filename)

			return {
				name: filename.split('/').pop() || filename,
				size: result.size,
				mtime: result.mtime,
				uri: result.uri,
				type: result.type
			}
		} catch (error) {
			logger.error('Failed to get file stat (capacitor):', error)
			throw error
		}
	},

	/**
	 * 清空目录 (删除目录及其内容)
	 */
	async clearDirectory(
		path: string,
		directory: Directory = Directory.Data,
		recursive = true
	): Promise<void> {
		try {
			await Filesystem.rmdir({
				path,
				directory,
				recursive
			})

			logger.info('Directory cleared successfully (capacitor):', { path, recursive })
		} catch (error) {
			// 目录不存在时忽略错误
			const errorMessage = error instanceof Error ? error.message : ''
			if (errorMessage.includes('does not exist') || errorMessage.includes('not found')) {
				logger.debug('Directory does not exist (capacitor):', path)
				return
			}
			logger.error('Failed to clear directory (capacitor):', error)
			throw error
		}
	}
}

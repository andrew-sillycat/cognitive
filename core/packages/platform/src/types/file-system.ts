/**
 * File System Types
 * 文件系统相关类型定义
 */

import type { Directory } from '@capacitor/filesystem'

/**
 * 保存文件选项
 */
export interface SaveFileOptions {
  /** 文件名 */
  filename: string
  /** 保存目录 (仅 Capacitor 平台) */
  directory?: Directory
  /** MIME 类型 */
  mimeType?: string
  /** 是否显示分享菜单 (仅 Capacitor 平台) */
  share?: boolean
}

/**
 * 文件操作结果
 */
export interface FileOperationResult {
  /** 是否成功 */
  success: boolean
  /** 文件 URI (Capacitor 平台返回) */
  uri?: string
  /** 错误信息 */
  error?: string
}

/**
 * 文件信息
 */
export interface FileInfo {
	/** 文件名 */
	name: string
	/** 文件大小 (字节) */
	size: number
	/** 修改时间 (毫秒时间戳) */
	mtime: number
	/** 文件 URI */
	uri: string
	/** 是否是目录 */
	type: 'file' | 'directory'
}

/**
 * 文件系统适配器接口
 */
export interface FileSystemAdapter {
	/**
	 * 保存 Blob 文件
	 */
	saveFile(blob: Blob, options: SaveFileOptions): Promise<FileOperationResult>

	/**
	 * 从 URL 下载并保存文件
	 */
	downloadFromUrl(
		url: string,
		filename: string,
		options?: Omit<SaveFileOptions, 'filename'>
	): Promise<FileOperationResult>

	/**
	 * 读取本地文件 (仅 Capacitor 支持)
	 */
	readFile?(filename: string, directory?: Directory): Promise<Blob>

	/**
	 * 删除本地文件 (仅 Capacitor 支持)
	 */
	deleteFile?(filename: string, directory?: Directory): Promise<void>

	/**
	 * 检查文件是否存在 (仅 Capacitor 支持)
	 */
	fileExists?(filename: string, directory?: Directory): Promise<boolean>

	/**
	 * 列出目录下的文件 (仅 Capacitor 支持)
	 * @param path 目录路径
	 * @param directory 目录类型
	 * @returns 文件信息列表
	 */
	readdir?(path: string, directory?: Directory): Promise<FileInfo[]>

	/**
	 * 创建目录 (仅 Capacitor 支持)
	 * @param path 目录路径
	 * @param directory 目录类型
	 * @param recursive 是否递归创建
	 */
	mkdir?(path: string, directory?: Directory, recursive?: boolean): Promise<void>

	/**
	 * 获取文件信息 (仅 Capacitor 支持)
	 * @param filename 文件路径
	 * @param directory 目录类型
	 * @returns 文件信息
	 */
	stat?(filename: string, directory?: Directory): Promise<FileInfo>

	/**
	 * 清空目录 (仅 Capacitor 支持)
	 * @param path 目录路径
	 * @param directory 目录类型
   * @param recursive 是否递归删除目录内容
	 */
	clearDirectory?(path: string, directory?: Directory, recursive?: boolean): Promise<void>
}

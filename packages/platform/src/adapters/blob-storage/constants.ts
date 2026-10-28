import localforage from 'localforage'

/**
 * BlobStorage 适配器常量配置
 */

/** Blob 存储实例名称 */
export const BLOB_STORAGE_NAME = 'dintal-blob-storage'

/** Web BlobStorage Logger 名称 */
export const LOGGER_NAME_WEB = 'WebBlobStorage'

/** Capacitor BlobStorage Logger 名称 */
export const LOGGER_NAME_CAPACITOR = 'CapacitorBlobStorage'

/** Electron BlobStorage Logger 名称 */
export const LOGGER_NAME_ELECTRON = 'ElectronBlobStorage'

/**
 * localforage 驱动配置
 * 按优先级排序: IndexedDB > WebSQL > localStorage
 */
export const STORAGE_DRIVERS = [localforage.INDEXEDDB, localforage.WEBSQL, localforage.LOCALSTORAGE]

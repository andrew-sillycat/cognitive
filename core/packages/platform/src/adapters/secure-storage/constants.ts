import localforage from 'localforage'

/**
 * SecureStorage 适配器常量配置
 */

/** 安全存储实例名称 */
export const SECURE_STORAGE_NAME = 'dintal-secure-storage'

/** Web SecureStorage Logger 名称 */
export const LOGGER_NAME_WEB = 'WebSecureStorage'

/** Capacitor SecureStorage Logger 名称 */
export const LOGGER_NAME_CAPACITOR = 'CapacitorSecureStorage'

/** Electron SecureStorage Logger 名称 */
export const LOGGER_NAME_ELECTRON = 'ElectronSecureStorage'

/**
 * localforage 驱动配置
 * 按优先级排序: IndexedDB > WebSQL > localStorage
 */
export const STORAGE_DRIVERS = [localforage.INDEXEDDB, localforage.WEBSQL, localforage.LOCALSTORAGE]

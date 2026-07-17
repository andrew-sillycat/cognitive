import localforage from 'localforage'

/**
 * Storage 适配器常量配置
 */

/** 存储实例名称 */
export const STORAGE_NAME = 'dintal-storage'

/** Web Storage Logger 名称 */
export const LOGGER_NAME_WEB = 'WebStorage'

/** Capacitor Storage Logger 名称 */
export const LOGGER_NAME_CAPACITOR = 'CapacitorStorage'

/** Electron Storage Logger 名称 */
export const LOGGER_NAME_ELECTRON = 'ElectronStorage'

/**
 * localforage 驱动配置
 * 按优先级排序: IndexedDB > WebSQL > localStorage
 */
export const STORAGE_DRIVERS = [localforage.INDEXEDDB, localforage.WEBSQL, localforage.LOCALSTORAGE]

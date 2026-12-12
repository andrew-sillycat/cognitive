/**
 * 适配器统一导出
 * 重新导出所有适配器的单例实例
 */

// 重新导出 Blob 存储适配器 (大文本/文件内容存储)
export { blobStorage } from './blob-storage'
// 重新导出文件系统适配器 (文件保存/下载/读取)
export { fileSystem } from './file-system'
// 重新导出 HTTP 适配器
export { http } from './http'
// 重新导出安全存储适配器 (敏感数据存储)
export { secureStorage } from './secure-storage'
// 重新导出 Storage 适配器 (普通数据存储)
export { storage } from './storage'

// 未来新增适配器时,在此添加导出:
// export { notification } from './notification'
// export { clipboard } from './clipboard'

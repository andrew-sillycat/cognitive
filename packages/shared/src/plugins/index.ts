// Shared plugins
// 注意: pinia-plugin-persistedstate-async 已移到 @dintal/common
// 如需使用基础插件,请从 @dintal/common 导入

// 重新导出 @dintal/common 的插件类型 (兼容旧代码)
export * from '@dintal/common'
// 重新导出 pinia-async-persist-config (使用 platform storage 的配置实例)
export { default as piniaAsyncPersistConfig } from './pinia-async-persist-config'

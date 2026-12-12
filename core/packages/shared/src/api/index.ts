/**
 * API 模块统一导出入口
 *
 * 导出策略:
 * - API 函数: 使用命名空间导出 (避免函数名冲突)
 * - TypeScript 类型: 直接导出 (类型不会冲突,使用更方便)
 */

// ==================== API 函数 (命名空间导出) ====================

// Agent 模块 (agent - FastAPI)
export * as agentApi from './agent'
// Agent Hub 模块 (agent-hub - FastAPI)
export * as agentHubApi from './agent-hub'
// 资产管理模块 (de-assets2)
export * as assetsApi from './assets'
// 职业发展模块 (de-career2)
export * as careerApi from './career'
// 通用模块 - VFS 文件管理 (跨服务共享)
export * as commonApi from './common'
// Canvas Card 模块 (Canvas 卡片资源管理)
export * as canvasCardApi from './canvas-card'
// 文档编辑器模块 (de-doc-editor)
export * as docEditorApi from './doc-editor'

// 数智员工模块 (de-employee2)
export * as employeeApi from './employee'
// 入职管理模块 (de-onboarding2)
export * as onboardingApi from './onboarding'
// 系统管理模块 (de-sysmgt2) - 包含用户画像管理
export * as systemApi from './system'

// ==================== TypeScript 类型 (命名空间导出,避免重名冲突) ====================

// Agent 模块类型
export type * as AgentTypes from './agent/types'
// Agent Hub 模块类型
export type * as AgentHubTypes from './agent-hub/types'
// 资产管理模块类型
export type * as AssetsTypes from './assets/types'
// 职业发展模块类型
export type * as CareerTypes from './career/types'
// 通用模块类型
export type * as CommonTypes from './common/types'
// Canvas Card 模块类型
export type * as CanvasCardTypes from './canvas-card/types'
// 文档编辑器模块类型
export type * as DocEditorTypes from './doc-editor/types'

// 数智员工模块类型
export type * as EmployeeTypes from './employee/types'
// 入职管理模块类型
export type * as OnboardingTypes from './onboarding/types'
// 系统管理模块类型
export type * as SystemTypes from './system/types'

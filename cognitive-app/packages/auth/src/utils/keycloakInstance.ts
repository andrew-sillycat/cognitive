/**
 * Keycloak 实例管理 (单例模式)
 * 参考: de-training keycloak.ts
 *
 * 设计原则:
 * - 单例模式: 全局唯一的 Keycloak 实例
 * - 延迟初始化: 仅在 OAuth2 模式下创建实例
 * - URL 规范化: 确保包含 /keycloak 路径
 */

import { createLogger } from '@dintal/common'
import Keycloak from 'keycloak-js'
import type { KeycloakConfig, KeycloakInstance } from '../types'

const logger = createLogger('KeycloakInstance')

/**
 * Keycloak 实例 (全局单例)
 */
let keycloakInstance: KeycloakInstance | null = null

/**
 * 创建 Keycloak 实例
 *
 * 使用单例模式,确保全局只有一个 Keycloak 实例。
 * 如果实例已存在,则返回现有实例。
 *
 * @param config - Keycloak 配置
 * @returns Keycloak 实例
 *
 * @example
 * ```ts
 * const keycloak = createKeycloakInstance({
 *   url: 'https://apps.dev2.aquaintelling.com',
 *   realm: 'jhipster',
 *   clientId: 'web_app'
 * })
 * ```
 */
export function createKeycloakInstance(config: KeycloakConfig): KeycloakInstance {
  if (keycloakInstance) {
    logger.warn('Keycloak instance already exists, returning existing instance')
    return keycloakInstance
  }

  // URL 规范化: 确保包含 /keycloak 路径
  const keycloakUrl = config.url.endsWith('/keycloak')
    ? config.url
    : `${config.url.replace(/\/$/, '')}/keycloak`

  keycloakInstance = new Keycloak({
    url: keycloakUrl,
    realm: config.realm,
    clientId: config.clientId
  })

  const instanceInfo = {
    realm: config.realm,
    clientId: config.clientId
  }
  logger.info('Keycloak instance created', instanceInfo)

  return keycloakInstance
}

/**
 * 获取 Keycloak 实例
 *
 * @throws {Error} 如果实例未初始化
 * @returns Keycloak 实例
 *
 * @example
 * ```ts
 * const keycloak = getKeycloakInstance()
 * const token = keycloak.token
 * ```
 */
export function getKeycloakInstance(): KeycloakInstance {
  if (!keycloakInstance) {
    throw new Error(
      'Keycloak instance not initialized. Call createKeycloakInstance() first in OAuth2 mode.'
    )
  }
  return keycloakInstance
}

/**
 * 检查 Keycloak 实例是否已初始化
 *
 * @returns 是否已初始化
 *
 * @example
 * ```ts
 * if (isKeycloakInstanceInitialized()) {
 *   const keycloak = getKeycloakInstance()
 * }
 * ```
 */
export function isKeycloakInstanceInitialized(): boolean {
  return keycloakInstance !== null
}

/**
 * 重置 Keycloak 实例 (仅用于测试或特殊场景)
 *
 * ⚠️ 警告: 此操作会清除 Keycloak 实例,仅在必要时使用。
 */
export function resetKeycloakInstance(): void {
  keycloakInstance = null
  logger.warn('Keycloak instance has been reset')
}

/**
 * 简体中文翻译资源
 * 聚合所有简体中文翻译模块
 *
 * 架构: 混合方案
 * - common: 扁平化高频词汇 (直接 $t('Confirm'))
 * - auth/error: 浅层嵌套 (最多2层, $t('auth.login.title'))
 */

import auth from './auth'
import bluetooth from './bluetooth'
import cognitive from './cognitive'
import common from './common'
import error from './error'
import mobile from './mobile'
import xnote from './xnote'

export default {
  ...common, // 扁平化展开,可直接 $t('Confirm')
  auth, // auth.login.title
  bluetooth, // bluetooth.title / bluetooth.files
  cognitive, // cognitive.businessTwin.titlePrefix / cognitive.entityWorkbench.placeholderTitle
  error, // error.http[401]
  mobile, // mobile.tabbar.home / mobile.navbar.skill / mobile.home.banner.title / mobile.files.tabs.agentGenerated
  xnote // xnote.title / xnote.scanDevice / xnote.deviceInfo
}

/**
 * English (US) Translation Resources
 * Aggregates all English translation modules
 *
 * Architecture: Hybrid approach
 * - common: Flat high-frequency terms (direct $t('Confirm'))
 * - auth/error: Shallow nesting (max 2 layers, $t('auth.login.title'))
 */

import auth from './auth'
import bluetooth from './bluetooth'
import cognitive from './cognitive'
import common from './common'
import error from './error'
import mobile from './mobile'
import xnote from './xnote'

export default {
  ...common, // Flatten for direct access like $t('Confirm')
  auth, // auth.login.title
  bluetooth, // bluetooth.title / bluetooth.files
  cognitive, // cognitive.businessTwin.titlePrefix / cognitive.entityWorkbench.placeholderTitle
  error, // error.http[401]
  mobile, // mobile.tabbar.home / mobile.navbar.skill / mobile.home.banner.title / mobile.files.tabs.agentGenerated
  xnote // xnote.title / xnote.scanDevice / xnote.deviceInfo
}

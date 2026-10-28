/**
 * 认证翻译资源 - 简体中文
 * 浅层嵌套 (最多2层) - 复用 common 中的通用词汇
 */

export default {
  // ==================== 登录 ====================
  login: {
    title: '登录',
    greeting: '你好,我是',
    'Username placeholder': '请输入账号',
    'Password placeholder': '请输入密码',
    Logining: '登录中...',
    'Login successful': '登录成功',
    'Invalid username or password': '账号或密码无效'
  },

  // ==================== 登出 ====================
  logout: {
    title: '退出登录',
    confirm: '确认退出登录?',
    Logouting: '退出中...',
    'Logout successful': '已退出登录',
    'Logout failed': '退出登录失败'
  },

  // ==================== 403 禁止访问页面 ====================
  forbidden: {
    description: '你可以联系管理员申请权限，或切换有权限的账号进行访问',
    switchAccount: '切换账号访问'
  }
}

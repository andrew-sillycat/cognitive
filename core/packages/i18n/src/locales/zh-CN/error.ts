/**
 * 错误消息翻译资源 - 简体中文
 * 浅层嵌套 - HTTP 错误码分组,其他扁平化
 */

export default {
  // ==================== HTTP 错误码 ====================
  http: {
    400: '请求参数错误',
    401: '未授权,请登录',
    403: '拒绝访问,权限不足',
    404: '请求的资源不存在',
    405: '请求方法不允许',
    408: '请求超时',
    409: '资源冲突',
    410: '资源已被删除',
    413: '请求体过大',
    414: 'URL 过长',
    415: '不支持的媒体类型',
    429: '请求过于频繁,请稍后重试',
    500: '服务器内部错误',
    501: '功能未实现',
    502: '网关错误',
    503: '服务不可用',
    504: '网关超时'
  },

  // ==================== 表单验证错误 ====================
  form: {
    'Field is required': '此字段为必填项',
    'Invalid email': '邮箱格式不正确',
    'Invalid phone': '手机号格式不正确',
    'Invalid URL': 'URL 格式不正确',
    'Invalid input': '输入内容不符合要求',
    'Must be a number': '必须为数字',
    'Must be an integer': '必须为整数',
    'Password too short': '密码长度不能少于 6 位',
    'Password too long': '密码长度不能超过 20 位',
    'Value too small': '值太小',
    'Value too large': '值太大',
    'Length too short': '长度太短',
    'Length too long': '长度太长'
  },

  // ==================== 系统错误 ====================
  'Page not found': '页面不存在',
  'Maintenance mode': '系统维护中,请稍后访问',
  'Connection lost': '网络连接已断开',
  'Storage quota exceeded': '存储空间不足',
  'Unsupported browser': '不支持当前浏览器,请升级浏览器'
}

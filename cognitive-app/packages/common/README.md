# @dintal/common

通用工具包 - 零依赖其他 `@dintal` 包的基础工具层。

## 📦 包信息

- **版本**: 1.0.0
- **类型**: 私有包 (monorepo 内部使用)
- **依赖策略**: 零依赖其他 `@dintal/*` 包
- **Peer Dependencies**: Vue 3.5+, Pinia 3.0+ (可选)

## 🎯 设计理念

`@dintal/common` 是整个 monorepo 的基础工具层,提供**纯工具函数和通用插件**,不依赖任何其他 `@dintal` 包。这样设计是为了:

1. **避免循环依赖**: 所有其他包都可以安全地导入 `@dintal/common`
2. **提高复用性**: 通用工具可以在任何包中使用
3. **简化维护**: 基础工具集中管理,统一升级

## ✨ 核心功能

### 1. Composables (Vue 组合式函数)

提供常用的状态管理和功能封装 Composables,零业务依赖。

#### 1.1 useBoolean / useLoading / useVisible / useAble

布尔状态管理及其语义化别名,提供清晰的 API。

```typescript
import { useBoolean, useLoading, useVisible, useAble } from '@dintal/common'

// 基础布尔状态
const { value, setTrue, setFalse, toggle, setValue } = useBoolean(false)

// 加载状态 (语义化)
const { loading, startLoading, stopLoading, setLoading } = useLoading()
startLoading()  // loading.value = true
stopLoading()   // loading.value = false

// 可见性状态 (语义化)
const { visible, show, hide, setVisible } = useVisible()
show()  // visible.value = true
hide()  // visible.value = false

// 启用/禁用状态 (语义化)
const { able, setAble, toggleAble } = useAble()
setAble(true)   // able.value = true
setAble(false)  // able.value = false
```

#### 1.2 usePagination

分页管理 Composable,支持 offset-limit 和 page-size 双模式。

```typescript
import { usePagination } from '@dintal/common'

// offset-limit 模式
const pagination = usePagination({
  mode: 'offset-limit',
  limit: 20,
  total: 100
})

// page-size 模式
const pagination = usePagination({
  mode: 'page-size',
  pageSize: 20,
  total: 100
})

// API
pagination.nextPage()      // 下一页
pagination.prevPage()      // 上一页
pagination.goToPage(3)     // 跳转到第 3 页
pagination.setTotal(200)   // 更新总数
```

#### 1.3 useAudioRecorder

音频录制 Composable,基于 Web Audio API 实现,支持权限请求、实时录音、音频格式转换。

**主要特性**:
- ✅ 自动请求麦克风权限
- ✅ 实时 PCM 数据流输出
- ✅ 支持自定义采样率 (默认 16000Hz)
- ✅ 支持自定义缓冲区大小
- ✅ 完整的生命周期回调
- ✅ 自动资源清理

```typescript
import { useAudioRecorder } from '@dintal/common'

const recorder = useAudioRecorder({
  sampleRate: 16000,        // 目标采样率
  bufferSize: 4096,         // 音频缓冲区大小 (必须是 2 的幂次方)
  onAudioData: (pcmData) => {
    // 实时接收 PCM 数据 (Uint8Array)
    websocket.send(pcmData)
  },
  onStart: () => console.log('录音开始'),
  onStop: () => console.log('录音停止'),
  onError: (error) => console.error('录音错误:', error)
})

// 开始录音
await recorder.start()

// 停止录音
recorder.stop()

// 状态
console.log(recorder.isRecording.value)  // 是否正在录音
console.log(recorder.hasPermission.value) // 是否有麦克风权限
```

#### 1.4 useWebSocket

通用 WebSocket 连接管理 Composable,支持自动重连、心跳检测。

**主要特性**:
- ✅ 自动重连机制
- ✅ 可配置重连延迟和最大次数
- ✅ 连接超时检测
- ✅ 完整的生命周期回调
- ✅ TypeScript 泛型支持

```typescript
import { useWebSocket } from '@dintal/common'

const ws = useWebSocket<MessageType>({
  url: 'wss://example.com/ws',
  autoReconnect: true,           // 自动重连
  reconnectDelay: 2000,          // 重连延迟 (ms)
  connectTimeout: 5000,          // 连接超时 (ms)
  maxReconnectAttempts: 5,       // 最大重连次数 (0 = 无限制)
  onMessage: (data) => {
    console.log('收到消息:', data)
  },
  onOpen: () => console.log('连接成功'),
  onClose: () => console.log('连接关闭'),
  onError: (error) => console.error('连接错误:', error),
  onMaxReconnectAttemptsReached: () => {
    console.error('达到最大重连次数')
  }
})

// 连接
ws.connect()

// 发送消息
ws.send({ type: 'ping', data: 'hello' })

// 断开连接
ws.disconnect()

// 状态
console.log(ws.isConnected.value)      // 是否已连接
console.log(ws.reconnectCount.value)   // 当前重连次数
```

### 2. Logger 日志系统

跨平台统一的日志管理工具,专为移动端和跨平台开发优化。

#### 主要特性

- ✅ **自动对象序列化**: 解决 Android Studio Logcat 不支持对象输出的问题
- ✅ **循环引用检测**: 避免 `JSON.stringify` 崩溃
- ✅ **日志截断**: 避免超出 Android Logcat 4KB 限制
- ✅ **日志级别过滤**: debug/info/warn/error 分级输出
- ✅ **内存存储**: 保存最近 500 条日志,供调试面板读取
- ✅ **环境变量控制**: 生产环境可禁用日志

#### 基本用法

```typescript
import { createLogger } from '@dintal/common'

// 1. 创建 logger 实例
const logger = createLogger('Auth')

// 2. 使用不同级别的日志
logger.debug('Token validation started')
logger.info('User logged in:', { userId: 123, username: 'alice' })
logger.warn('Token expiring in 5 minutes')
logger.error('Login failed:', new Error('Invalid credentials'))

// 3. 查看所有日志 (供调试面板使用)
const logs = Logger.getLogs()
console.log(`Total logs: ${logs.length}`)

// 4. 清空日志
Logger.clearLogs()
```

#### 环境变量配置

```bash
# .env 文件
VITE_LOG_ENABLED=true          # 是否启用日志 (生产环境建议 false)
VITE_LOG_LEVEL=debug           # 最小日志级别: debug | info | warn | error
```

#### 自定义配置

```typescript
const logger = createLogger('Module', {
  minLevel: 'warn',              // 只输出 warn 和 error
  autoSerializeObjects: false,   // 禁用自动序列化
  maxObjectSize: 8000            // 增加序列化字符串限制
})
```

#### 为什么使用 Logger?

**问题**: 在移动端开发中,直接使用 `console.log` 输出对象会遇到问题:

```typescript
// ❌ 在 Android Studio Logcat 中无法正确显示
console.log('User data:', { name: 'Alice', age: 25 })
// 输出: User data: [object Object]
```

**解决方案**: 使用 Logger 自动序列化对象:

```typescript
// ✅ Logger 自动序列化,Logcat 正确显示
logger.info('User data:', { name: 'Alice', age: 25 })
// 输出:
// [14:30:15] [Auth] [INFO] User data:
// {
//   "name": "Alice",
//   "age": 25
// }
```

### 3. 异步错误处理 (toAsync)

将 Promise 转换为不抛出异常的形式,避免到处写 try-catch。

#### 基本用法

```typescript
import { toAsync } from '@dintal/common'

// ❌ 传统写法 - 需要 try-catch
try {
  const user = await fetchUser()
  console.log('User:', user)
} catch (error) {
  console.error('Request failed:', error)
}

// ✅ 使用 toAsync - 简洁优雅
const { error, data } = await toAsync(fetchUser())
if (error) {
  console.error('Request failed:', error)
  return
}
console.log('User:', data)
```

#### 实际应用场景

```typescript
import { toAsync, createLogger } from '@dintal/common'

const logger = createLogger('API')

async function login(username: string, password: string) {
  // 1. 调用 API
  const { error, data } = await toAsync(
    api.post('/auth/login', { username, password })
  )

  // 2. 错误处理
  if (error) {
    logger.error('Login failed:', error)
    showToast('登录失败,请检查用户名和密码')
    return null
  }

  // 3. 成功处理
  logger.info('Login successful:', data)
  return data
}
```

### 4. 环境变量工具

安全读取环境变量,支持默认值和类型转换。

#### 基本用法

```typescript
import { getEnvBoolean } from '@dintal/common'

// 读取布尔类型环境变量
const logEnabled = getEnvBoolean('VITE_LOG_ENABLED', true)  // 默认 true
const debugMode = getEnvBoolean('VITE_DEBUG_MODE', false)   // 默认 false

// 支持多种格式
// VITE_LOG_ENABLED=true    → true
// VITE_LOG_ENABLED=false   → false
// VITE_LOG_ENABLED=1       → true
// VITE_LOG_ENABLED=0       → false
// VITE_LOG_ENABLED=        → 使用默认值
```

### 5. Pinia 插件

#### 4.1 Store Reset 插件

为所有 Pinia Store 添加 `$reset()` 方法,支持重置状态到初始值。

```typescript
import { createPinia } from 'pinia'
import { piniaPluginReset } from '@dintal/common'

const pinia = createPinia()
pinia.use(piniaPluginReset)

// 在 Store 中使用
const store = useStore()
store.count = 10
store.$reset()  // 重置到初始值 (count = 0)
```

#### 4.2 异步持久化插件

支持异步 Storage 的 Pinia 持久化插件,兼容 `pinia-plugin-persistedstate` API。

**主要特性**:

- ✅ 支持异步 Storage (IndexedDB/Capacitor Preferences/Electron Store)
- ✅ 兼容 `pinia-plugin-persistedstate` 配置格式
- ✅ 支持 `pick`/`omit` 选择性持久化
- ✅ 支持自定义序列化器
- ✅ 支持 `beforeHydrate`/`afterHydrate` 钩子
- ✅ 可与 `pinia-plugin-persistedstate` 共存

**基本用法**:

```typescript
import { createPinia } from 'pinia'
import { createPersistedStateAsync } from '@dintal/common'
import { platformAdapter } from '@dintal/platform'

// 1. 全局配置
const pinia = createPinia()
pinia.use(createPersistedStateAsync({
  storage: {
    getItem: async (key) => await platformAdapter.storage.get(key),
    setItem: async (key, value) => await platformAdapter.storage.set(key, value)
  },
  debug: import.meta.env.DEV
}))

// 2. Store 中使用 (简单模式)
export const useStore = defineStore('store', {
  state: () => ({ count: 0 }),
  asyncPersist: true  // 使用默认配置
})

// 3. Store 中使用 (自定义配置)
export const useUserStore = defineStore('user', {
  state: () => ({
    token: '',
    userInfo: null,
    tempData: ''  // 不需要持久化
  }),
  asyncPersist: {
    key: 'user-store',
    pick: ['token', 'userInfo'],  // 只持久化这些字段
    beforeHydrate: (ctx) => console.log('Loading user data...'),
    afterHydrate: (ctx) => console.log('User data loaded')
  }
})

// 4. 手动触发持久化
const store = useStore()
await store.$persistAsync()

// 5. 手动重新加载
await store.$hydrateAsync()
```

**高级配置**:

```typescript
// 排除字段
asyncPersist: {
  omit: ['tempData', 'cache.data']  // 支持点号路径
}

// 自定义序列化器
asyncPersist: {
  serializer: {
    serialize: (state) => JSON.stringify(state),
    deserialize: (data) => JSON.parse(data)
  }
}

// 全局 key 前缀
pinia.use(createPersistedStateAsync({
  key: (storeKey) => `app-${storeKey}`,
  auto: true  // 自动持久化所有 Store
}))
```

### 6. 格式化工具 (format.ts)

提供 10+ 常用的数据格式化函数,涵盖日期、文件大小、数字、货币、文件类型识别等。

#### 日期格式化

```typescript
import { formatDate, formatTimestamp } from '@dintal/common'

// ISO 格式
formatDate(new Date())  // '2024-12-18T06:00:00.000Z'

// Unix 时间戳格式化
formatTimestamp(1736899200)                      // '2025-01-15'
formatTimestamp(1736899200, 'YYYY-MM-DD HH:mm:ss')  // '2025-01-15 00:00:00'
formatTimestamp(1736899200, 'YYYY/MM/DD')        // '2025/01/15'
```

#### 文件大小格式化

```typescript
import { formatFileSize } from '@dintal/common'

formatFileSize(0)              // '0 B'
formatFileSize(1024)           // '1.0 KB'
formatFileSize(1048576)        // '1.0 MB'
formatFileSize(1073741824)     // '1.0 GB'
formatFileSize(1099511627776, 2)  // '1.00 TB'
```

#### 数字格式化

```typescript
import {
  formatNumber,
  formatNumberToChinese,
  formatThousand,
  formatNumberLimit
} from '@dintal/common'

// 大单位格式化 (K/M/G/T/P/E)
formatNumber(1000)        // '1K'
formatNumber(1500, 1)     // '1.5K'
formatNumber(1000000)     // '1M'
formatNumber(1000000000)  // '1G'

// 数字转中文
formatNumberToChinese(10)   // '十'
formatNumberToChinese(11)   // '十一'
formatNumberToChinese(123)  // '一百二十三'

// 千分位分隔
formatThousand(10000)    // '10,000'
formatThousand(1234567)  // '1,234,567'

// 数字上限显示
formatNumberLimit(50)       // 50
formatNumberLimit(100)      // '99+'
formatNumberLimit(200, 500) // 200
```

#### 货币格式化

```typescript
import { formatMoney } from '@dintal/common'

formatMoney(1234)      // '1234元'
formatMoney(12345)     // '1.23万'
formatMoney(123456789) // '1.23亿'
```

#### 字符串格式化

```typescript
import { uppercaseFirst } from '@dintal/common'

uppercaseFirst('hello')  // 'Hello'
```

#### 文件类型识别

```typescript
import { getFileType } from '@dintal/common'

// 支持 50+ 文件扩展名
getFileType('test.pdf')      // 'PDF'
getFileType('image.jpg')     // 'Image'
getFileType('document.docx') // 'Word'
getFileType('data.xlsx')     // 'Excel'
getFileType('slide.pptx')    // 'PPT'
getFileType('video.mp4')     // 'Video'
getFileType('audio.mp3')     // 'Audio'
getFileType('code.ts')       // 'TypeScript'
getFileType('archive.zip')   // 'Archive'
```

### 7. 验证工具 (validate.ts)

提供 60+ 常用的正则表达式验证函数,每个验证同时导出正则和函数。

#### 网络相关

```typescript
import {
  isExternal, externalUrlReg,
  validUrl, urlReg,
  validEmail, emailReg
} from '@dintal/common'

// 外部链接
isExternal('https://example.com')  // true
isExternal('mailto:test@example.com')  // true

// URL 验证
validUrl('https://example.com')  // true

// 邮箱验证
validEmail('user@example.com')  // true
```

#### 字母相关

```typescript
import {
  validLowerCase, lowerCaseReg,
  validUpperCase, upperCaseReg,
  validAlphabets, alphabetsReg
} from '@dintal/common'

// 小写字母
validLowerCase('abc')  // true

// 大写字母
validUpperCase('ABC')  // true

// 字母 (大小写)
validAlphabets('AbC')  // true
```

#### 中文相关

```typescript
import {
  validChinese, chineseReg,
  validChineseName, chineseNameReg
} from '@dintal/common'

// 中文字符
validChinese('你好')  // true

// 中文姓名 (2-4 个字符)
validChineseName('张三')  // true
validChineseName('欧阳修')  // true
```

#### 手机号相关

```typescript
import {
  validMobile, mobileReg,
  validPhone, phoneReg
} from '@dintal/common'

// 手机号 (11 位)
validMobile('13800138000')  // true

// 座机号 (带区号)
validPhone('010-12345678')  // true
validPhone('0755-1234567')  // true
```

#### 身份证相关

```typescript
import { validIdCard, idCardReg } from '@dintal/common'

// 身份证号 (15 位或 18 位)
validIdCard('110101199001011234')  // true
```

#### 车牌号相关

```typescript
import {
  validCarNumber, carNumberReg,
  validNewEnergyCarNumber, newEnergyCarNumberReg
} from '@dintal/common'

// 普通车牌
validCarNumber('京A12345')  // true

// 新能源车牌
validNewEnergyCarNumber('京AD12345')  // true
```

#### 银行卡相关

```typescript
import { validBankCard, bankCardReg } from '@dintal/common'

// 银行卡号 (16-19 位)
validBankCard('6222021234567890123')  // true
```

#### 数字相关

```typescript
import {
  validNumber, numberReg,
  validInteger, integerReg,
  validPositiveInteger, positiveIntegerReg,
  validNegativeInteger, negativeIntegerReg,
  validDecimal, decimalReg
} from '@dintal/common'

// 数字 (整数或小数)
validNumber('123')    // true
validNumber('123.45') // true

// 整数
validInteger('123')   // true
validInteger('-123')  // true

// 正整数
validPositiveInteger('123')  // true

// 负整数
validNegativeInteger('-123')  // true

// 小数
validDecimal('123.45')  // true
```

#### 其他验证

```typescript
import {
  validPostalCode, postalCodeReg,
  validQQ, qqReg,
  validWechat, wechatReg,
  validIPv4, ipv4Reg,
  validIPv6, ipv6Reg,
  validHexColor, hexColorReg
} from '@dintal/common'

// 邮政编码
validPostalCode('100000')  // true

// QQ 号
validQQ('123456789')  // true

// 微信号
validWechat('wx_123456')  // true

// IPv4
validIPv4('192.168.1.1')  // true

// IPv6
validIPv6('2001:0db8:85a3:0000:0000:8a2e:0370:7334')  // true

// 十六进制颜色
validHexColor('#ffffff')  // true
validHexColor('#fff')     // true
```

### 8. 类型判断工具 (is.ts)

提供 13 个精准的类型判断函数,使用 `Object.prototype.toString` 实现,支持 TypeScript 类型守卫。

```typescript
import {
  isArray, isObject, isString, isNumber, isRegExp,
  isFile, isBlob, isUndefined, isNull, isFunction,
  isEmptyObject, isExist, isWindow
} from '@dintal/common'

// 数组
isArray([1, 2, 3])  // true

// 对象
isObject({ a: 1 })  // true

// 字符串
isString('hello')  // true

// 数字 (排除 NaN)
isNumber(123)  // true
isNumber(NaN)  // false

// 正则表达式
isRegExp(/test/)  // true

// File 对象
isFile(new File([], 'test.txt'))  // true

// Blob 对象
isBlob(new Blob())  // true

// undefined
isUndefined(undefined)  // true

// null
isNull(null)  // true

// 函数
isFunction(() => {})  // true

// 空对象
isEmptyObject({})  // true
isEmptyObject({ a: 1 })  // false

// 值是否存在 (非 null、undefined、空字符串,但 0 视为存在)
isExist(0)    // true
isExist('')   // false
isExist(null) // false

// Window 对象
isWindow(window)  // true
```

### 9. 文件处理工具 (file.ts)

提供文件类型检测 (Magic Number) 和 Blob 转换功能。

#### Blob 转换

```typescript
import { blobToString, blobToDataUrl } from '@dintal/common'

// Blob 转十六进制字符串
const hex = await blobToString(file.slice(0, 6))
// '47 49 46 38 39 61'

// Blob 转 DataURL
const dataUrl = await blobToDataUrl(file)
// 'data:image/png;base64,...'
```

#### Magic Number 文件类型检测

```typescript
import { isGif, isPng, isJpg, isImage, isPDF } from '@dintal/common'

// GIF 检测
if (await isGif(file)) {
  console.log('This is a GIF image')
}

// PNG 检测
if (await isPng(file)) {
  console.log('This is a PNG image')
}

// JPG 检测
if (await isJpg(file)) {
  console.log('This is a JPG image')
}

// 图片检测 (GIF/PNG/JPG)
if (await isImage(file)) {
  console.log('This is an image')
}

// PDF 检测
if (await isPDF(file)) {
  console.log('This is a PDF file')
}
```

### 10. 音频处理工具 (audio.ts)

提供音频格式转换、采样率转换、PCM 编码等功能。

```typescript
import { AudioProcessor } from '@dintal/common'

// 下采样音频缓冲区
const downsampled = AudioProcessor.downsampleBuffer(
  audioBuffer,    // Float32Array
  48000,          // 输入采样率
  16000           // 输出采样率
)

// Float32Array 转 Int16 PCM
const pcm = AudioProcessor.floatTo16BitPCM(audioBuffer)

// Int16 PCM 转 Uint8Array
const uint8 = AudioProcessor.int16ToUint8(pcmData)

// 合并多个 Uint8Array
const merged = AudioProcessor.mergeUint8Arrays([data1, data2, data3])
```

### 11. 通用辅助工具 (helpers.ts)

提供 UUID 生成、睡眠、随机字符串、对象处理等通用辅助函数。

```typescript
import {
  uuid, uuidCleaned, sleep, randomStr,
  filterNull, param2Obj, obj2Param,
  generateTreeData, rgbToHex
} from '@dintal/common'

// UUID 生成
uuid()         // '550e8400-e29b-41d4-a716-446655440000'
uuidCleaned()  // '550e8400e29b41d4a716446655440000'

// 睡眠
await sleep(1000)  // 等待 1 秒

// 随机字符串
randomStr(8)  // 'a3f9k2m1'

// 过滤 null/undefined
filterNull({ a: 1, b: null, c: undefined })  // { a: 1 }

// URL 参数转对象
param2Obj('?name=Alice&age=25')  // { name: 'Alice', age: '25' }

// 对象转 URL 参数
obj2Param({ name: 'Alice', age: 25 })  // 'name=Alice&age=25'

// 生成树形数据
const tree = generateTreeData([
  { id: 1, parentId: null, name: 'Root' },
  { id: 2, parentId: 1, name: 'Child' }
])

// RGB 转十六进制
rgbToHex(255, 255, 255)  // '#ffffff'
```

### 12. Keep-Alive 管理

跨平台页面缓存管理解决方案,支持路由级别的页面缓存控制。

```typescript
import { setupKeepAlive, useKeepAlive, useKeepAliveStore } from '@dintal/common'

// 1. 在 App.vue 中初始化
setupKeepAlive()

// 2. 在路由中配置 meta
{
  path: '/home',
  name: 'Home',
  component: () => import('@/views/home/index.vue'),
  meta: {
    keepAlive: true  // 缓存该页面
  }
}

// 3. 在 template 中使用
<keep-alive :include="cachedViews">
  <component :is="Component" />
</keep-alive>

// 4. 在组件中使用
const { cachedViews } = useKeepAlive()

// 5. 手动控制缓存
const store = useKeepAliveStore()
store.addCachedView('Home')     // 添加缓存
store.removeCachedView('Home')  // 移除缓存
store.clearCachedViews()        // 清空所有缓存
```

## 📂 目录结构

```
packages/common/
├── src/
│   ├── composables/              # Vue 组合式函数
│   │   ├── useBoolean.ts         # 布尔状态管理
│   │   ├── useLoading.ts         # 加载状态 (useBoolean 别名)
│   │   ├── useVisible.ts         # 可见性状态 (useBoolean 别名)
│   │   ├── useAble.ts            # 启用/禁用状态 (useBoolean 别名)
│   │   ├── usePagination.ts      # 分页管理
│   │   ├── useAudioRecorder.ts   # 音频录制
│   │   ├── useWebSocket.ts       # WebSocket 连接管理
│   │   └── index.ts
│   ├── utils/                    # 工具函数
│   │   ├── logger.ts             # Logger 日志系统
│   │   ├── to-async.ts           # toAsync 异步错误处理
│   │   ├── async.ts              # 其他异步工具
│   │   ├── env.ts                # 环境变量工具
│   │   ├── format.ts             # 格式化工具 (10 个函数)
│   │   ├── validate.ts           # 验证工具 (60+ 规则)
│   │   ├── is.ts                 # 类型判断 (13 个函数)
│   │   ├── file.ts               # 文件处理 (Magic Number 检测)
│   │   ├── audio.ts              # 音频处理 (AudioProcessor)
│   │   ├── helpers.ts            # 通用辅助工具 (11 个函数)
│   │   └── index.ts
│   ├── pinia/                    # Pinia 插件
│   │   ├── reset.ts              # Store Reset 插件
│   │   ├── pinia-plugin-persistedstate-async.ts  # 异步持久化插件
│   │   └── index.ts
│   ├── keep-alive/               # Keep-Alive 管理
│   │   ├── composable.ts         # useKeepAlive Composable
│   │   ├── store.ts              # Keep-Alive Store
│   │   └── index.ts
│   └── index.ts                  # 主入口文件
├── package.json
├── tsconfig.json
└── README.md
```

## 📖 API 参考

### Composables

#### `useBoolean(initialValue?: boolean)`

布尔状态管理 Hook。

**参数**: `initialValue` - 初始布尔值,默认 false

**返回**:
- `value: Ref<boolean>` - 布尔状态
- `setTrue: () => void` - 设置为 true
- `setFalse: () => void` - 设置为 false
- `toggle: () => void` - 切换状态
- `setValue: (value: boolean) => void` - 设置值

#### `useLoading(initialValue?: boolean)`

加载状态管理 Hook (useBoolean 的语义化别名)。

**返回**:
- `loading: Ref<boolean>` - 加载状态
- `startLoading: () => void` - 开始加载
- `stopLoading: () => void` - 停止加载
- `setLoading: (value: boolean) => void` - 设置加载状态
- `toggleLoading: () => void` - 切换加载状态

#### `useVisible(initialValue?: boolean)`

可见性状态管理 Hook (useBoolean 的语义化别名)。

**返回**:
- `visible: Ref<boolean>` - 可见性状态
- `show: () => void` - 显示
- `hide: () => void` - 隐藏
- `setVisible: (value: boolean) => void` - 设置可见性
- `toggleVisible: () => void` - 切换可见性

#### `useAble(initialValue?: boolean)`

启用/禁用状态管理 Hook (useBoolean 的语义化别名)。

**返回**:
- `able: Ref<boolean>` - 启用/禁用状态
- `setAble: (value: boolean) => void` - 设置状态
- `toggleAble: () => void` - 切换状态

#### `usePagination(options: PaginationOptions)`

分页管理 Composable。

**参数**:
- `mode: 'offset-limit' | 'page-size'` - 分页模式
- `limit?: number` - 每页数量 (offset-limit 模式)
- `pageSize?: number` - 每页数量 (page-size 模式)
- `total?: number` - 总数

**返回**:
- `currentPage: Ref<number>` - 当前页码
- `pageSize: Ref<number>` - 每页数量
- `total: Ref<number>` - 总数
- `totalPages: ComputedRef<number>` - 总页数
- `offset: ComputedRef<number>` - 偏移量
- `nextPage: () => void` - 下一页
- `prevPage: () => void` - 上一页
- `goToPage: (page: number) => void` - 跳转到指定页
- `setTotal: (total: number) => void` - 设置总数

#### `useAudioRecorder(options?: UseAudioRecorderOptions)`

音频录制 Composable。

**参数**:
- `sampleRate?: number` - 目标采样率 (默认 16000)
- `bufferSize?: number` - 音频缓冲区大小 (默认 4096)
- `onAudioData?: (data: Uint8Array) => void` - 音频数据回调
- `onStart?: () => void` - 录音开始回调
- `onStop?: () => void` - 录音停止回调
- `onError?: (error: AudioRecorderError) => void` - 错误回调

**返回**:
- `isRecording: Ref<boolean>` - 是否正在录音
- `hasPermission: Ref<boolean>` - 是否有麦克风权限
- `start: () => Promise<void>` - 开始录音
- `stop: () => void` - 停止录音

#### `useWebSocket<T>(options?: UseWebSocketOptions<T>)`

WebSocket 连接管理 Composable。

**参数**:
- `url?: string` - WebSocket 地址
- `autoReconnect?: boolean` - 是否启用自动重连 (默认 true)
- `reconnectDelay?: number` - 重连延迟 (ms,默认 2000)
- `connectTimeout?: number` - 连接超时 (ms,默认 5000)
- `maxReconnectAttempts?: number` - 最大重连次数 (0 = 无限制)
- `onMessage?: (data: T) => void` - 消息接收回调
- `onOpen?: () => void` - 连接成功回调
- `onClose?: () => void` - 断开连接回调
- `onError?: (error: Event) => void` - 错误回调
- `onMaxReconnectAttemptsReached?: () => void` - 达到最大重连次数回调

**返回**:
- `isConnected: Ref<boolean>` - 是否已连接
- `reconnectCount: Ref<number>` - 当前重连次数
- `connect: (url?: string) => void` - 连接
- `disconnect: () => void` - 断开连接
- `send: (data: any) => void` - 发送消息

### Logger

#### `createLogger(module: string, options?: Partial<LoggerOptions>): Logger`

创建 Logger 实例 (推荐使用)。

**参数**:
- `module`: 模块名称,用于日志前缀
- `options`: 可选配置
  - `enabled`: 是否启用日志 (默认从环境变量读取)
  - `minLevel`: 最小日志级别 (默认 'debug')
  - `autoSerializeObjects`: 是否自动序列化对象 (默认 true)
  - `maxObjectSize`: 序列化字符串最大长度 (默认 4000)

**返回**: Logger 实例

#### `Logger.getLogs(): LogEntry[]`

获取所有日志条目 (静态方法)。

**返回**: 日志条目数组

#### `Logger.clearLogs(): void`

清空所有日志 (静态方法)。

### 异步工具

#### `toAsync<T>(promise: Promise<T>): Promise<AsyncResult<T>>`

将 Promise 转换为不抛出异常的形式。

**参数**:
- `promise`: 要执行的 Promise

**返回**: `{ error, data }` 对象
- `error`: 错误对象 (成功时为 null)
- `data`: 数据 (失败时为 null)

### 环境变量工具

#### `getEnvBoolean(key: string, defaultValue: boolean): boolean`

安全读取布尔类型环境变量。

**参数**:
- `key`: 环境变量键名
- `defaultValue`: 默认值

**返回**: 布尔值

### Pinia 插件

#### `piniaPluginReset`

Store Reset 插件,为所有 Store 添加 `$reset()` 方法。

**用法**:
```typescript
import { createPinia } from 'pinia'
import { piniaPluginReset } from '@dintal/common'

const pinia = createPinia()
pinia.use(piniaPluginReset)
```

#### `createPersistedStateAsync(options?: GlobalAsyncPersistOptions)`

创建异步持久化插件。

**参数**:
- `options`: 全局配置选项
  - `storage`: 全局默认 Storage
  - `serializer`: 全局默认序列化器
  - `key`: 全局 key 生成器
  - `auto`: 是否自动持久化所有 Store
  - `debug`: 是否启用调试日志

**返回**: Pinia 插件函数

### 格式化工具

#### 日期格式化
- `formatDate(date: Date): string` - 格式化日期为 ISO 字符串
- `formatTimestamp(timestamp: number, format?: string): string` - 格式化 Unix 时间戳

#### 文件大小格式化
- `formatFileSize(bytes: number, decimals?: number): string` - 格式化文件大小

#### 数字格式化
- `formatNumber(num: number, digits?: number): string` - 格式化数字为大单位 (K/M/G/T/P/E)
- `formatNumberToChinese(num: number): string` - 格式化数字为中文
- `formatThousand(num: number): string` - 格式化数字为千分位分隔
- `formatNumberLimit(num: number, max?: number): number | string` - 限制数字显示上限

#### 货币格式化
- `formatMoney(num: number, digits?: number): string` - 格式化货币金额 (万/亿)

#### 字符串格式化
- `uppercaseFirst(str: string): string` - 首字母大写

#### 文件类型识别
- `getFileType(filename: string): string` - 根据文件名识别文件类型

### 验证工具

提供 60+ 验证函数,每个验证同时导出正则和函数:

#### 网络相关
- `isExternal(str: string): boolean` / `externalUrlReg`
- `validUrl(str: string): boolean` / `urlReg`
- `validEmail(str: string): boolean` / `emailReg`

#### 字母相关
- `validLowerCase(str: string): boolean` / `lowerCaseReg`
- `validUpperCase(str: string): boolean` / `upperCaseReg`
- `validAlphabets(str: string): boolean` / `alphabetsReg`

#### 中文相关
- `validChinese(str: string): boolean` / `chineseReg`
- `validChineseName(str: string): boolean` / `chineseNameReg`

#### 手机号相关
- `validMobile(str: string): boolean` / `mobileReg`
- `validPhone(str: string): boolean` / `phoneReg`

#### 身份证相关
- `validIdCard(str: string): boolean` / `idCardReg`

#### 车牌号相关
- `validCarNumber(str: string): boolean` / `carNumberReg`
- `validNewEnergyCarNumber(str: string): boolean` / `newEnergyCarNumberReg`

#### 银行卡相关
- `validBankCard(str: string): boolean` / `bankCardReg`

#### 数字相关
- `validNumber(str: string): boolean` / `numberReg`
- `validInteger(str: string): boolean` / `integerReg`
- `validPositiveInteger(str: string): boolean` / `positiveIntegerReg`
- `validNegativeInteger(str: string): boolean` / `negativeIntegerReg`
- `validDecimal(str: string): boolean` / `decimalReg`

#### 其他验证
- `validPostalCode(str: string): boolean` / `postalCodeReg`
- `validQQ(str: string): boolean` / `qqReg`
- `validWechat(str: string): boolean` / `wechatReg`
- `validIPv4(str: string): boolean` / `ipv4Reg`
- `validIPv6(str: string): boolean` / `ipv6Reg`
- `validHexColor(str: string): boolean` / `hexColorReg`

### 类型判断工具

提供 13 个类型判断函数,支持 TypeScript 类型守卫:

- `isArray(obj: any): obj is any[]`
- `isObject(obj: any): obj is { [key: string]: any }`
- `isString(obj: any): obj is string`
- `isNumber(obj: any): obj is number`
- `isRegExp(obj: any): obj is RegExp`
- `isFile(obj: any): obj is File`
- `isBlob(obj: any): obj is Blob`
- `isUndefined(obj: any): obj is undefined`
- `isNull(obj: any): obj is null`
- `isFunction(obj: any): obj is (...args: any[]) => any`
- `isEmptyObject(obj: any): boolean`
- `isExist(obj: any): boolean`
- `isWindow(el: any): el is Window`

### 文件处理工具

#### Blob 转换
- `blobToString(blob: Blob): Promise<string>` - Blob 转十六进制字符串
- `blobToDataUrl(blob: Blob): Promise<string | ArrayBuffer | null>` - Blob 转 DataURL

#### Magic Number 文件类型检测
- `isGif(file: File | Blob): Promise<boolean>` - 检测是否为 GIF
- `isPng(file: File | Blob): Promise<boolean>` - 检测是否为 PNG
- `isJpg(file: File | Blob): Promise<boolean>` - 检测是否为 JPG
- `isImage(file: File | Blob): Promise<boolean>` - 检测是否为图片 (GIF/PNG/JPG)
- `isPDF(file: File | Blob): Promise<boolean>` - 检测是否为 PDF

### 音频处理工具

#### `AudioProcessor` 类

静态方法:

- `downsampleBuffer(buffer: Float32Array, inSampleRate: number, outSampleRate: number): Float32Array` - 下采样音频缓冲区
- `floatTo16BitPCM(buffer: Float32Array): Int16Array` - Float32Array 转 Int16 PCM
- `int16ToUint8(buffer: Int16Array): Uint8Array` - Int16 PCM 转 Uint8Array
- `mergeUint8Arrays(arrays: Uint8Array[]): Uint8Array` - 合并多个 Uint8Array

### 通用辅助工具

- `uuid(): string` - 生成 UUID
- `uuidCleaned(): string` - 生成无连字符的 UUID
- `sleep(ms: number): Promise<void>` - 睡眠
- `randomStr(length: number): string` - 生成随机字符串
- `filterNull(obj: Record<string, any>): Record<string, any>` - 过滤 null/undefined
- `param2Obj(url: string): Record<string, string>` - URL 参数转对象
- `obj2Param(obj: Record<string, any>): string` - 对象转 URL 参数
- `generateTreeData(data: any[], options?: TreeOptions): any[]` - 生成树形数据
- `rgbToHex(r: number, g: number, b: number): string` - RGB 转十六进制

### Keep-Alive 管理

#### `setupKeepAlive()`

初始化 Keep-Alive 管理 (在 App.vue 中调用)。

#### `useKeepAlive()`

获取 Keep-Alive 状态。

**返回**:
- `cachedViews: ComputedRef<string[]>` - 缓存的视图名称列表

#### `useKeepAliveStore()`

获取 Keep-Alive Store。

**方法**:
- `addCachedView(name: string): void` - 添加缓存
- `removeCachedView(name: string): void` - 移除缓存
- `clearCachedViews(): void` - 清空所有缓存

## 🔧 开发指南

### 安装依赖

```bash
pnpm install
```

### 类型检查

```bash
pnpm type-check
```

### 构建

```bash
pnpm build
```

### 清理

```bash
pnpm clean
```

## 🚀 使用示例

### 完整示例: 带日志的 API 调用

```typescript
import { createLogger, toAsync } from '@dintal/common'
import { apiClient } from '@dintal/shared'

const logger = createLogger('UserService')

export async function fetchUserProfile(userId: string) {
  logger.debug('Fetching user profile:', { userId })

  const { error, data } = await toAsync(
    apiClient.get(`/users/${userId}`)
  )

  if (error) {
    logger.error('Failed to fetch user profile:', error)
    return null
  }

  logger.info('User profile fetched successfully:', data)
  return data
}
```

### 完整示例: 带持久化的 Pinia Store

```typescript
import { defineStore } from 'pinia'
import { createLogger } from '@dintal/common'

const logger = createLogger('AuthStore')

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: '',
    userInfo: null as UserInfo | null,
    isAuthenticated: false
  }),

  actions: {
    setToken(token: string) {
      logger.debug('Setting token')
      this.token = token
      this.isAuthenticated = !!token
    },

    clearAuth() {
      logger.info('Clearing authentication')
      this.$reset()
    }
  },

  // 异步持久化配置
  asyncPersist: {
    key: 'auth-store',
    pick: ['token', 'userInfo', 'isAuthenticated'],
    beforeHydrate: () => logger.debug('Hydrating auth store'),
    afterHydrate: () => logger.info('Auth store hydrated')
  }
})
```

## 📝 注意事项

### Logger 使用规范

**重要**: 项目中所有日志输出必须使用 Logger,**禁止直接使用 `console.log`**。

**原因**:
1. Android Studio Logcat 不支持对象直接输出
2. 统一的日志格式,方便调试和追踪
3. 支持日志级别控制
4. 生产环境可通过环境变量禁用日志

### 依赖策略

`@dintal/common` 是基础工具层,**不应该依赖任何其他 `@dintal` 包**:

- ✅ 可以依赖: Vue, Pinia (peer dependencies)
- ✅ 可以依赖: npm 第三方包 (如有必要)
- ❌ 不能依赖: `@dintal/shared`, `@dintal/platform`, `@dintal/auth` 等

### 环境变量

所有环境变量都需要以 `VITE_` 开头,才能在客户端代码中访问:

```bash
# ✅ 正确
VITE_LOG_ENABLED=true
VITE_LOG_LEVEL=debug

# ❌ 错误 (无法访问)
LOG_ENABLED=true
LOG_LEVEL=debug
```

## 🤝 贡献指南

在添加新功能前,请确保:

1. **零依赖原则**: 不依赖其他 `@dintal` 包
2. **通用性**: 功能足够通用,适用于多个场景
3. **类型安全**: 提供完整的 TypeScript 类型定义
4. **文档完善**: 更新 README 和代码注释

## 📄 许可证

私有包,仅供 de-client 项目内部使用。

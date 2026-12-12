# @dintal/shared/http

业务层 HTTP 客户端 - 基于 Axios 和 VueUse useFetch 的统一请求封装

## 📦 模块概述

提供两种 HTTP 客户端方案:

1. **Axios 实例** (`httpInstance`) - 传统 Promise 风格,适用于命令式场景
2. **VueUse Fetch** (`useAuthFetch`) - 响应式风格,适用于组件和 Composables

## 🏗️ 架构说明

### 分层设计

```
@dintal/platform/http (基础设施层)
  ↓ 供 @dintal/auth 等底层包使用
@dintal/shared/http (业务层)
  ↓ 供应用代码使用
应用层 (apps/*)
```

### 核心特性

- ✅ **自动认证注入** - Authorization Bearer Token
- ✅ **业务 Headers** - scope (Keycloak realm), token_type
- ✅ **space-api 特殊处理** - 自动添加 X-USER-ID
- ✅ **401 自动处理** - 重置 Store + 刷新页面触发重新登录
- ✅ **请求追踪** - 唯一 Request ID + 性能监控
- ✅ **流式请求支持** - SSE / Stream (大模型场景)
- ✅ **跨平台 baseURL** - Vite Proxy / 本地资源 / 远程部署自动适配

## 📁 文件结构

```
http/
├── index.ts          # 统一导出
├── instance.ts       # Axios 实例 + 拦截器
├── fetch.ts          # VueUse Fetch 封装
├── types.ts          # TypeScript 类型定义
└── request-id.ts     # 请求 ID 生成器
```

## 🚀 快速开始

### 方案 1: Axios 实例 (Promise 风格)

适用于事件处理器、Pinia Actions、工具函数等命令式场景

```typescript
import { httpInstance } from '@dintal/shared/http'

// GET 请求
const response = await httpInstance.get('/api/users')
console.log(response.data)

// POST 请求
const response = await httpInstance.post('/api/users', {
	name: 'John',
	email: 'john@example.com'
})

// 带查询参数
const response = await httpInstance.get('/api/users', {
	params: { page: 1, limit: 10 }
})
```

### 方案 2: VueUse Fetch (响应式风格)

适用于 Vue 组件、Composables 等响应式场景

```typescript
import { useAuthFetch, useAuthFetchImmediate } from '@dintal/shared/http'

// 手动触发请求
const { data, error, isFetching, execute } = useAuthFetch('/api/users')
await execute()

// 立即执行请求
const { data, error, isFetching } = useAuthFetchImmediate('/api/users')

// 响应式监听
watch(data, (newData) => {
	console.log('Data updated:', newData)
})
```

### 方案 3: 一次性 Fetch (Promise 形式)

适用于非响应式的一次性请求

```typescript
import { authFetch } from '@dintal/shared/http'

// 在事件处理器中使用
async function handleDownload() {
	try {
		const blob = await authFetch<Blob>('/api/files/download')
		// 处理 blob...
	} catch (error) {
		console.error('Download Failed:', error)
	}
}
```

## 📖 API 文档

### httpInstance (Axios)

独立的 Axios 实例,已配置拦截器和认证逻辑

**配置:**
- `baseURL`: 动态计算 (Vite Proxy / 完整 URL / 相对路径)
- `timeout`: 60000ms (60s)
- `validateStatus`: 200-299

**自动注入 Headers:**
```typescript
{
  Authorization: 'Bearer <token>',
  scope: 'jhipster',  // 从 VITE_KEYCLOAK_REALM 读取
  token_type: 'Bearer',
  'X-USER-ID': '<user_uuid>'  // 仅 space-api
}
```

**拦截器功能:**
- ✅ 请求拦截: Token 注入 + 业务 Headers + Request ID + 性能监控
- ✅ 响应拦截: 日志记录 + 401 自动处理 + 友好错误信息

**使用示例:**
```typescript
// GET
const { data } = await httpInstance.get<User[]>('/api/users')

// POST
const { data } = await httpInstance.post<User>('/api/users', {
	name: 'John'
})

// PUT
await httpInstance.put(`/api/users/${id}`, userData)

// DELETE
await httpInstance.delete(`/api/users/${id}`)

// 下载文件
const { data: blob } = await httpInstance.get('/api/files/download', {
	responseType: 'blob'
})
```

### useAuthFetch()

基于 VueUse useFetch 的响应式请求封装

**函数签名:**
```typescript
function useAuthFetch<T = any>(
	url: string,
	options?: AuthFetchOptions
): UseFetchReturn<T>
```

**参数:**
- `url`: 请求 URL
- `options`: 请求配置
  - `withAuth`: 是否添加 Token (默认: true)
  - `withBusinessHeaders`: 是否添加业务 headers (默认: true)
  - `withUserId`: 是否添加 X-USER-ID (默认: 自动检测 URL)
  - `method`: HTTP 方法
  - `body`: 请求体
  - `headers`: 自定义 headers
  - `immediate`: 是否立即执行 (默认: false)
  - `timeout`: 超时时间 (默认: 60000ms)

**返回值:**
```typescript
{
	data: Ref<T | null>,
	error: Ref<any>,
	isFetching: Ref<boolean>,
	isFinished: Ref<boolean>,
	statusCode: Ref<number | null>,
	response: Ref<Response | null>,
	execute: () => Promise<any>,
	abort: () => void
}
```

**使用示例:**
```typescript
// 基础用法
const { data, error, isFetching, execute } = useAuthFetch('/api/users')
await execute()

// POST 请求
const { data, execute } = useAuthFetch('/api/users', {
	method: 'POST',
	body: JSON.stringify({ name: 'John' })
}).json()

// 下载文件
const { data: blob } = useAuthFetch('/api/files/download').blob()

// 禁用认证
const { data } = useAuthFetch('/public/config', {
	withAuth: false
})
```

### useAuthFetchImmediate()

立即执行的响应式请求

**函数签名:**
```typescript
function useAuthFetchImmediate<T = any>(
	url: string,
	options?: AuthFetchOptions
): UseFetchReturn<T>
```

**使用示例:**
```typescript
// 组件加载时立即请求
const { data, error, isFetching } = useAuthFetchImmediate('/api/users')

// 响应式监听
watch(data, (newData) => {
	console.log('Users:', newData)
})
```

### authFetch()

一次性 Promise 请求

**函数签名:**
```typescript
async function authFetch<T = any>(
	url: string,
	options?: AuthFetchOptions
): Promise<T>
```

**使用示例:**
```typescript
// 事件处理器
async function handleSubmit() {
	try {
		const user = await authFetch<User>('/api/users', {
			method: 'POST',
			body: JSON.stringify(formData)
		})
		console.log('Created:', user)
	} catch (error) {
		console.error('Failed:', error)
	}
}
```

### useAuthFetchStream()

流式请求 (SSE / Stream)

**函数签名:**
```typescript
function useAuthFetchStream(
	url: string,
	callbacks?: StreamCallbacks,
	options?: StreamRequestOptions
): AbortController
```

**参数:**
- `callbacks`: 流式回调
  - `onStart`: 流开始
  - `onChunk`: 接收数据块
  - `onEnd`: 流结束
  - `onError`: 发生错误
- `options`: 请求配置

**使用示例:**
```typescript
import { useAuthFetchStream } from '@dintal/shared/http'

// 大模型流式输出
const output = ref('')
const controller = useAuthFetchStream(
	'/api/chat/stream',
	{
		onStart: () => {
			console.log('Stream started')
			output.value = ''
		},
		onChunk: (chunk) => {
			// 实时接收数据块
			output.value += chunk
		},
		onEnd: () => {
			console.log('Stream completed')
		},
		onError: (error) => {
			console.error('Stream error:', error)
		}
	},
	{
		method: 'POST',
		body: JSON.stringify({ message: 'Hello' })
	}
)

// 取消流式请求
function stopStream() {
	controller.abort()
}
```

### generateRequestId()

生成唯一请求 ID

**函数签名:**
```typescript
function generateRequestId(): string
```

**格式:** `req_{timestamp}_{random}`

**示例:** `req_1703145600000_k7x9m2p4q`

## 📝 TypeScript 类型

### ApiResponse<T>

统一 API 响应格式

```typescript
interface ApiResponse<T = any> {
	code: number
	message: string
	data: T
}
```

### PaginationParams

分页请求参数

```typescript
interface PaginationParams {
	offset?: number        // 偏移量 (默认 0)
	limit?: number         // 每页条数 (默认 10)
	keywords?: string      // 搜索关键词
	orders?: OrderRule[]   // 排序规则
}
```

### PaginationResponse<T>

分页响应数据

```typescript
interface PaginationResponse<T = any> {
	result: T[]           // 结果列表
	total: number         // 总数
	offset: number        // 偏移量
	limit: number         // 每页条数
	page_number: number   // 页码
	countable: boolean    // 是否可统计
	orders?: OrderRule[]  // 排序规则
}
```

### OrderEnum

排序枚举

```typescript
enum OrderEnum {
	ASC = 'ASC',
	DESC = 'DESC'
}
```

### AuthFetchOptions

带认证的 Fetch 请求配置

```typescript
interface AuthFetchOptions extends UseFetchOptions {
	withAuth?: boolean              // 是否添加 Token (默认: true)
	withBusinessHeaders?: boolean   // 是否添加业务 headers (默认: true)
	withUserId?: boolean            // 是否添加 X-USER-ID (默认: 自动检测)
	method?: string
	body?: BodyInit
	headers?: HeadersInit
}
```

## 🔧 baseURL 动态配置

### 策略说明

**1. Vite Dev Server (本地开发)**
- 所有平台: `baseURL = '/'`
- 触发 Vite Proxy (`/api`, `/services`, `/keycloak`, `/oauth2`)
- Web: `http://localhost:5173`
- Electron: `http://localhost:5172`
- Capacitor: `http://192.168.x.x:5174`

**2. 本地资源加载模式 (需要完整 URL)**
- Capacitor iOS: `capacitor://localhost`
- Capacitor Android: `https://localhost`
- Electron: `file://` 或 `app://`
- 使用 `VITE_API_BASE_URL` 环境变量

**3. 远程资源加载模式 (相对路径)**
- Web 生产: `https://apps.dev2.aquaintelling.com/de-space/`
- Capacitor 远程: 同上
- `baseURL = '/'` (同源,直接请求)

### 环境变量配置

```bash
# .env.dev
VITE_API_BASE_URL=https://apps.dev2.aquaintelling.com

# .env.sit
VITE_API_BASE_URL=https://apps.sit.aquaintelling.com

# .env.prod
VITE_API_BASE_URL=https://apps.aquaintelling.com
```

## 🛡️ 错误处理

### 401 未授权

自动处理流程:
1. 重置所有业务 Store (`resetAllStores()`)
2. 刷新页面 (`window.location.reload()`)
3. 路由守卫检测未认证状态
4. 自动跳转登录:
   - OAuth2 模式: `keycloak.login()` 重定向
   - 密码模式: `router.push('/login')`

### 500 服务器错误

友好错误信息: "服务正在升级,请稍后再试"

### 自定义错误处理

```typescript
try {
	const response = await httpInstance.get('/api/users')
} catch (error) {
	if (error.response?.status === 404) {
		console.error('User not found')
	} else {
		console.error('Request failed:', error.message)
	}
}
```

## 📊 日志追踪

### Request ID

每个请求自动生成唯一 ID,用于日志追踪和性能监控

```typescript
// 请求日志
Request req_1703145600000_k7x9m2p4q {
	method: 'GET',
	url: '/api/users',
	params: { page: 1 }
}

// 响应日志
Response req_1703145600000_k7x9m2p4q - 245ms {
	status: 200,
	data: [...]
}
```

### 性能监控

自动记录请求耗时 (`_startTime` → 响应时间)

## 🎯 最佳实践

### 1. 选择合适的方案

**使用 Axios (`httpInstance`):**
- ✅ Pinia Actions
- ✅ 事件处理器
- ✅ 工具函数
- ✅ 需要拦截器的场景

**使用 VueUse Fetch (`useAuthFetch`):**
- ✅ Vue 组件
- ✅ Composables
- ✅ 需要响应式数据
- ✅ 需要取消请求

### 2. 类型安全

```typescript
// 定义响应类型
interface User {
	id: string
	name: string
	email: string
}

// Axios
const { data } = await httpInstance.get<ApiResponse<User[]>>('/api/users')
const users = data.data  // User[]

// VueUse Fetch
const { data } = useAuthFetch<User[]>('/api/users').json()
// data.value: User[] | null
```

### 3. 分页请求

```typescript
import type { PaginationParams, PaginationResponse } from '@dintal/shared/http'

// 请求参数
const params: PaginationParams = {
	offset: 0,
	limit: 10,
	keywords: '搜索关键词',
	orders: [{ name: 'created_at', type: OrderEnum.DESC }]
}

// 发起请求
const { data } = await httpInstance.get<ApiResponse<PaginationResponse<User>>>(
	'/api/users',
	{ params }
)

// 使用数据
const users = data.data.result  // User[]
const total = data.data.total   // number
```

### 4. 文件下载

```typescript
// Axios
const { data: blob } = await httpInstance.get('/api/files/download', {
	responseType: 'blob'
})

// 触发下载
const url = URL.createObjectURL(blob)
const a = document.createElement('a')
a.href = url
a.download = 'file.pdf'
a.click()
URL.revokeObjectURL(url)

// VueUse Fetch
const { data: blob } = useAuthFetch('/api/files/download').blob()
```

### 5. 取消请求

```typescript
// Axios
const source = axios.CancelToken.source()
httpInstance.get('/api/users', {
	cancelToken: source.token
})
source.cancel('User canceled')

// VueUse Fetch
const { abort } = useAuthFetch('/api/users')
abort('User canceled')
```

## 🔗 相关文档

- [VueUse useFetch](https://vueuse.org/core/useFetch/)
- [Axios 文档](https://axios-http.com/)
- [@dintal/platform 平台适配器](../../platform/README.md)
- [@dintal/auth 认证系统](../../auth/README.md)

## ⚠️ 注意事项

1. **禁止直接使用 axios** - 必须使用 `httpInstance`
2. **禁止直接使用 fetch** - 必须使用 `useAuthFetch` 或 `authFetch`
3. **space-api 自动添加 X-USER-ID** - 无需手动添加
4. **401 会自动刷新页面** - 无需手动处理
5. **Request ID 自动生成** - 用于日志追踪
6. **baseURL 自动适配** - 无需手动配置

## 📦 依赖

```json
{
	"dependencies": {
		"@dintal/auth": "workspace:*",
		"@dintal/common": "workspace:*",
		"@vueuse/core": "^11.4.0",
		"axios": "^1.7.9",
		"vue": "^3.5.13"
	}
}
```

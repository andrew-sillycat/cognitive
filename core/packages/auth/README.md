# @dintal/auth

跨平台认证和权限管理包 - 支持 OAuth2 (Web PC) 和密码模式 (Desktop/Mobile)。

## 📦 包信息

- **版本**: 1.0.0
- **类型**: 私有包 (monorepo 内部使用)
- **依赖**: Vue 3.5+, Pinia 3.0+, Vue Router 4.5+, keycloak-js, @dintal/common, @dintal/platform

## 🎯 设计理念

`@dintal/auth` 提供**双认证模式**支持,根据平台自动选择最合适的认证方式:

- **Web PC**: OAuth2 授权码模式 (keycloak-js)
- **Web Mobile/Desktop/Mobile**: 密码模式 (REST API)

### 架构模式

采用 **Composable + Utils + Pinia** 架构:

```
Composables (useAuth, usePermission)
    ↓
Pinia Store (authStore)
    ↓
Utils (authApi, tokenUtils, permissionUtils)
    ↓
Platform Adapters (@dintal/platform)
```

### 参考项目

- **de-chat-client**: 密码模式登录、Token 刷新、Introspection 验证
- **de-training**: OAuth2 模式、角色权限、403 页面处理

## ✨ 核心特性

### 1. 双认证模式

#### OAuth2 授权码模式 (Web PC)

- 使用 `keycloak-js` 实现
- 自动重定向到 Keycloak 登录页
- 支持 PKCE (Proof Key for Code Exchange)
- Token 自动刷新

#### 密码模式 (其他平台)

- REST API 登录
- 用户名 + 密码认证
- Token 手动刷新 (60s 间隔)
- Introspection 验证

### 2. Token 自动刷新机制

- **刷新间隔**: 60 秒
- **验证方式**: Introspection API
- **失效处理**: 自动登出 + 重定向登录页

### 3. 角色权限控制

- **应用级别权限**: 检查用户是否有访问应用的权限 (如 `ROLE_RUNTIME_USER`)
- **路由级别权限**: 通过 `requiresAuth` 控制路由访问
- **403 页面**: 权限不足时显示禁止访问页面

### 4. 跨平台支持

- 自动适配不同平台的认证方式
- 统一的 API 接口
- 平台无关的业务代码

### 5. VueUse 集成

使用 VueUse 减少 70-80% 代码量:

- `useAsyncState`: 异步状态管理
- `computed` / `ref`: 响应式状态

## 📚 核心 API

### 1. `useAuth()` Composable

提供认证相关的状态和操作方法。

#### 基本用法

```vue
<script setup lang="ts">
import { useAuth } from '@dintal/auth'

const {
  isAuthenticated,      // 是否已认证
  currentUser,          // 当前用户信息
  accessToken,          // 访问令牌
  loginLoading,         // 登录加载状态
  loginError,           // 登录错误信息
  login,                // 登录方法
  logout                // 登出方法
} = useAuth()

// 密码模式登录
async function handleLogin() {
  const success = await login('username', 'password')
  if (success) {
    console.log('登录成功', currentUser.value)
  } else {
    console.error('登录失败', loginError.value)
  }
}

// 登出
async function handleLogout() {
  await logout()
}
</script>

<template>
  <div v-if="isAuthenticated">
    <p>欢迎, {{ currentUser?.username }}</p>
    <button @click="handleLogout">登出</button>
  </div>
  <div v-else>
    <button @click="handleLogin" :disabled="loginLoading">
      {{ loginLoading ? '登录中...' : '登录' }}
    </button>
    <p v-if="loginError" class="error">{{ loginError }}</p>
  </div>
</template>
```

#### API 参考

**状态**:
- `isAuthenticated: ComputedRef<boolean>` - 是否已认证
- `currentUser: ComputedRef<UserInfo | null>` - 当前用户信息
- `accessToken: ComputedRef<string | null>` - 访问令牌
- `loginLoading: Ref<boolean>` - 登录加载状态
- `loginError: Ref<string | null>` - 登录错误信息
- `logoutLoading: Ref<boolean>` - 登出加载状态

**方法**:
- `login(username: string, password: string): Promise<boolean>` - 密码模式登录
- `logout(): Promise<void>` - 登出 (清除本地状态 + 调用后端 API)
- `refreshAccessToken(): Promise<boolean>` - 刷新访问令牌 (密码模式)

### 2. `usePermission()` Composable

提供权限检查功能。

#### 基本用法

```vue
<script setup lang="ts">
import { usePermission } from '@dintal/auth'

const { currentUser, userRoles, checkRole, checkAppRole } = usePermission()

// 检查单个角色
const isAdmin = checkRole('ROLE_ADMIN')

// 检查应用级别权限 (带日志记录)
const hasAppAccess = checkAppRole('ROLE_RUNTIME_USER')
</script>

<template>
  <div v-if="checkRole('ROLE_ADMIN')">
    <h2>管理员面板</h2>
  </div>
  <div v-else>
    <h2>普通用户</h2>
  </div>
</template>
```

#### API 参考

**状态**:
- `currentUser: ComputedRef<UserInfo | null>` - 当前用户信息
- `userRoles: ComputedRef<string[]>` - 用户角色列表

**方法**:
- `checkRole(role: string): boolean` - 检查是否拥有指定角色
- `checkAppRole(requiredRole: string): boolean` - 检查应用级别权限 (带日志记录)

### 3. `createAuthGuard()` 路由守卫工厂函数

创建认证路由守卫,支持登录检查、权限验证、动态路由注册等。

#### 基本用法

```typescript
import { createRouter } from 'vue-router'
import { createAuthGuard } from '@dintal/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    // 静态路由 (总是注册)
    { path: '/login', component: Login, meta: { requiresAuth: false } },
    { path: '/403', component: Forbidden, meta: { requiresAuth: false } },
    { path: '/404', component: NotFound, meta: { requiresAuth: false } }
  ]
})

// 基础用法 (只检查登录)
const authGuard = createAuthGuard({
  loginPath: '/login',
  forbiddenPath: '/403',
  whitelist: ['/login', '/403', '/404']
})

router.beforeEach(authGuard)
```

#### 完整用法 (应用级别权限 + 动态路由)

```typescript
import { createRouter } from 'vue-router'
import { createAuthGuard } from '@dintal/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    // 静态路由
    { path: '/login', component: Login, meta: { requiresAuth: false } },
    { path: '/403', component: Forbidden, meta: { requiresAuth: false } }
  ]
})

// 异步路由 (需要登录且有权限后才注册)
const asyncRoutes = [
  { path: '/', component: Home },
  { path: '/users', component: Users },
  { path: '/settings', component: Settings }
]

const authGuard = createAuthGuard({
  loginPath: '/login',
  forbiddenPath: '/403',
  whitelist: ['/login', '/403', '/404'],
  requiredRole: 'ROLE_RUNTIME_USER',  // 应用级别权限
  asyncRoutes,                        // 动态路由
  onPermissionDenied: () => {
    console.error('用户无权限访问应用')
  }
}, router)

router.beforeEach(authGuard)
```

#### 配置选项

```typescript
interface AuthGuardOptions {
  /** 登录页路径 (默认: '/login') */
  loginPath?: string

  /** 403 禁止访问页路径 (默认: '/403') */
  forbiddenPath?: string

  /** 默认是否需要认证 (默认: true, 除了 requiresAuth: false 的路由) */
  defaultRequiresAuth?: boolean

  /** 白名单路径 (无需认证即可访问) */
  whitelist?: string[]

  /** 应用必需的角色 (为空则不检查应用级别权限) */
  requiredRole?: string

  /** 异步路由 (需要登录且有权限后才动态注册) */
  asyncRoutes?: RouteRecordRaw[]

  /** 权限不足时的回调 */
  onPermissionDenied?: () => void
}
```

### 4. `AuthPlugin` Vue 插件

自动启动 Token 刷新机制。

#### 基本用法

```typescript
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import AuthPlugin from '@dintal/auth'

const app = createApp(App)
const pinia = createPinia()

app.use(pinia)
app.use(AuthPlugin, {
  keycloakConfig: {
    url: import.meta.env.VITE_KEYCLOAK_URL,
    realm: import.meta.env.VITE_KEYCLOAK_REALM,
    clientId: import.meta.env.VITE_KEYCLOAK_CLIENT_ID,
    clientSecret: import.meta.env.VITE_KEYCLOAK_CLIENT_SECRET
  },
  authMode: 'password', // 'password' | 'oauth2'
  refreshBufferSeconds: 300 // 提前 5 分钟刷新
})
app.mount('#app')
```

### 5. Token 管理工具函数

提供 Token 的同步访问和缓存管理,主要用于 HTTP 拦截器。

#### API 参考

```typescript
import { getToken, setToken, removeToken, initTokenCache } from '@dintal/auth'

// 1. 初始化 Token 缓存 (应用启动时调用,必须在 Pinia 之前)
await initTokenCache()

// 2. 同步获取 Token (HTTP 拦截器中使用)
const token = getToken()
if (token) {
  headers.Authorization = `Bearer ${token}`
}

// 3. 设置 Token (同时更新内存缓存、secureStorage 和 Cookie)
await setToken('eyJhbGci...')

// 4. 移除 Token (清除所有存储)
await removeToken()
```

**函数说明**:
- `initTokenCache(): Promise<void>` - 初始化 Token 缓存 (从 secureStorage 预加载到内存)
- `getToken(): string | null` - 同步获取 Token (从内存缓存)
- `setToken(token: string): Promise<void>` - 设置 Token (更新内存、secureStorage、Cookie)
- `removeToken(): Promise<void>` - 移除 Token (清除所有存储)

**使用场景**:
- `initTokenCache()` - 在 `main.ts` 中,Pinia 初始化之前调用
- `getToken()` - 在 HTTP 拦截器中同步获取 Token
- `setToken()` / `removeToken()` - 由 `authStore` 内部调用,业务代码无需直接使用

### 6. Cookie 管理工具函数 (Web PC 专用)

提供 Cookie 和 LocalStorage 的同步管理,用于 Web PC OAuth2 场景。

#### API 参考

```typescript
import { setAuthCookies, clearAuthCookies, COOKIE_KEYS } from '@dintal/auth'

// 1. 设置认证 Cookie 和 LocalStorage
setAuthCookies('eyJhbGci...', '123e4567-e89b-12d3-a456-426614174000')
// 自动设置:
// - Cookie['Authorization'] = 'Bearer eyJhbGci...'
// - Cookie['x-user-id'] = '123e4567-e89b-12d3-a456-426614174000'
// - localStorage['token'] = 'eyJhbGci...'
// - localStorage['x-user-id'] = '123e4567-e89b-12d3-a456-426614174000'

// 2. 自定义 Cookie 配置
setAuthCookies('eyJhbGci...', 'user-id', {
  domain: '.example.com',
  expires: 7 // 7 天过期
})

// 3. 清除认证 Cookie 和 LocalStorage
clearAuthCookies()
```

**函数说明**:
- `setAuthCookies(token: string, userId: string, options?: CookieAttributes): void` - 设置认证 Cookie 和 LocalStorage
- `clearAuthCookies(): void` - 清除认证 Cookie 和 LocalStorage
- `COOKIE_KEYS` - Cookie 键名常量 (`Authorization`, `x-user-id`)

**环境变量**:
- `VITE_COOKIE_DOMAIN` - Cookie 域名配置 (可选,localhost 下自动忽略)

**注意事项**:
- 此功能由 `setToken()` / `removeToken()` 内部自动调用
- 业务代码通常无需直接使用
- 仅在 Web PC 平台生效 (Capacitor/Electron 不使用 Cookie)

### 7. 路由守卫工具函数

#### `resetAsyncRoutesFlag()`

重置动态路由注册标志,用于登出时清理路由状态。

```typescript
import { resetAsyncRoutesFlag } from '@dintal/auth'
import { resetRouter } from '@/router'

async function handleLogout() {
  await logout()           // 清除认证状态
  resetRouter()            // 清除动态路由
  resetAsyncRoutesFlag()   // 重置注册标志
  router.replace('/login')
}
```

**使用场景**:
- 用户登出后,需要清除动态注册的路由
- 确保下次登录时可以重新注册动态路由

## 🔧 完整集成示例

### 1. main.ts (应用入口)

```typescript
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createRouter, createWebHistory } from 'vue-router'
import { createPersistedStateAsync } from '@dintal/common'
import { storage } from '@dintal/platform'
import AuthPlugin, { createAuthGuard, initTokenCache } from '@dintal/auth'
import App from './App.vue'

// ========== 1. 初始化 Token 缓存 (必须在 Pinia 之前) ==========
await initTokenCache()

// ========== 2. 创建 Pinia ==========
const pinia = createPinia()

// 配置异步持久化
pinia.use(createPersistedStateAsync({
  storage: {
    getItem: async (key) => await storage.getItem(key),
    setItem: async (key, value) => await storage.setItem(key, value)
  }
}))

// ========== 3. 创建路由 ==========
const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: () => import('./views/Login.vue'), meta: { requiresAuth: false } },
    { path: '/403', component: () => import('./views/Forbidden.vue'), meta: { requiresAuth: false } }
  ]
})

// 异步路由 (需要登录且有权限后才注册)
const asyncRoutes = [
  { path: '/', component: () => import('./views/Home.vue') },
  { path: '/users', component: () => import('./views/Users.vue') }
]

// 配置路由守卫
const authGuard = createAuthGuard({
  loginPath: '/login',
  forbiddenPath: '/403',
  whitelist: ['/login', '/403', '/404'],
  requiredRole: 'ROLE_RUNTIME_USER',
  asyncRoutes
}, router)

router.beforeEach(authGuard)

// ========== 4. 创建应用 ==========
const app = createApp(App)

app.use(pinia)
app.use(router)

// ========== 5. 安装认证插件 (Token 自动刷新) ==========
app.use(AuthPlugin, {
  keycloakConfig: {
    url: import.meta.env.VITE_KEYCLOAK_URL,
    realm: import.meta.env.VITE_KEYCLOAK_REALM,
    clientId: import.meta.env.VITE_KEYCLOAK_CLIENT_ID,
    clientSecret: import.meta.env.VITE_KEYCLOAK_CLIENT_SECRET
  },
  authMode: 'password', // 'password' | 'oauth2'
  refreshBufferSeconds: 300 // 提前 5 分钟刷新
})

app.mount('#app')
```

### 2. Login.vue (登录页)

```vue
<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuth } from '@dintal/auth'

const router = useRouter()
const { login, loginLoading, loginError } = useAuth()

const username = ref('')
const password = ref('')

async function handleLogin() {
  const success = await login(username.value, password.value)
  if (success) {
    router.push('/')
  }
}
</script>

<template>
  <div class="login-page">
    <h1>登录</h1>
    <form @submit.prevent="handleLogin">
      <input v-model="username" placeholder="用户名" required />
      <input v-model="password" type="password" placeholder="密码" required />
      <button type="submit" :disabled="loginLoading">
        {{ loginLoading ? '登录中...' : '登录' }}
      </button>
      <p v-if="loginError" class="error">{{ loginError }}</p>
    </form>
  </div>
</template>
```

### 3. Home.vue (首页 - 需要登录)

```vue
<script setup lang="ts">
import { useAuth, usePermission } from '@dintal/auth'
import { useRouter } from 'vue-router'

const router = useRouter()
const { currentUser, logout } = useAuth()
const { hasRole } = usePermission()

const isAdmin = hasRole('ROLE_ADMIN')

async function handleLogout() {
  await logout()
  router.push('/login')
}
</script>

<template>
  <div class="home-page">
    <h1>欢迎, {{ currentUser?.username }}</h1>

    <div v-if="isAdmin">
      <h2>管理员面板</h2>
      <router-link to="/users">用户管理</router-link>
    </div>

    <button @click="handleLogout">登出</button>
  </div>
</template>
```

### 4. .env 配置

```bash
# Keycloak 配置
VITE_KEYCLOAK_URL=https://keycloak.example.com
VITE_KEYCLOAK_REALM=my-realm
VITE_KEYCLOAK_CLIENT_ID=my-client
VITE_KEYCLOAK_CLIENT_SECRET=my-secret

# 后端 API 地址
VITE_API_BASE_URL=https://api.example.com

# 应用必需角色
VITE_REQUIRED_ROLE=ROLE_RUNTIME_USER

# Cookie 配置 (Web PC 专用,可选)
VITE_COOKIE_DOMAIN=.example.com

# 日志配置 (可选)
VITE_LOG_ENABLED=true
VITE_LOG_LEVEL=info
```

## 📂 目录结构

```
packages/auth/
├── src/
│   ├── types/                       # 类型定义
│   │   ├── auth.ts                  # 认证类型
│   │   ├── user.ts                  # 用户类型
│   │   ├── token.ts                 # Token 类型
│   │   ├── permission.ts            # 权限类型
│   │   ├── api.ts                   # API 响应类型
│   │   ├── keycloak.ts              # Keycloak 类型
│   │   └── index.ts                 # 类型导出
│   ├── stores/                      # Pinia Store
│   │   ├── authStore.ts             # 认证状态管理
│   │   └── index.ts                 # Store 导出
│   ├── composables/                 # Composables
│   │   ├── useAuth.ts               # 认证 Composable
│   │   ├── usePermission.ts         # 权限 Composable
│   │   ├── useKeycloak.ts           # Keycloak Composable
│   │   └── index.ts                 # Composable 导出
│   ├── guards/                      # 路由守卫
│   │   └── authGuard.ts             # 认证路由守卫 (含 resetAsyncRoutesFlag)
│   ├── views/                       # 视图组件
│   │   └── ForbiddenView.vue        # 403 页面
│   ├── plugins/                     # Vue 插件
│   │   └── auth.ts                  # Auth 插件 (Token 自动刷新)
│   ├── utils/                       # 工具函数
│   │   ├── authApi.ts               # 认证 API (登录、登出、刷新)
│   │   ├── tokenUtils.ts            # Token 工具 (解析、验证、缓存管理)
│   │   ├── cookieUtils.ts           # Cookie 工具 (Web PC 专用)
│   │   ├── permissionUtils.ts       # 权限工具 (检查角色)
│   │   ├── oauth2.ts                # OAuth2 工具
│   │   ├── keycloakInstance.ts      # Keycloak 实例管理
│   │   └── index.ts                 # 工具导出
│   └── index.ts                     # 主入口文件
├── package.json
├── tsconfig.json
└── README.md
```

## 📖 高级功能

### 1. OAuth2 模式 (Web PC)

OAuth2 模式使用 `keycloak-js` 实现,自动处理授权码流程。

#### 初始化

```typescript
// main.ts
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import AuthPlugin, { initTokenCache } from '@dintal/auth'
import App from './App.vue'

// 1. 初始化 Token 缓存
await initTokenCache()

// 2. 创建应用
const app = createApp(App)
const pinia = createPinia()

app.use(pinia)

// 3. 安装认证插件 (OAuth2 模式)
app.use(AuthPlugin, {
  keycloakConfig: {
    url: import.meta.env.VITE_KEYCLOAK_URL,
    realm: import.meta.env.VITE_KEYCLOAK_REALM,
    clientId: import.meta.env.VITE_KEYCLOAK_CLIENT_ID
  },
  authMode: 'oauth2' // 关键: 设置为 oauth2 模式
})

// 注意: OAuth2 模式下,app.mount('#app') 由插件内部自动执行
```

#### 特性

- 自动重定向到 Keycloak 登录页
- PKCE 支持
- Token 自动刷新 (每 60 秒检查,70 秒 minValidity)
- SSO (Single Sign-On)

### 2. Token 刷新机制

#### 密码模式 - 智能刷新 (基于过期时间)

```typescript
// AuthPlugin 自动启动智能刷新
app.use(AuthPlugin, {
  keycloakConfig: { ... },
  authMode: 'password',
  refreshBufferSeconds: 300 // 提前 5 分钟刷新
})
```

**刷新策略**:
1. 解析 Token 获取过期时间
2. 计算刷新时间 = 过期时间 - 缓冲时间
3. 使用 `setTimeout` 调度刷新
4. 刷新成功后递归调用自己

**优势**:
- 避免固定间隔轮询 (减少无效后端调用)
- 基于实际过期时间,精确刷新
- 自动调度下一次刷新

#### OAuth2 模式 - 固定间隔刷新

```typescript
// AuthPlugin 自动启动 OAuth2 刷新
app.use(AuthPlugin, {
  keycloakConfig: { ... },
  authMode: 'oauth2'
})
```

**刷新策略**:
- 每 60 秒调用 `keycloak.updateToken(70)`
- 如果 Token 在 70 秒内过期,则刷新
- 刷新成功后同步到 authStore

#### 手动刷新 (密码模式)

```typescript
import { useAuth } from '@dintal/auth'

const { refreshAccessToken } = useAuth()

async function handleRefresh() {
  const success = await refreshAccessToken()
  if (success) {
    console.log('Token refreshed')
  } else {
    console.error('Token refresh failed')
  }
}
```

### 3. Token 缓存管理

#### 初始化缓存 (应用启动时)

```typescript
// main.ts
import { initTokenCache } from '@dintal/auth'

// 必须在 Pinia 初始化之前调用
await initTokenCache()

const pinia = createPinia()
// ...
```

#### HTTP 拦截器中使用

```typescript
// http/instance.ts
import { getToken } from '@dintal/auth'
import axios from 'axios'

const instance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL
})

// 请求拦截器
instance.interceptors.request.use(config => {
  const token = getToken() // 同步获取 Token
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

export default instance
```

### 4. Cookie 管理 (Web PC 专用)

#### 自动同步机制

Token 更新时自动同步到 Cookie 和 LocalStorage:

```typescript
// authStore.ts 内部实现
import { setToken } from '@dintal/auth'

function setTokens(tokenData: TokenData) {
  tokens.value = tokenData

  // 自动同步到:
  // 1. 内存缓存
  // 2. secureStorage
  // 3. Cookie (Authorization + x-user-id)
  // 4. LocalStorage (token + x-user-id)
  setToken(tokenData.access_token)
}
```

#### 环境变量配置

```bash
# .env
VITE_COOKIE_DOMAIN=.example.com  # 跨子域共享 Cookie
```

**注意事项**:
- localhost 环境下自动忽略 `domain` 配置
- 仅在 Web PC 平台生效
- Capacitor/Electron 不使用 Cookie

### 5. 动态路由管理

#### 登出时重置路由

```typescript
import { resetAsyncRoutesFlag } from '@dintal/auth'
import { resetRouter } from '@/router'

async function handleLogout() {
  await logout()           // 1. 清除认证状态
  resetRouter()            // 2. 清除动态路由
  resetAsyncRoutesFlag()   // 3. 重置注册标志
  router.replace('/login') // 4. 跳转登录页
}
```

**为什么需要重置**:
- 动态路由只注册一次 (避免重复注册)
- 登出后需要清除路由状态
- 下次登录时重新注册动态路由

### 6. 权限指令 (TODO)

未来版本将支持自定义指令:

```vue
<template>
  <!-- 只有管理员可见 -->
  <button v-permission="'ROLE_ADMIN'">删除用户</button>

  <!-- 拥有任意一个角色可见 -->
  <button v-permission-any="['ROLE_ADMIN', 'ROLE_MODERATOR']">管理</button>

  <!-- 拥有所有角色可见 -->
  <button v-permission-all="['ROLE_ADMIN', 'ROLE_SUPER']">超级管理</button>
</template>
```

## 📝 注意事项

### 平台适配

- **Web PC**: 自动使用 OAuth2 模式 (可配置)
- **其他平台**: 自动使用密码模式
- 平台检测基于 `authMode` 配置参数

### 安全存储

- **Token**: 存储在 `@dintal/platform` 的 Secure Storage (iOS Keychain / Android KeyStore)
- **用户信息**: 存储在 `@dintal/platform` 的普通 Storage
- **Cookie**: 仅 Web PC 平台使用,存储 `Authorization` 和 `x-user-id`
- **LocalStorage**: 仅 Web PC 平台使用,存储 `token` 和 `x-user-id`
- 所有敏感数据自动加密

### Token 缓存机制

- **内存缓存**: 提供同步访问 (HTTP 拦截器使用)
- **持久化存储**: secureStorage (跨平台一致)
- **Cookie/LocalStorage**: Web PC 专用 (OAuth2 场景)
- **初始化**: 必须在应用启动时调用 `initTokenCache()`

### 登出行为

登出时会清除:
1. 认证状态 (Token、用户信息)
2. 所有业务 Store (除了白名单: 主题、语言等)
3. Keep-Alive 缓存
4. Cookie 和 LocalStorage (Web PC)
5. 调用后端登出 API

**OAuth2 模式特殊处理**:
- 先清除本地状态
- 再调用 `keycloak.logout()` 重定向
- 重定向后下面的代码不会执行

### 异步持久化

使用 `asyncPersist` 持久化认证状态,刷新页面时自动恢复:

```typescript
// authStore.ts
export const useAuthStore = defineStore('auth', {
  state: () => ({ ... }),
  asyncPersist: {
    storage: secureStorage,
    pick: ['tokens', 'user']
  }
})
```

**注意事项**:
- 路由守卫会等待 Store 恢复 (最多 500ms)
- Token 自动刷新依赖 `watch` 监听 `isAuthenticated` 变化
- 刷新页面时,异步恢复完成后会自动启动 Token 刷新

### 路由守卫执行顺序

1. 等待 Store 从异步持久化恢复 (最多 500ms)
2. 检查是否已登录访问登录页 → 重定向到首页
3. 检查白名单路径 → 直接放行
4. 检查路由是否需要登录 → 未登录跳转登录页
5. 检查应用级别权限 → 无权限跳转 403
6. 动态注册异步路由 (仅一次)
7. 放行

### HTTP 拦截器集成

```typescript
// http/instance.ts
import { getToken } from '@dintal/auth'
import axios from 'axios'

const instance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL
})

// 请求拦截器
instance.interceptors.request.use(config => {
  const token = getToken() // 同步获取 Token
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 响应拦截器 (401 处理)
instance.interceptors.response.use(
  response => response,
  async error => {
    if (error.response?.status === 401) {
      // Token 失效,清除认证状态
      const authStore = useAuthStore()
      await authStore.clearAuth()

      // 跳转登录页
      router.push('/login')
    }
    return Promise.reject(error)
  }
)

export default instance
```

## 🔗 参考项目

### de-chat-client (keycloakService.ts)

设计模式参考:
- Class-based Service → Composable + Utils
- 密码模式登录 + Introspection 验证
- 60s 自动刷新机制
- 平台差异处理 (Web proxy vs 完整 URL)

### de-training (keycloak.ts)

逻辑处理参考:
- OAuth2 模式 + keycloak-js
- requiredRole 权限检查
- 403 页面渲染逻辑
- onPermissionDenied 回调

## 🤝 贡献指南

在修改认证逻辑前,请确保:

1. **向后兼容**: 不破坏现有认证流程
2. **平台适配**: 支持所有平台 (Web PC/Mobile, Capacitor, Electron)
3. **安全性**: Token 存储在 Secure Storage
4. **类型安全**: 完整的 TypeScript 类型定义
5. **文档更新**: 更新 README 和代码注释

## 📄 许可证

私有包,仅供 de-client 项目内部使用。

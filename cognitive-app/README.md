# dintal-harvest-app

认知中心（Cognitive Center）前端，从 dintal-app 抽离为独立 web-app，可独立构建并供 dintal-harvest Go 后端 `//go:embed` 嵌入。

## 结构

```
dintal-harvest-app/
├── apps/web-pc/          # 认知中心 Vue 应用
├── packages/             # 8 个 @dintal/* 包（与 dintal-app 同构搬迁）
├── embed.go              # Go embed 骨架
└── assets/icons/         # 图标资源
```

## 开发

```bash
pnpm install
pnpm dev:web-pc
```

## 构建

```bash
pnpm build:prod:web-pc    # 产出 apps/web-pc/dist
```

## Go embed 接入

1. 构建前端：`pnpm build:prod:web-pc`
2. 将 `apps/web-pc/dist` 拷贝或软链到仓根 `dist/`
3. 后端 import 本仓 `harvestapp` 包，调用 `harvestapp.Handler()` 获得静态资源 handler
4. 前端使用 hash 路由，无需后端 catch-all fallback

## 代码质量

```bash
pnpm lint:fix
pnpm type-check
pnpm test
```

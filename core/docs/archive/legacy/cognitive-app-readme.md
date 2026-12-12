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

工程工作台入口：`http://127.0.0.1:5175/#/cognitive/factory`。
它把业务目标、材料、AI 原语候选、人工校正、质量检查和 staging 发布放在一条操作链上；工作区与草稿通过 Cognitive 后端的 `/api/workspace` 和 `/api/workspace/{id}/cognition` 持久化，发布通过 `/api/workspace/{id}/release` 生成带摘要和运行包绑定的 release manifest，运行观察优先读取 `/api/cognitive/drafting/tasks`。后端不可用时按工作区保存到浏览器本地草稿。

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

## 验证状态与已知 gap

**交付物（认知中心 web-pc）全绿：**

- `pnpm --filter @dintal/web-pc type-check` 通过（vue-tsc 无错误）
- `pnpm build:prod:web-pc` 产出 `apps/web-pc/dist/`（含 index.html + assets）
- 本地 FileServer 冒烟：`/` 与 JS entry 均 200，hash 路由子路由刷新不 404
- `pnpm lint:fix` 无需修复

**已知 gap（pre-existing 源仓债务，非本次抽离引入）：**

根仓 `pnpm type-check`（`pnpm -r --parallel type-check`）在 `packages/shared` 与 `packages/debug-panel` 报错，与源仓 `dintal-app` 完全一致：

- `packages/shared`：`native-tts`、`bluetooth-headset` 模块找不到（源仓 `plugins/native-tts`、移动端专用插件，本仓未搬 plugins/，且源仓同样报错）
- `packages/debug-panel`：`capacitor-plugin-safe-area` 找不到（源仓仅由 `apps/mobile` 声明并被 hoist，本仓已裁掉 mobile 故无 hoist）

这两类与认知中心无关，且修复需改动 `@dintal/*` 包源码（违反抽离红线"不改包内源码"）。认知中心交付物 web-pc 不依赖这些模块，不受影响。

**`pnpm test` 暂不可用（待补）：** 抽离裁剪根 `package.json` 时 `vitest` 被一并移除，根 `test` 脚本（`vitest`）当前为悬空命令。web-pc 本身无测试文件，故无实际影响；如需恢复 `pnpm test`，将 `vitest` 加回根 `devDependencies` 即可（源仓根有此依赖）。

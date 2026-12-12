# Dintal AI 图标资源设计指南

本指南面向 UI/UX 设计师,说明如何准备和提交 Dintal AI 应用的图标资源。

## 📋 快速概览

**设计师需提供 4 个 PNG 文件:**

| 文件名 | 尺寸要求 | 形状 | 用途 | 设计要点 |
|--------|----------|------|------|----------|
| **logo-icon.png** | ≥ 1024x1024 | 正方形 | 应用图标、Favicon、PWA | 简洁、识别度高、支持缩小至 16px |
| **logo-text.png** | ≥ 500px (任意边) | 矩形 | 品牌标识、营销材料 | 品牌全称或简称 |
| **logo-horizontal.png** | ≥ 500px (任意边) | 矩形 | Desktop 应用图标 | 横向布局,适合桌面窗口标题栏 |
| **logo-vertical.png** | ≥ 500px (任意边) | 矩形 | 启动屏 (Splash Screen) | 纵向布局,适合移动设备启动页 |

**所有文件必须:**
- ✅ PNG 格式 (支持透明度)
- ✅ 透明背景 (除非特殊设计需求)
- ✅ 高分辨率 (建议 2x-3x 设计尺寸)
- ✅ 颜色模式: RGB (非 CMYK)

---

## 🎨 详细设计规范

### 1. logo-icon.png (应用图标核心)

**尺寸要求:** 1024x1024 像素 (正方形)

**设计约束:**
- 内容必须在 **安全区域** (70% 中心区域,约 717x717px)
  - 原因: Android 会对图标应用圆形蒙版,外围 30% 可能被裁剪
- 避免细节过多 (图标会缩小至 16x16 显示)
- 边缘清晰,对比度高
- 背景透明 (或纯色设计)

**生成目标:**
- Desktop 系统托盘图标 (16x16, 32x32)
- Web Favicon (16x16, 32x32, 48x48)
- Web PWA 图标 (192x192, 512x512)
- iOS/Android 应用图标 (多种尺寸)

**设计示例:**
```
┌─────────────────────────┐
│   ░░░ 外围裁剪区 ░░░   │  ← 30% 边距
│  ┌─────────────────┐  │
│  │                 │  │
│  │   核心图标设计   │  │  ← 70% 安全区
│  │                 │  │
│  └─────────────────┘  │
│   ░░░ 外围裁剪区 ░░░   │
└─────────────────────────┘
```

---

### 2. logo-text.png (品牌文字标识)

**尺寸要求:** 最小边 ≥ 500px (可以是矩形,如 1500x500)

**设计约束:**
- 清晰的品牌名称文字
- 适合深色和浅色背景
- 推荐使用品牌标准字体
- 背景透明

**用途:**
- 营销材料
- 文档页眉/页脚
- 网站横幅

**注意事项:**
- 当前自动化脚本暂未使用此文件
- 保留用于未来扩展 (如生成营销资源)

---

### 3. logo-horizontal.png (横向组合标识)

**尺寸要求:** 最小边 ≥ 500px (推荐宽高比 3:1 或 4:1)

**设计约束:**
- 横向布局 (图标 + 文字 或 纯图标横向延展)
- 适合在窗口标题栏、任务栏显示
- 系统会自动转换为正方形 (添加透明边距)
- 背景透明

**生成目标:**
- macOS 应用图标 (.icns,支持 Retina)
- Windows 应用图标 (.ico,多尺寸)
- Linux 应用图标 (.png,多尺寸)

**转换示例:**
```
原始 (矩形):
┌──────────────────────────┐
│  [图标] Dintal AI       │
└──────────────────────────┘

转换后 (正方形,添加透明边距):
       ┌────────────────┐
       │                │
┌──────┼────────────────┼──────┐
│      │ [图标] Dintal │      │
└──────┼────────────────┼──────┘
       │                │
       └────────────────┘
```

---

### 4. logo-vertical.png (纵向组合标识)

**尺寸要求:** 最小边 ≥ 500px (推荐宽高比 1:2 或 1:3)

**设计约束:**
- 纵向布局 (图标在上,文字在下)
- 适合移动设备启动屏
- 系统会自动缩放至 30% 并居中显示
- 背景透明 (启动屏背景由系统生成)

**生成目标:**
- iOS/Android 启动屏 (浅色模式)
- iOS/Android 启动屏 (深色模式)

**启动屏效果:**
```
┌─────────────────┐
│                 │
│                 │
│   ┌─────────┐   │
│   │         │   │
│   │  Logo   │   │  ← 缩放至屏幕 30%
│   │         │   │
│   │  文字   │   │
│   └─────────┘   │
│                 │
│                 │
└─────────────────┘
```

**背景色:**
- 浅色模式: 白色 (#FFFFFF)
- 深色模式: 深灰色 (#1A1A1A)

---

## 📦 提交流程

### 1. 准备文件

将 4 个 PNG 文件放入 `assets/icons/` 目录:

```
de-client/
└── assets/
    └── icons/
        ├── logo-icon.png           # 1024x1024 正方形
        ├── logo-text.png           # ≥500px 矩形
        ├── logo-horizontal.png     # ≥500px 横向矩形
        └── logo-vertical.png       # ≥500px 纵向矩形
```

### 2. 验证文件

运行验证命令检查文件是否符合要求:

```bash
pnpm icons:all
```

**验证项目:**
- ✅ 文件是否存在
- ✅ 尺寸是否满足最低要求
- ✅ 格式是否为 PNG
- ✅ logo-icon 是否为正方形

如果验证失败,请根据错误提示修正文件。

### 3. 生成图标

验证通过后,系统会自动生成所有平台图标:

**生成文件清单:**

#### Desktop (apps/desktop/build/)
- `icon.icns` - macOS 应用图标
- `icon.ico` - Windows 应用图标
- `icon.png` - Linux 应用图标
- `icons/*.png` - Linux 多尺寸 (16-1024)
- `tray/icon.png, icon@2x.png` - 系统托盘 (浅色模式)
- `tray/icon-dark.png, icon-dark@2x.png` - 系统托盘 (深色模式)
- `dmg/background.png` - DMG 安装背景 (可选)

#### Mobile (apps/mobile/resources/)
- `icon-only.png` - iOS/Android 源图标 (1024x1024, Logo 占 70%)
- `icon-foreground.png` - Android 前景层
- `icon-background.png` - Android 背景层
- `splash.png` - 浅色启动屏 (2732x2732)
- `splash-dark.png` - 深色启动屏 (2732x2732)

#### Web (apps/web-pc/public/)
- `favicon.ico` - 浏览器标签图标 (16/32/48)
- `logo192.png, logo512.png` - PWA 图标 (浅色模式)
- `logo192-dark.png, logo512-dark.png` - PWA 图标 (深色模式)
- `apple-touch-icon.png` - iOS 添加到主屏幕 (180x180)
- `manifest.json` - PWA 配置文件

### 4. 提交代码

生成的图标会自动保存到各平台目录,需要提交到 Git:

```bash
git add assets/icons/*.png
git add apps/desktop/build/
git add apps/mobile/resources/
git add apps/web-pc/public/
git commit -m "chore: 更新应用图标资源"
```

---

## 🛠️ 可选: 自定义 DMG 背景图

如需自定义 macOS 安装器背景图,提供以下文件:

**文件:** `assets/dmg/background.png`
**推荐尺寸:** 540x380 像素
**用途:** macOS DMG 安装窗口背景

如果不提供,系统会跳过 DMG 背景图生成。

---

## ❓ 常见问题

### Q1: 为什么 logo-icon 必须是正方形?

A: 主流平台 (iOS/Android/macOS/Windows) 的应用图标都要求正方形。矩形图标会导致:
- iOS: 拉伸变形
- Android: 圆形裁剪后显示不全
- macOS: 圆角蒙版显示异常

### Q2: 为什么移动端图标只占 70%?

A: Android 会对图标应用圆形蒙版,如果 Logo 铺满 100%,边角会被裁剪。保留 30% 边距可确保:
- 圆形蒙版不会裁剪重要内容
- 符合 Google Material Design 规范
- 视觉上更协调

### Q3: 可以使用渐变背景吗?

A: 可以,但需注意:
- ✅ 推荐: 透明背景 + 纯色/渐变 Logo
- ⚠️ 慎用: 整体渐变背景 (可能与系统主题冲突)
- ❌ 避免: 白色/浅色背景 + 浅色 Logo (深色模式下不可见)

建议使用透明背景,系统会根据需要自动添加背景色。

### Q4: 深色模式图标如何生成?

A: 系统会自动处理:
- **系统托盘**: 自动转换为灰度并反色
- **Web PWA**: 深色背景 + 原始 Logo
- **移动启动屏**: 深灰色背景 (#1A1A1A)

无需提供单独的深色版本源文件。

### Q5: 可以更新已生成的图标吗?

A: 可以,重新提交源文件并运行 `pnpm icons:all` 即可覆盖更新。

### Q6: 生成失败如何排查?

A: 检查以下项目:
1. 文件名拼写是否正确 (区分大小写)
2. 文件格式是否为 PNG (非 JPG/SVG)
3. 图片尺寸是否满足最低要求
4. 文件是否损坏 (尝试用图片查看器打开)

查看详细错误信息:
```bash
pnpm icons:all
# 错误会显示具体失败原因
```

---

## 📚 相关资源

### 设计参考
- [iOS Human Interface Guidelines - App Icons](https://developer.apple.com/design/human-interface-guidelines/app-icons)
- [Android Material Design - Product Icons](https://m3.material.io/styles/icons/designing-icons)
- [macOS Icon Design](https://developer.apple.com/design/human-interface-guidelines/macos/icons-and-images/app-icon)

### 工具推荐
- **图标设计:** Figma, Sketch, Adobe Illustrator
- **格式转换:** ImageMagick, Photoshop
- **预览测试:** Icon Preview (macOS), Android Asset Studio

### 技术文档
- [Capacitor Assets 规范](https://github.com/ionic-team/capacitor-assets)
- [PWA Manifest Icons](https://web.dev/add-manifest/)
- [Electron Builder Icons](https://www.electron.build/icons)

---

## 📞 联系支持

如有设计或技术问题,请联系:

- **设计审查:** UI/UX Team
- **技术支持:** Frontend Team
- **紧急问题:** 项目 Issue Tracker

---

**最后更新:** 2025-12-02
**文档版本:** 1.0.0

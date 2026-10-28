# Tab Navigation Conventions
# 认知中心 Mock HTML — Tab 导航规范

> 适用范围：`architecture/40-task-packs/active/cognitive-center/*.html`
> 版本：1.0 · 2026-06-28

---

## 一、两类 Tab 的判断规则

| 类型 | 用途 | 判断标准 |
|------|------|----------|
| **A 型 — 跨页导航** | 同一功能区的不同页面 | 每个 tab 对应独立 URL（单独 `.html` 文件） |
| **B 型 — 页内切换** | 同一页面的不同视图/内容块 | 所有 tab 内容在同一 HTML 文件内 |

**核心判断句：** "这两个 tab 点进去，浏览器地址栏会不会变？"——会变 → A 型；不变 → B 型。

---

## 二、A 型规范（跨页导航）

### 适用场景

- 业务版图五页（对象 / 关系 / 逻辑 / 行动 / 业务场景）
- 知识治理四中心（知识中心 / 规则中心 / 经验中心 / 冲突中心）
- 未来可能扩展：数据供给子域切换

### HTML 结构

```html
<nav class="ont-tabs">
  <a class="ont-tab active" href="this-page.html">当前页</a>
  <a class="ont-tab" href="sibling-page.html">兄弟页</a>
  <a class="ont-tab" href="external.html">外链页 ↗</a>
</nav>
```

规则：
- 元素类型：`<a>`，不是 `<button>` 或 `<span>`
- `active` 类由当前页自己的 HTML 硬编码，不需要 JS
- 外部跳转（脱离当前功能区的页面）在 label 末尾加 ` ↗`
- 外链卡片同时加 `onclick="location.href='...'"`，视觉上加 `style="cursor:pointer"`

### 在页面中的位置

```
<main>
  <nav class="ont-tabs">…</nav>        ← Tab 条 在最前，紧接 <main> 开始
  <section class="page-head">…</section>  ← 页面标题/描述 在 tab 之后
  …内容…
</main>
```

A 型 tab 是"章节选择器"，放在 page-head **前**，代表的是当前处于哪个章节。

### CSS（已统一，不重复定义）

```css
.ont-tabs{display:flex;gap:0;border-bottom:2px solid #334155;margin-bottom:20px}
.ont-tab{padding:9px 18px;font-size:13px;font-weight:700;color:#94a3b8;
         text-decoration:none;border-bottom:2px solid transparent;
         margin-bottom:-2px;transition:.12s;white-space:nowrap}
.ont-tab:hover{color:#60a5fa}
.ont-tab.active{color:#60a5fa;border-bottom-color:#60a5fa}
```

---

## 三、B 型规范（页内切换）

### 适用场景

- 术语库：总览 / 词条 / 同义词 / 字典 / 分类
- 冲突中心：待裁决 / 写入队列 / OKF 模板
- 实体工作台：状态 / 认知 / 关联 / 逻辑 / 行动 / 来历

### HTML 结构

```html
<!-- Tab 条 -->
<div class="tab-bar">
  <button class="tab active" data-k="overview" onclick="switchTab('overview')">总览</button>
  <button class="tab" data-k="term" onclick="switchTab('term')">词条</button>
  <button class="tab" data-k="dict" onclick="switchTab('dict')">字典</button>
</div>

<!-- 内容面板 -->
<div class="tab-pane active" id="pane-overview">…</div>
<div class="tab-pane" id="pane-term">…</div>
<div class="tab-pane" id="pane-dict">…</div>
```

规则：
- 元素类型：`<button>`，不是 `<span>` 或 `<a>`
- 每个按钮必须有 `data-k` 属性，值等于目标 pane 的后缀
- pane ID 格式固定：`pane-{key}`
- 默认激活的 tab 和 pane 均在 HTML 中硬编码 `active` 类

### 在页面中的位置

```
<main>
  <div class="page-title">…</div>      ← 页面标题 在 tab 之前
  <div class="tab-bar">…</div>         ← Tab 条 在页面标题之后
  <div class="tab-pane" …>…</div>      ← 内容面板
</main>
```

B 型 tab 是"视图切换器"，放在 page-title **后**，是对页面内容的子分类。

### 标准 CSS

```css
.tab-bar{display:flex;gap:0;border-bottom:2px solid var(--line);margin-bottom:20px}
.tab{padding:9px 18px;font-size:13px;font-weight:700;color:var(--muted);
     background:none;border:none;border-bottom:2px solid transparent;
     margin-bottom:-2px;transition:.12s;white-space:nowrap;cursor:pointer;
     font-family:inherit}
.tab:hover{color:var(--graph)}
.tab.active{color:var(--graph);border-bottom-color:var(--graph)}
.tab-pane{display:none}.tab-pane.active{display:block}
```

### 标准 JS（单参数，不传 `el`）

```js
function switchTab(key) {
  document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
  var t = document.querySelector('.tab[data-k="' + key + '"]');
  if (t) t.classList.add('active');
  document.querySelectorAll('.tab-pane').forEach(p => p.classList.remove('active'));
  var pane = document.getElementById('pane-' + key);
  if (pane) pane.classList.add('active');
}
```

禁止用双参数 `switchTab(id, el)` 形式——调用方需要传 `this`，容易在内联 onclick 里引发转义问题。

---

## 四、Tab 条内的操作按钮

有些 tab 的当前激活项需要一个"新建"或"导入"按钮。按钮放在 **pane-head** 内，不放在 tab 条内。

```html
<div class="tab-pane active" id="pane-term">
  <div class="pane-head">
    <div style="flex:1;min-width:0">
      <h2>词条</h2>
      <p>…描述…</p>
    </div>
    <div class="head-actions" style="flex-shrink:0">
      <button class="btn" onclick="openNewTerm()">新建词条</button>
    </div>
  </div>
  …内容…
</div>
```

**禁止** 把"新建"按钮放进 `.tab-bar` 里——tab 条只放切换按钮。

---

## 五、嵌套 Sub-Tab

页面内有二级 tab 时，class 名必须区分，避免 `querySelectorAll('.tab')` 误选。

```html
<!-- 外层 B 型 tab -->
<div class="tab-bar">
  <button class="tab active" data-k="x">…</button>
</div>

<!-- 内层 sub-tab（字段同义词 / 表同义词 类场景）-->
<div class="sub-tab-bar">
  <button class="sub-tab active" data-k="sub-a" onclick="switchSubTab('sub-a')">…</button>
</div>
<div class="sub-pane active" id="sub-pane-sub-a">…</div>
```

`switchSubTab` 只操作 `.sub-tab` 和 `.sub-pane`，不影响外层。

---

## 六、统一对照表（现有页面状态）

| 页面 | 类型 | 当前实现 | 是否符合规范 |
|------|------|----------|------------|
| business-map-*.html | A | `<a class="ont-tab">` | ✓ |
| knowledge-governance.html | A | `<a class="ont-tab">` + 外链 ↗ | ✓ |
| glossary.html | B | `<button class="tab" data-k>` + `switchTab(key)` | ✓ |
| conflict-center.html | B | `<button class="tab-btn">` + `switchTab(key)` | 基本符合，class 名需统一为 `tab` |
| entity-workbench.html | B | `<span class="tab">` + `switchTab(key)` | 元素类型需从 `<span>` 改为 `<button>` |
| metadata-governance.html | B | `<span>` + `switchTab(id, el)` 双参数 | 需改为 `<button>` + 单参数 switchTab |

---

## 七、红线

1. A 型 tab **只用 `<a>`**；B 型 tab **只用 `<button>`**；禁止用 `<span>` 或 `<div>`。
2. B 型 `switchTab` **只接受一个参数** key；禁止双参数传 `el`/`this`。
3. Tab 条内**不放操作按钮**（新建/导入/刷新）；操作按钮统一放 pane-head 的 `head-actions`。
4. 嵌套 sub-tab 必须用独立 class 名，不与外层 `.tab` 混用同一 class。
5. A 型 active 状态**由 HTML 硬编码**，不用 JS 计算。
6. B 型 pane ID 格式固定为 `pane-{key}`，与 `data-k` 严格对应。

# Sayari 页面存档

**抓取时间**：2026-12-13（用户本地时区）　**方式**：`curl` 直取公开页面，带桌面 UA，未登录、未执行 JS　**证据等级**：C（页面原件）

保留原件的目的：报告里引用的每一句话，都能在本地翻回原文核对，不依赖链接是否失效。

## 文件清单

| 文件 | URL | HTTP | 页面标题 | 正文 | SHA-256（前 12） |
|---|---|---|---|---|---|
| `home.html` | https://sayari.com/ | 200 | Sovereign AI for Risk Intelligence \| Sayari | 8968 字符 | `d7fc13414a28` |
| `foundation-world-model.html` | https://sayari.com/foundation/world-model | 200 | World Model - Sayari | 8080 字符 | `ee32ea3788df` |
| `foundation-ontology.html` | https://sayari.com/foundation/ontology | 200 | AI Judgment for Supply Risk and Compliance \| Sayari | 5085 字符 | `bb7e6a492c2f` |
| `foundation-superconductor.html` | https://sayari.com/foundation/superconductor | 200 | Superconductor - Sayari | 6535 字符 | `4ef780c9465e` |
| `platform-graph.html` | https://sayari.com/platform/graph | 200 | Sayari Graph - Sayari | 4440 字符 | `627f5ac0c4a4` |
| `platform-signal.html` | https://sayari.com/platform/signal | 200 | Sayari Signal - Sayari | 4796 字符 | `242bebdbe768` |
| `products.html` | https://sayari.com/products/ | 200 | AI Tool for Risk Intelligence & Economic Security \| Sayari | 5246 字符 | `d4960047c34a` |

`正文/` 下是去掉标签后的同名 `.txt`，便于全文检索与摘句；`.html` 是原件，供样式与结构核对（含导航、类名、区块顺序）。

## 另存的两类素材

[插图索引](插图索引.csv)保留每个原始文件名和页序。相同图片只存一份，以表内相对路径为准。

| 路径 | 内容 | 来路 |
|---|---|---|
| `sayari-graph-user-guide-2020.pdf` | *Sayari Graph User Guide*（16 页，2020-02 制，6.0 MB） | 官方文档 CDN：`d3bql97l1ytoxn.cloudfront.net/app_resources/298174/documentation/878305_en.pdf` |
| `../screenshots/pdfimg/` | 从该 PDF 拆出的原始图（含 1020×1006 的 Graph 关系图） | `pdfimages -png` |
| `../screenshots/learn/` | 官方教程站 learn.sayari.com 的截图原图（15 张，1600–2708 px） | Wayback Machine 取 2020–2021 快照原图 |
| `home.html` … `products.html` | 7 个营销页原件 | 见上表 |

> 教程站 `learn.sayari.com` 现为 Notion 托管、原始 HTML 无正文（直接抓只得空壳），故改走 Wayback 存档；其 WordPress 时代（2020–2021）的 `Screen-Shot-*.png` 是真实后台界面，已从中挑 5 张进 `data/evidence/sayari/screenshots/app/`。
> `learn.sayari.com` 直接访问对本机返回 403，YouTube 1080p 下载返回 403（PO Token 限制），两项均已记录，未绕过。

## 抓取时观察到的两点

1. **同名区块，内容会变**。首页 `st_comparison`（See the Difference）当前文案是"Malta 注册、OFAC/EU/UN 无命中"对应的 `Generic AI / High Confidence` 对 `Sayari AI / Calibrated Uncertainty`；而用户提供的对照图是同一对照的**另一版本**（Delaware、`confidence: 0.91`、`ontology.evaluate` 代码式输出、`verdict: ESCALATE`）。两者结构同、载体不同，引用时须注明版本。
2. **`/platform/guide`、`/platform/pilot` 未单独抓取**：此前的页面渲染与 Superconductor 页相近，本次未重复存档，若后续做 TPRM 作业流对比需单独补抓。

## 复抓方式

```bash
cd data/evidence/sayari/pages
curl -sSL -A "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/120 Safari/537.36" \
  -o foundation-ontology.html https://sayari.com/foundation/ontology
```

复抓后请同步更新上表的 SHA-256 与日期；若正文变化，正文引句需回到报告里复核。
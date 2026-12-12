# architecture/ — 架构工作台

> Workspace 级架构设计与编码契约的**源头**。按生命周期分层：原则 → 架构 → 契约 → 评审索引 → 研究 → 样例。
>
> 定位区分（不要混）：
> - `architecture/`（本目录）管 **"应该是什么"**：原则、架构正文、可执行契约。
> - `arch-review/` 管 **"方案是否成立"**：架构评审档案（runner 产出，平级保留，不并入）。
> - `code-reviews/` 管 **"实现得怎么样"**：代码评审档案（平级保留，不并入）。
> - `articles/` 管 **文章沉淀**：哲学、随笔、对外文章。

## 阅读顺序

1. 本 README（总入口）
2. `10-principles/` — 先建立稳定原则（事实/事理边界、可追溯、属性边界等）
3. `20-architecture/dintal-harvest-architecture.md` — 架构总纲，索引 `sections/` 各模块
4. `30-model-packs/` — 可执行契约（落到具体行业本体包）
5. 需要时再查 `40-reviews/`（评审索引）、`50-research/`（研究）、`60-samples/`（样例）

## 目标结构

```
architecture/
  README.md            总入口：阅读顺序 + 目标结构 + 文件归属表 + 评审指引
  00-index/            路线图、术语表（内容少时并入本 README）
  10-principles/       稳定原则：principles.md + principle-*.md
  20-architecture/     架构正文（harvest + ontology + 认知中心）
      dintal-harvest-architecture.md   架构总纲
      sections/                        模块文档（与总纲捆绑，整体移动）
      ontology/                        Layer0 知识平台正文
  30-model-packs/      可执行契约：sales-car-v0.1、企业流程包
  40-reviews/          仅索引页，指向平级 arch-review/，不存档案
  50-research/         竞品、future insights、外部材料
  60-samples/          样例数据、测试用例、demo 素材、书单
  archive/             已归档/被取代的旧文档
```

## 相关评审档案（引用，不合并）

- 架构评审档案在 **`../arch-reviews/`**。注：磁盘原有单数 `arch-review/`（装 4 个认知工作台评审），与 AGENTS.md / CLAUDE.md / runner skill 一致约定的复数 `arch-reviews/` 不符，已改名为复数对齐。
- 代码评审档案在 **`../code-reviews/`**。
- **回写原则**：评审若得出"某条原则/契约要改"的结论，必须回写进 `architecture/` 的对应文档，不要只留在评审报告里。`40-reviews/README.md` 只做指向这些档案的索引。

## 文件归属表

下表是第二步搬迁的依据。**"捆绑" = 必须与同组文件整体移动，否则相对路径引用断裂。**

| 当前路径（arch/ 下） | 目标位置 | 捆绑 | 备注 |
|---|---|---|---|
| `principles.md` | `10-principles/` | | 原则总纲 |
| `principle-fact-vs-reasoning.md` | `10-principles/` | | |
| `principle-model-traceability.md` | `10-principles/` | | |
| `principle-property-boundary.md` | `10-principles/` | | |
| `principle-task-element-check.md` | `10-principles/` | | |
| `principle-knowledge-learning-flywheel.md` | `10-principles/` | | |
| `dintal-harvest-architecture.md` | `20-architecture/` | **A** | 总纲，相对路径引用 sections/（22 处） |
| `sections/`（全目录，含 A5-元模接缝.md） | `20-architecture/sections/` | **A** | 必须与总纲同批移动 |
| `dintal-ontology.md` | `20-architecture/others/` | | Layer0 正文，2227 行 |
| `ontology-runtime-position.md` | `20-architecture/others/` | | 本体运行时定位 |
| `dintal-harvest-fc.md` | `20-architecture/` | | 功能完备度，frontmatter parent=总纲 |
| `dintal-harvest-improvements-plan.md` | `20-architecture/` | | 三项架构改进实施方案 |
| `model-packs/sales-car-v0.1/` | `30-model-packs/` | | 可执行契约 |
| `model-packs/enterprise-ba-process-knowledge-v0.1/` | `30-model-packs/` | | 可执行契约 |
| `dintal-ontology-review.md` | `../arch-reviews/` | | 评审正文，迁出至评审档案区；40 层仅留索引 |
| `property-boundary-review/` | `../arch-reviews/` | | 评审档案，迁出；40 层仅留索引 |
| `competitor/` | `50-research/` | | 竞品分析 |
| `future_insights/` | `50-research/` | | 未来洞察 |
| `dintal-harvest-architecture_future_insights.md`（顶层副本） | 删除 | | 与 `future_insights/` 内同名文件**完全重复**（diff 确认） |
| `dintal-harvest-ontology-philosophy.md` | `../articles/` | | 哲学随笔 |
| `dintal-harvest-philosophy-article.md` | `../articles/` | | 文章 |
| `dintal-ontology-ai-native-essay.md` | `../articles/` | | 随笔 |
| `dintal-ontology-ai-native-reflection.md` | `../articles/` | | 随笔，1309 行 |
| `ontology-soul-questions.md` | `20-architecture/others/` | | 待定期审视的疑惑文章 |
| `sample-dataset/` | `60-samples/` | | 样例数据 |
| `testcase/` | `60-samples/` | | 测试用例 |
| `demo-review/` | `60-samples/` | | demo 截图素材 |
| `books/` | `60-samples/` | | 书单（auto-record 写入目标，迁移后需更新 memory 路径） |
| `01-system-context.md` | `archive/` | | 概览已标"已归档" |
| `04-data-architecture.md` | `archive/` | | 概览已标"已归档" |

## 落地纪律

- **两步走**：第一步只建本 README + 目录骨架（已完成，零移动）；第二步审过本表后分批 `mv`，每批搬完即改引用、跑链接检查。
- **非 git 仓**：`mv` 无回退网，分批小步，先搬无引用的叶子目录，最后搬捆绑组 A。
- **外部引用必须同步改**：`CLAUDE.md`（5 处 arch/ 路径）、`AGENTS.md`。子项目（dintal-km 等）里的 "arch/" 是其自身相对路径，与本次无关，不要动。

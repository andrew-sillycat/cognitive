# 60-reviews/ — 评审索引（只指向，不存档案）

> 本层**只做索引**。评审档案本体平级保留在 `architecture/` 之外，不并入本目录。

## 定位区分

- `architecture/`（本工作台）管 **"应该是什么"**：原则、架构正文、接口契约、任务规格、可执行模型包。
- `../../arch-reviews/` 管 **"方案是否成立"**：架构评审档案（runner 产出，平级保留）。
- `../../code-reviews/` 管 **"实现得怎么样"**：代码评审档案（平级保留）。

## 架构评审档案 → `../../arch-reviews/`

| 档案 | 主题 |
|---|---|
| `12-cognitive-workbench-*.md` | 认知工作台（业务版图）多模型评审：opus / gemini-3.1-pro / gpt-5.5 |
| `dintal-ontology-review.md` | 本体（Layer0）评审正文 |
| `property-boundary-review/` | 属性边界评审档案 |

## 代码评审档案 → `../../code-reviews/`

代码实现评审与审计报告。按 `{YYYY-MM-DD}-{topic}/` 或具名 Markdown 归档。

## 回写原则（重要）

评审若得出"某条原则 / 契约要改"的结论，**必须回写**进 `architecture/` 的对应文档（`10-principles/`、`20-architecture/`、`30-interface/`、`40-task-packs/`、`50-model-packs/`），不要只留在评审报告里。本索引页只负责指向档案，不承载结论。

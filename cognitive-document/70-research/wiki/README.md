# Dintal Research LLM Wiki

这个目录是基于 `architecture/70-research/*.md` 生成的 LLM Wiki 索引层。

它不是传统文档站，而是给 LLM/RAG 使用的结构化知识索引。

## 文件

| 文件 | 说明 |
|------|------|
| `build_wiki.py` | 构建脚本，只依赖 Python 标准库 |
| `manifest.json` | Wiki 元信息和统计 |
| `documents.jsonl` | 文档级索引：标题、日期、主题、用途、标签 |
| `chunks.jsonl` | heading 级文本块索引，带 chunk_id 和 citation |
| `concepts.jsonl` | 概念索引，适合程序读取 |
| `concepts.md` | 概念索引，适合人读 |
| `timeline.md` | 按日期整理的思考演进时间线 |
| `categories.md` | 逻辑分类索引，按 documents.jsonl.tags 聚合 |
| `graph_edges.jsonl` | 概念关系边 |

## 分类原则

物理目录保持扁平，逻辑分类放在索引里：

- `documents.jsonl.tags`：每篇文档的分类标签
- `categories.md`：按分类浏览文档
- `concepts.md`：按概念浏览文档
- `timeline.md`：按时间线浏览文档
- `graph_edges.jsonl`：按概念关系浏览

当前分类：

| tag | 说明 |
|-----|------|
| `product-philosophy` | 产品哲学 / 护城河 |
| `ontology-metamodel` | 元模型 / 本体 / DSL |
| `ai-workbench` | AI 工作台 / FDE |
| `model-pack` | 行业包 / 市场 / 版本 |
| `data-architecture` | 数据形态 / 存储 / RAG |
| `capability-runtime` | 能力运行时 / LogicDef / ActionDef |
| `application-view` | 日抛应用 / 应用视图 |
| `competitor-analysis` | 竞品分析 / 外部参照 |
| `business-scenario` | 业务场景 / 样本验证 |

## 构建

```bash
python3 architecture/70-research/wiki/build_wiki.py
```

不需要安装任何依赖。

## 当前规模

查看 `manifest.json`：

```bash
cat architecture/70-research/wiki/manifest.json
```

## 后续可选增强

第一版不需要额外安装东西。后续如果要做语义检索，可以再加：

- `sentence-transformers`：本地 embedding
- `pgvector`：PostgreSQL 向量检索
- `chromadb`：本地向量库
- `llama-index` 或 `langchain`：更完整的 RAG pipeline

建议下一步先不要引入框架，先用 `documents.jsonl.tags`、`categories.md`、`chunks.jsonl` 和简单关键词检索验证问题质量。

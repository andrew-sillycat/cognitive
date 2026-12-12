#!/usr/bin/env python3
from __future__ import annotations

import hashlib
import json
import re
from collections import Counter, defaultdict
from dataclasses import dataclass
from pathlib import Path
from typing import Iterable

ROOT = Path(__file__).resolve().parents[1]
WIKI = ROOT / "wiki"

STOPWORDS = {
    "Dintal", "Harvest", "AI", "LLM", "RAG", "DSL", "FDE",
    "Phase", "TODO", "Draft", "README", "Future", "Insights",
}

CONCEPT_ALIASES = {
    "行业包": ["Model Pack", "模型包", "认知资产包", "语义中间层"],
    "AI 工作台": ["AI Studio", "AI FDE", "知识工坊", "FDE 工作台"],
    "认知对话": ["Cognitive Chat"],
    "元模型": ["Meta Model", "EntityTypeDef", "RelationDef", "LogicDef", "ActionDef", "CapabilityDef"],
    "知识图谱": ["Graph", "Graph Projection", "Memgraph"],
    "本体": ["Ontology", "OntologyModel"],
    "事理": ["LogicDef", "规则", "Logic"],
    "能力": ["Capability", "CapabilityDef", "业务能力"],
    "证据": ["Evidence", "Provenance", "FactProvenance"],
    "数据形态": ["Raw", "Managed State", "Semantic Registry", "View"],
    "护城河": ["Moat", "护城湖", "认知资产飞轮"],
    "日抛应用": ["Disposable App", "Application Workspace"],
    "Context Lake": ["上下文湖", "Context Graph"],
    "Palantir": ["Foundry", "AIP", "AI FDE"],
}

RELATION_PATTERNS = [
    ("AI 工作台", "PRODUCES", "行业包"),
    ("行业包", "DRIVES", "认知世界"),
    ("行业包", "DEPLOYS_TO", "知识图谱"),
    ("元模型", "DEFINES", "行业包"),
    ("本体", "CONTAINS", "事理"),
    ("事理", "TRIGGERS", "能力"),
    ("证据", "SUPPORTS", "事理"),
    ("数据形态", "GOVERNS", "RAG"),
    ("Palantir", "INSPIRES", "AI 工作台"),
    ("Context Lake", "INSPIRES", "数据形态"),
]

@dataclass
class Document:
    doc_id: str
    path: Path
    title: str
    date: str
    theme: str
    purpose: str
    summary: str
    tags: list[str]
    content: str


def slug_from_path(path: Path) -> str:
    return path.stem


def parse_meta(content: str, fallback_date: str) -> tuple[str, str, str, str]:
    lines = content.splitlines()
    title = next((line[2:].strip() for line in lines if line.startswith("# ")), "Untitled")
    date = fallback_date
    theme = ""
    purpose = ""
    for line in lines[:30]:
        line = line.strip()
        if line.startswith("> 日期："):
            date = line.removeprefix("> 日期：").strip().rstrip("  ")
        elif line.startswith("> 洞察时间："):
            date = line.removeprefix("> 洞察时间：").strip().rstrip("  ")
        elif line.startswith("> 主题："):
            theme = line.removeprefix("> 主题：").strip().rstrip("  ")
        elif line.startswith("> 用途："):
            purpose = line.removeprefix("> 用途：").strip().rstrip("  ")
    return title, date, theme, purpose


def infer_date_from_filename(path: Path) -> str:
    match = re.match(r"(20\d{2}-\d{2}-\d{2})-", path.name)
    if match:
        return match.group(1)
    return "unknown"


CATEGORY_DEFS = {
    "product-philosophy": {
        "label": "产品哲学 / 护城河",
        "keywords": ["产品哲学", "护城河", "护城湖", "moat", "飞轮", "三生万物", "道生一"],
    },
    "ontology-metamodel": {
        "label": "元模型 / 本体 / DSL",
        "keywords": ["元模型", "本体", "ontology", "OntologyModel", "EntityTypeDef", "RelationDef", "LogicDef", "DSL"],
    },
    "ai-workbench": {
        "label": "AI 工作台 / FDE",
        "keywords": ["AI 工作台", "AI FDE", "FDE", "ModelingSession", "ChangeProposal", "知识建模"],
    },
    "model-pack": {
        "label": "行业包 / 市场 / 版本",
        "keywords": ["行业包", "model pack", "模型包", "行业包市场", "package.yaml", "Git 仓库"],
    },
    "data-architecture": {
        "label": "数据形态 / 存储 / RAG",
        "keywords": ["数据形态", "Raw", "Managed State", "Semantic Registry", "View", "RAG", "向量", "embedding", "存储"],
    },
    "capability-runtime": {
        "label": "能力运行时 / LogicDef / ActionDef",
        "keywords": ["能力运行时", "Capability Runtime", "CapabilityDef", "ActionDef", "LogicDef", "RuleTrace", "事理"],
    },
    "application-view": {
        "label": "日抛应用 / 应用视图",
        "keywords": ["日抛", "应用视图", "Application", "Disposable", "驾驶舱", "工作面", "View"],
    },
    "competitor-analysis": {
        "label": "竞品分析 / 外部参照",
        "keywords": ["Palantir", "Foundry", "AIP", "Context Lake", "OntoFlow", "AbutionGraph", "Tacnode"],
    },
    "business-scenario": {
        "label": "业务场景 / 样本验证",
        "keywords": ["福田拟办", "督查", "公文", "Supervision", "反馈", "职责清单", "RoutingRule"],
    },
}


def infer_tags(text: str, title: str) -> list[str]:
    tags = set()
    lower = text.lower()
    corpus = title + "\n" + text
    for tag, meta in CATEGORY_DEFS.items():
        if any(key.lower() in lower or key in corpus for key in meta["keywords"]):
            tags.add(tag)
    return sorted(tags)


def summarize(content: str) -> str:
    lines = [line.strip() for line in content.splitlines()]
    for line in lines:
        if line and not line.startswith("#") and not line.startswith(">") and not line.startswith("---"):
            return line[:240]
    return ""


def load_documents() -> list[Document]:
    docs = []
    for path in sorted(ROOT.glob("*.md")):
        if path.name == "README.md":
            continue
        content = path.read_text(encoding="utf-8", errors="ignore")
        fallback_date = infer_date_from_filename(path)
        title, date, theme, purpose = parse_meta(content, fallback_date)
        docs.append(Document(
            doc_id=slug_from_path(path),
            path=path,
            title=title,
            date=date,
            theme=theme,
            purpose=purpose,
            summary=summarize(content),
            tags=infer_tags(content, title),
            content=content,
        ))
    return docs


def section_chunks(doc: Document) -> list[dict]:
    lines = doc.content.splitlines()
    sections = []
    current_heading = doc.title
    current_level = 1
    start_line = 1
    buf = []

    def flush(end_line: int):
        nonlocal buf, current_heading, start_line, current_level
        text = "\n".join(buf).strip()
        if not text:
            buf = []
            return
        chunk_id = f"{doc.doc_id}#L{start_line}"
        sections.append({
            "chunk_id": chunk_id,
            "doc_id": doc.doc_id,
            "date": doc.date,
            "title": doc.title,
            "heading": current_heading,
            "level": current_level,
            "start_line": start_line,
            "end_line": end_line,
            "text": text,
            "concepts": detect_concepts(text + "\n" + current_heading),
            "citation": f"{doc.path.relative_to(ROOT)}:{start_line}-{end_line}",
        })
        buf = []

    for i, line in enumerate(lines, start=1):
        m = re.match(r"^(#{2,4})\s+(.+)$", line)
        if m:
            flush(i - 1)
            current_level = len(m.group(1))
            current_heading = m.group(2).strip()
            start_line = i
            buf = [line]
        else:
            if not buf:
                start_line = i
            buf.append(line)
    flush(len(lines))

    for idx, chunk in enumerate(sections):
        chunk["prev"] = sections[idx - 1]["chunk_id"] if idx > 0 else None
        chunk["next"] = sections[idx + 1]["chunk_id"] if idx < len(sections) - 1 else None
        chunk["hash"] = hashlib.sha256(chunk["text"].encode("utf-8")).hexdigest()[:16]
    return sections


def detect_concepts(text: str) -> list[str]:
    found = set()
    for concept, aliases in CONCEPT_ALIASES.items():
        if concept in text or any(alias in text for alias in aliases):
            found.add(concept)
    return sorted(found)


def write_jsonl(path: Path, rows: Iterable[dict]) -> None:
    with path.open("w", encoding="utf-8") as f:
        for row in rows:
            f.write(json.dumps(row, ensure_ascii=False, sort_keys=True) + "\n")


def build_concepts(docs: list[Document], chunks: list[dict]) -> list[dict]:
    docs_by_concept = defaultdict(set)
    chunks_by_concept = defaultdict(list)
    for chunk in chunks:
        for concept in chunk["concepts"]:
            docs_by_concept[concept].add(chunk["doc_id"])
            chunks_by_concept[concept].append(chunk["chunk_id"])
    concepts = []
    for concept, aliases in sorted(CONCEPT_ALIASES.items()):
        concepts.append({
            "concept_id": re.sub(r"[^a-zA-Z0-9一-鿿]+", "_", concept).strip("_").lower(),
            "name": concept,
            "aliases": aliases,
            "doc_count": len(docs_by_concept[concept]),
            "related_docs": sorted(docs_by_concept[concept]),
            "related_chunks": chunks_by_concept[concept][:20],
        })
    return concepts


def build_timeline(docs: list[Document]) -> str:
    by_date = defaultdict(list)
    for doc in docs:
        by_date[doc.date].append(doc)
    lines = ["# LLM Wiki 时间线", "", "按文档日期整理 Dintal 近期思考演进。", ""]
    for date in sorted(by_date):
        lines.append(f"## {date}")
        lines.append("")
        for doc in sorted(by_date[date], key=lambda d: d.title):
            tags = ", ".join(doc.tags)
            lines.append(f"- [{doc.title}](../{doc.path.name})")
            if doc.theme:
                lines.append(f"  - 主题：{doc.theme}")
            if doc.summary:
                lines.append(f"  - 摘要：{doc.summary}")
            if tags:
                lines.append(f"  - 标签：{tags}")
        lines.append("")
    return "\n".join(lines)



def build_categories_md(docs: list[Document]) -> str:
    by_tag = defaultdict(list)
    for doc in docs:
        for tag in doc.tags:
            by_tag[tag].append(doc)
    uncategorized = [doc for doc in docs if not doc.tags]
    lines = ["# LLM Wiki 分类索引", "", "物理目录保持扁平，逻辑分类由本文件和 `documents.jsonl.tags` 承载。", ""]
    for tag, meta in CATEGORY_DEFS.items():
        docs_for_tag = sorted(by_tag.get(tag, []), key=lambda d: (d.date, d.title))
        lines.append(f"## {meta['label']} (`{tag}`)")
        lines.append("")
        lines.append(f"- 关键词：{', '.join(meta['keywords'])}")
        lines.append(f"- 文档数：{len(docs_for_tag)}")
        if docs_for_tag:
            lines.append("- 文档：")
            for doc in docs_for_tag:
                lines.append(f"  - {doc.date} · [{doc.title}](../{doc.path.name})")
                if doc.theme:
                    lines.append(f"    - {doc.theme}")
        lines.append("")
    if uncategorized:
        lines.append("## 未分类")
        lines.append("")
        for doc in uncategorized:
            lines.append(f"- {doc.date} · [{doc.title}](../{doc.path.name})")
        lines.append("")
    return "\n".join(lines)


def build_concepts_md(concepts: list[dict]) -> str:
    lines = ["# LLM Wiki 概念索引", "", "从 70-research 文档自动生成的概念索引。", ""]
    for c in concepts:
        lines.append(f"## {c['name']}")
        lines.append("")
        lines.append(f"- 别名：{', '.join(c['aliases']) if c['aliases'] else '—'}")
        lines.append(f"- 相关文档数：{c['doc_count']}")
        if c["related_docs"]:
            lines.append("- 相关文档：")
            for doc_id in c["related_docs"][:10]:
                lines.append(f"  - `{doc_id}`")
        lines.append("")
    return "\n".join(lines)


def build_edges(chunks: list[dict]) -> list[dict]:
    edges = []
    chunk_text = "\n".join(chunk["text"] for chunk in chunks)
    for source, relation, target in RELATION_PATTERNS:
        if source in chunk_text and target in chunk_text:
            evidence = next((c for c in chunks if source in c["text"] and target in c["text"]), None)
            edges.append({
                "source": source,
                "relation": relation,
                "target": target,
                "evidence_chunk": evidence["chunk_id"] if evidence else None,
                "citation": evidence["citation"] if evidence else None,
            })
    return edges


def main() -> None:
    WIKI.mkdir(exist_ok=True)
    docs = load_documents()
    chunks = []
    for doc in docs:
        chunks.extend(section_chunks(doc))

    write_jsonl(WIKI / "documents.jsonl", [{
        "doc_id": doc.doc_id,
        "title": doc.title,
        "date": doc.date,
        "path": str(doc.path.relative_to(ROOT)),
        "theme": doc.theme,
        "purpose": doc.purpose,
        "summary": doc.summary,
        "tags": doc.tags,
    } for doc in docs])
    write_jsonl(WIKI / "chunks.jsonl", chunks)

    concepts = build_concepts(docs, chunks)
    write_jsonl(WIKI / "concepts.jsonl", concepts)
    (WIKI / "concepts.md").write_text(build_concepts_md(concepts), encoding="utf-8")

    edges = build_edges(chunks)
    write_jsonl(WIKI / "graph_edges.jsonl", edges)

    (WIKI / "timeline.md").write_text(build_timeline(docs), encoding="utf-8")
    (WIKI / "categories.md").write_text(build_categories_md(docs), encoding="utf-8")

    manifest = {
        "name": "Dintal Research LLM Wiki",
        "source_root": str(ROOT),
        "doc_count": len(docs),
        "chunk_count": len(chunks),
        "concept_count": len(concepts),
        "edge_count": len(edges),
        "outputs": [
            "documents.jsonl",
            "chunks.jsonl",
            "concepts.jsonl",
            "concepts.md",
            "timeline.md",
            "categories.md",
            "graph_edges.jsonl",
        ],
        "note": "Generated with Python stdlib only. Embeddings can be added later.",
    }
    (WIKI / "manifest.json").write_text(json.dumps(manifest, ensure_ascii=False, indent=2, sort_keys=True), encoding="utf-8")
    print(json.dumps(manifest, ensure_ascii=False, indent=2, sort_keys=True))


if __name__ == "__main__":
    main()

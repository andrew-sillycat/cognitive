# Semantic Layer Context Map

> Status: governed
> Module: Dintal Semantic Layer
> Canonical interface directory: `architecture/30-interface/semantic-layer/`

## Purpose

Dintal Semantic Layer 是本体语义层。它不拥有底层存储，也不直接拥有 RAGFlow/de-rag；它把 ontology、registry、source binding、intent mapping、knowledge context 和 reasoning semantics 统一成可消费、可验证、可推理的语义接口。

## Bounded Contexts

```text
Ontology Model
  └─ defines EntityType / Property / Relation / Rule / Semantic

Entity Registry
  └─ stores and queries Entity / RelationInstance / QualityState / Evidence refs

Source Binding
  └─ binds Ontology properties to data sources, source objects, fields, identity maps

Intent Mapping
  └─ maps natural language to ontology targets through L1 rules, L2 semantic index, L3 LLM

Knowledge Context
  └─ retrieves glossary, policy text, manuals, document chunks through dintal-km

Reasoning Semantics
  └─ composes intent + facts + executable rules + knowledge explanations into answer traces

Query Projections
  └─ read models for Business Map, Entity Workbench, Home Twin, etc.
```

## Dependency Direction

```text
transport handlers
  → cognitive application services
    → intent / reasoning / km gateway
    → ontology OAG + registry interfaces
    → dintal-km HTTP API (for knowledge only)
```

Forbidden:

- harvest directly calls RAGFlow/de-rag endpoints.
- page contracts define domain resources.
- RAG decides business rules.
- `objects/{entity_type}` grows into a second EntityType API.

## Aggregate Roots

| Context | Aggregate Root | Examples |
|---------|----------------|----------|
| Ontology Model | `EntityType` | `CheckRecord`, `Task`, property semantic, relation semantic |
| Entity Registry | `Entity` | `CheckRecord/{objectId}`, relation instance, quality state |
| Source Binding | `SourceBinding` | data source object, field map, identity map, coverage |
| Intent Mapping | `IntentProfile` | entity aliases, property aliases, relation aliases, templates |
| Knowledge Context | `KnowledgeCorpus` | glossary corpus, policy corpus, KM kb mapping |
| Reasoning | `ReasoningTrace` | ask trace, rule evaluation, citations, gap signals |
| Projections | `ProjectionView` | business map view, entity workbench view |

## Compatibility Policy

Existing page-driven docs remain compatible but are not allowed to become new domain facts. New fields must first be assigned to the owning context, then optionally exposed through projections.

```text
Domain API first → Projection API second → UI consumption last
```

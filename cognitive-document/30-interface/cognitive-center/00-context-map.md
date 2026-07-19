# Cognitive Backend Context Map

> Status: governed
> Module: Dintal Cognitive Backend
> Directory name retained as `cognitive-center` for compatibility.

## Purpose

Dintal Cognitive Backend 是认知应用服务层。它不拥有底层存储，也不直接拥有 RAGFlow/de-rag；它编排 ontology、registry、source binding、intent、knowledge retrieval 和 reasoning，为上层产品提供稳定的后端能力。

## Bounded Contexts

```text
Ontology Model
  └─ defines EntityType / Property / Relation / Rule / Semantic

Entity Registry
  └─ stores and queries Entity / RelationInstance / QualityState / Evidence refs

Source Binding
  └─ binds Ontology properties to data sources, source objects, fields, identity maps

Intent Understanding
  └─ maps natural language to ontology targets through L1 rules, L2 semantic index, L3 LLM

Knowledge Retrieval
  └─ retrieves glossary, policy text, manuals, document chunks through dintal-km

Reasoning Orchestration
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
| Intent Understanding | `IntentProfile` | entity aliases, property aliases, relation aliases, templates |
| Knowledge Retrieval | `KnowledgeCorpus` | glossary corpus, policy corpus, KM kb mapping |
| Reasoning | `ReasoningTrace` | ask trace, rule evaluation, citations, gap signals |
| Projections | `ProjectionView` | business map view, entity workbench view |

## Compatibility Policy

Existing page-driven docs remain compatible but are not allowed to become new domain facts. New fields must first be assigned to the owning context, then optionally exposed through projections.

```text
Domain API first → Projection API second → UI consumption last
```

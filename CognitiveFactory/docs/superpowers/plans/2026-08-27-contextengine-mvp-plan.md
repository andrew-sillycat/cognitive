# ContextEngine EventRouting 通用能力迁移 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在 ContextEngine 中建立不依赖政务数据的零售 Journey 上下文最小闭环，并移植 EventRouting 中的契约、证据、图谱子图和确定性校验能力。

**Architecture:** 使用纯 Python 标准库实现核心契约、TBOX/ABOX 图谱、有限跳数查询、Journey 状态机和 Context Assembler。EventRouting 只作为适配参考，所有零售对象和关系在 ContextEngine 中重新定义；事实必须携带 Provenance，图谱查询只返回与当前 Journey 相关的局部子图。

**Tech Stack:** Python 3.11+，标准库 `dataclasses`、`enum`、`datetime`、`json`、`hashlib`；测试使用 `unittest`，不引入图数据库或运行时外部服务。

**Spec:** `docs/superpowers/specs/2026-08-27-contextengine-eventrouting-reuse-design.md`

## Global Constraints

- 不复制 EventRouting 的政务实体、规则、案例、运行数据库和评测答案。
- TBOX 与 ABOX 分离；TBOX 只描述类、关系、属性和约束，ABOX 只保存具体事实。
- 每个 ABOX 事实和关系都必须有 `source_id`、`observed_at`、`version`、`evidence_status`。
- LLM 不直接创建正式关系；候选关系必须经过证据门禁后才能进入已发布图谱。
- 子图查询默认最多 2 跳，并通过关系白名单限制上下文范围。
- 第一阶段不接真实外部系统，不实现 Agent、Dashboard 或 PPT 生成。

---

### Task 1: Core contracts and provenance

**Files:**
- Create: `ContextEngine/context_engine/__init__.py`
- Create: `ContextEngine/context_engine/core/__init__.py`
- Create: `ContextEngine/context_engine/core/contracts.py`
- Create: `ContextEngine/context_engine/core/provenance.py`
- Test: `ContextEngine/tests/test_core_contracts.py`

**Interfaces:**
- `Provenance(source_id, source_kind, observed_at, locator=None, quote=None, version=None, confidence=1.0, evidence_status="asserted")`
- `Fact(fact_id, class_id, attributes, provenance, status="asserted")`
- `Relation(relation_id, relation_type, source_id, target_id, provenance, status="asserted", attributes={})`
- `SourceKind` values: `cdc`, `business_pull`, `dialogue`, `manual_card`
- `Fact.to_dict()` and `Relation.to_dict()` produce JSON-safe dictionaries.

- [ ] **Step 1: Write the failing tests**

```python
from context_engine.core.contracts import Fact, Relation, SourceKind
from context_engine.core.provenance import Provenance

def test_fact_and_relation_keep_source_evidence():
    prov = Provenance("dialogue-001", SourceKind.DIALOGUE, "2026-08-27T10:00:00+08:00", locator="turn:3", quote="关注三排空间")
    fact = Fact("customer:zhao", "Customer", {"name": "赵先生"}, prov)
    relation = Relation("r1", "HAS_NEED", "customer:zhao", "need:third_row", prov)
    assert fact.to_dict()["provenance"]["source_id"] == "dialogue-001"
    assert relation.to_dict()["provenance"]["quote"] == "关注三排空间"

def test_source_kind_is_closed_set():
    assert SourceKind.MANUAL_CARD.value == "manual_card"
```

- [ ] **Step 2: Run test to verify it fails**

Run: `PYTHONPATH=ContextEngine python -m unittest ContextEngine/tests/test_core_contracts.py -v`

Expected: FAIL because the package and dataclasses do not exist.

- [ ] **Step 3: Write minimal implementation**

Implement frozen dataclasses, normalize `observed_at` to an ISO string, reject blank IDs and confidence outside `[0, 1]`, and copy mutable mappings on construction so caller changes cannot mutate a stored fact.

- [ ] **Step 4: Run test to verify it passes**

Run: `PYTHONPATH=ContextEngine python -m unittest ContextEngine/tests/test_core_contracts.py -v`

Expected: PASS.

- [ ] **Step 5: Commit when a repository is initialized**

The current `ContextEngine` directory is not a Git repository; do not initialize Git as part of this migration. Keep the change as a filesystem deliverable.

### Task 2: TBOX and ABOX graph store

**Files:**
- Create: `ContextEngine/context_engine/ontology/tbox.py`
- Create: `ContextEngine/context_engine/ontology/abox.py`
- Create: `ContextEngine/context_engine/ontology/__init__.py`
- Test: `ContextEngine/tests/test_ontology_graph.py`

**Interfaces:**
- `TBox.register_class(class_id, parent_id=None, attributes=())`
- `TBox.register_relation(relation_type, domain, range, transitive=False)`
- `TBox.validate_fact(fact)` and `TBox.validate_relation(relation)`
- `retail_tbox()` returns the default retail Journey schema.
- `ABoxGraph(tbox)` with `add_fact`, `add_relation`, `get_fact`, `neighbors`, `snapshot`.

- [ ] **Step 1: Write the failing tests**

```python
def test_retail_tbox_accepts_customer_and_journey_relations():
    tbox = retail_tbox()
    assert tbox.validate_fact(Fact("customer:zhao", "Customer", {}, prov))
    assert tbox.validate_relation(Relation("r", "HAS_JOURNEY", "customer:zhao", "journey:j1", prov))

def test_abox_rejects_unknown_relation_endpoint_type():
    graph = ABoxGraph(retail_tbox())
    graph.add_fact(Fact("customer:zhao", "Customer", {}, prov))
    with self.assertRaises(ValueError):
        graph.add_relation(Relation("r", "HAS_JOURNEY", "customer:zhao", "unknown:x", prov))
```

- [ ] **Step 2: Run test to verify it fails**

Run: `PYTHONPATH=ContextEngine python -m unittest ContextEngine/tests/test_ontology_graph.py -v`

Expected: FAIL because TBox and ABox are not implemented.

- [ ] **Step 3: Write minimal implementation**

Register core classes (`Customer`, `Guide`, `Store`, `Product`, `Competitor`, `Conversation`, `Event`, `Journey`, `Stage`, `Step`, `Intent`, `Action`, `Outcome`, `FollowUpTask`, `Insight`, `ContextResource`) and relations needed by the first sample (`HAS_JOURNEY`, `HAS_STAGE`, `HAS_STEP`, `HAS_EVENT`, `EXPRESSES_INTENT`, `PERFORMS_ACTION`, `RESULTS_IN`, `MENTIONS_PRODUCT`, `COMPARES_WITH`, `SUPPLIES_CONTEXT`, `NEXT_STEP`). Store facts and relations by ID and enforce TBOX domain/range validation.

- [ ] **Step 4: Run test to verify it passes**

Run: `PYTHONPATH=ContextEngine python -m unittest ContextEngine/tests/test_ontology_graph.py -v`

Expected: PASS.

### Task 3: EventRouting-style projection, provenance gate and bounded subgraph

**Files:**
- Create: `ContextEngine/context_engine/graph/__init__.py`
- Create: `ContextEngine/context_engine/graph/projector.py`
- Create: `ContextEngine/context_engine/graph/subgraph.py`
- Create: `ContextEngine/context_engine/adapters/eventrouting/__init__.py`
- Create: `ContextEngine/context_engine/adapters/eventrouting/README.md`
- Test: `ContextEngine/tests/test_graph_projection.py`

**Interfaces:**
- `GraphProjector(graph).project_fact(...)` and `.project_relation(...)`
- `gate_evidence(item)` returns `"eligible"` or `"review_only"`.
- `query_subgraph(graph, seed_ids, hops=2, allowed_relations=None)` returns `{nodes, edges, trace, warnings}`.
- `trace` lists walked edges and omitted/quarantined candidates.

- [ ] **Step 1: Write the failing tests**

```python
def test_candidate_without_source_evidence_is_quarantined():
    assert gate_evidence({"source_tiers": [], "include_rules": [], "evidence_quotes": []}) == "review_only"

def test_query_subgraph_is_bounded_and_has_trace():
    result = query_subgraph(graph, ["journey:j1"], hops=2, allowed_relations={"HAS_EVENT", "EXPRESSES_INTENT"})
    assert all(edge["relation_type"] in {"HAS_EVENT", "EXPRESSES_INTENT"} for edge in result["edges"])
    assert result["trace"][0]["seed"] == "journey:j1"
```

- [ ] **Step 2: Run test to verify it fails**

Run: `PYTHONPATH=ContextEngine python -m unittest ContextEngine/tests/test_graph_projection.py -v`

Expected: FAIL because projector, gate and subgraph query are missing.

- [ ] **Step 3: Write minimal implementation**

Port the generic ideas from EventRouting: preserve provenance, reject forbidden answer-side fields, quarantine evidence-free candidates, traverse an undirected adjacency map for at most two hops, and return a mechanical trace instead of a score. Do not import EventRouting runtime modules or its data files.

- [ ] **Step 4: Run test to verify it passes**

Run: `PYTHONPATH=ContextEngine python -m unittest ContextEngine/tests/test_graph_projection.py -v`

Expected: PASS.

### Task 4: Journey template, state transitions and context assembly

**Files:**
- Create: `ContextEngine/context_engine/journey/__init__.py`
- Create: `ContextEngine/context_engine/journey/model.py`
- Create: `ContextEngine/context_engine/journey/state.py`
- Create: `ContextEngine/context_engine/context/__init__.py`
- Create: `ContextEngine/context_engine/context/assembler.py`
- Test: `ContextEngine/tests/test_journey_context.py`

**Interfaces:**
- `JourneyTemplate.default_retail_purchase()`
- `JourneyStateMachine(template).apply(journey_id, event_fact_id, target_step_id)` returns a transition record with `accepted`, `from_step`, `to_step`, and `reason`.
- `ContextAssembler(graph).assemble(journey_id)` returns a dictionary with exactly eight keys: `journey`, `tool`, `rule_policy`, `workflow`, `knowledge`, `memory`, `glossary`, `response`.

- [ ] **Step 1: Write the failing tests**

```python
def test_journey_rejects_invalid_step_jump():
    result = machine.apply("journey:j1", "event:visit", "step:deal")
    assert result.accepted is False
    assert "not_allowed" in result.reason

def test_context_assembler_returns_eight_context_types():
    bundle = ContextAssembler(graph).assemble("journey:j1")
    assert set(bundle) == {"journey", "tool", "rule_policy", "workflow", "knowledge", "memory", "glossary", "response"}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `PYTHONPATH=ContextEngine python -m unittest ContextEngine/tests/test_journey_context.py -v`

Expected: FAIL because the Journey state machine and assembler are missing.

- [ ] **Step 3: Write minimal implementation**

Define a pre-designed purchase Journey with stages `need_discovery`, `product_compare`, `test_drive`, `objection_handling`, `decision`; permit only template-declared transitions, while allowing a recorded journey to repeat or return to an earlier stage when the event explicitly carries `revisit=True`. Assemble only context resources connected to the Journey, preserving source evidence.

- [ ] **Step 4: Run test to verify it passes**

Run: `PYTHONPATH=ContextEngine python -m unittest ContextEngine/tests/test_journey_context.py -v`

Expected: PASS.

### Task 5: Sample replay and boundary verification

**Files:**
- Create: `ContextEngine/examples/replay_retail_journey.py`
- Create: `ContextEngine/tests/test_eventrouting_boundary.py`
- Create: `ContextEngine/README.md`

**Interfaces:**
- `examples/replay_retail_journey.py` builds one Journey from dialogue, CDC, business-pull, and manual-card facts and prints JSON containing nodes, edges, transition results, context bundle, and evidence trace.

- [ ] **Step 1: Write the failing tests**

```python
def test_contextengine_does_not_load_eventrouting_domain_data():
    source = Path(__file__).parents[1] / "context_engine"
    forbidden = list(source.rglob("*拟办*") ) + list(source.rglob("*routing_rule*"))
    assert forbidden == []

def test_sample_replay_has_all_four_source_kinds():
    payload = build_sample_payload()
    assert {row["provenance"]["source_kind"] for row in payload["facts"]} == {"dialogue", "cdc", "business_pull", "manual_card"}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `PYTHONPATH=ContextEngine python -m unittest discover -s ContextEngine/tests -v`

Expected: FAIL until the replay example and README are present.

- [ ] **Step 3: Write minimal implementation**

Create a deterministic sample with customer Zhao, guide Chen, a store, Mengshi 917, Lixiang L9, one dialogue event, one CDC update, one business-pull product fact, and one manual follow-up card. Document how the EventRouting capabilities were adapted and how to run the replay.

- [ ] **Step 4: Run the full test suite**

Run: `PYTHONPATH=ContextEngine python -m unittest discover -s ContextEngine/tests -v`

Expected: PASS with no imports from `/Users/tianxufeng/workspace/EventRouting` and no external service dependency.

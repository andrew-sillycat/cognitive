"""Replay a small retail Journey through the ContextEngine MVP."""

from __future__ import annotations

from dataclasses import asdict
import json

from context_engine.context.assembler import ContextAssembler
from context_engine.core.contracts import Fact, Relation
from context_engine.core.provenance import Provenance, SourceKind
from context_engine.graph.projector import GraphProjector
from context_engine.graph.subgraph import query_subgraph
from context_engine.journey.state import JourneyStateMachine
from context_engine.ontology.abox import ABoxGraph
from context_engine.packs.auto_retail.pack import load as load_auto_retail


def _prov(source_id: str, source_kind: SourceKind, quote: str | None = None) -> Provenance:
    return Provenance(
        source_id,
        source_kind,
        "2026-08-27T10:00:00+08:00",
        locator="sample:1",
        quote=quote,
        version="sample-v1",
    )


def build_sample_payload() -> dict:
    pack = load_auto_retail()
    graph = ABoxGraph(pack.tbox)
    projector = GraphProjector(graph)

    p_cdc = _prov("crm:customer:zhao", SourceKind.CDC)
    p_pull = _prov("catalog:retail:2026-08-27", SourceKind.BUSINESS_PULL)
    p_dialogue = _prov("dialogue:store-flash:001", SourceKind.DIALOGUE, "关注智能化与三排空间")
    p_manual = _prov("manual-card:chen:001", SourceKind.MANUAL_CARD, "周六上午夫妻同来试驾")

    facts = [
        Fact("customer:zhao", "Customer", {"name": "赵先生", "segment": "家庭增购"}, p_cdc),
        Fact("journey:j1", "Journey", {"journey_type": "retail_vehicle_purchase", "status": "active", "current_stage": "need_discovery"}, p_cdc),
        Fact("guide:chen", "Guide", {"name": "陈曦", "employee_id": "G-001"}, p_pull),
        Fact("store:flash", "Store", {"name": "上汽快闪店", "region": "上海"}, p_pull),
        Fact("product:mengshi917", "Product", {"name": "猛士917增程版", "model": "917", "energy_type": "增程"}, p_pull),
        Fact("competitor:lixiang_l9", "Competitor", {"name": "理想L9", "brand": "理想", "model": "L9"}, p_pull),
        Fact("conversation:first", "Conversation", {"channel": "门店接待", "started_at": "2026-08-27T09:18:00+08:00"}, p_dialogue),
        Fact("event:visit", "Event", {"event_type": "first_visit", "occurred_at": "2026-08-27T09:20:00+08:00", "actor_role": "customer", "status": "observed"}, p_dialogue),
        Fact("event:compare", "Event", {"event_type": "competitor_compare", "occurred_at": "2026-08-27T09:42:00+08:00", "actor_role": "customer", "status": "observed"}, p_dialogue),
        Fact("event:testdrive", "Event", {"event_type": "test_drive_booking", "occurred_at": "2026-08-27T10:00:00+08:00", "actor_role": "guide", "status": "planned"}, p_manual),
        Fact("intent:family", "Intent", {"intent_code": "family_space", "name": "家庭空间需求", "polarity": "positive"}, p_dialogue),
        Fact("intent:smart", "Intent", {"intent_code": "smart_features", "name": "关注智能化", "polarity": "positive"}, p_dialogue),
        Fact("action:need_capture", "Action", {"action_code": "capture_need", "name": "记录客户需求", "channel": "dialogue"}, p_dialogue),
        Fact("action:compare", "Action", {"action_code": "compare_product", "name": "进行竞品比较", "channel": "dialogue"}, p_dialogue),
        Fact("outcome:pending", "Outcome", {"outcome_code": "pending_test_drive", "name": "等待试驾", "status": "pending"}, p_manual),
        Fact("need:family_space", "Need", {"need_type": "三排空间", "priority": "high", "status": "confirmed"}, p_dialogue),
        Fact("stage:need", "Stage", {"stage_code": "need_discovery", "name": "需求了解", "sequence": 1}, p_cdc),
        Fact("stage:compare", "Stage", {"stage_code": "product_compare", "name": "产品比较", "sequence": 2}, p_cdc),
        Fact("stage:testdrive", "Stage", {"stage_code": "test_drive", "name": "试驾体验", "sequence": 3}, p_cdc),
        Fact("stage:objection", "Stage", {"stage_code": "objection_handling", "name": "异议处理", "sequence": 4}, p_cdc),
        Fact("stage:decision", "Stage", {"stage_code": "decision", "name": "购买决策", "sequence": 5}, p_cdc),
        Fact("step:entry", "Step", {"step_code": "entry", "name": "进入门店", "sequence": 1, "required": True}, p_cdc),
        Fact("step:need_capture", "Step", {"step_code": "need_capture", "name": "需求识别", "sequence": 2, "required": True}, p_dialogue),
        Fact("step:product_recommend", "Step", {"step_code": "product_recommend", "name": "产品推荐", "sequence": 3, "required": True}, p_dialogue),
        Fact("step:competitor_compare", "Step", {"step_code": "competitor_compare", "name": "竞品比较", "sequence": 4, "required": False}, p_dialogue),
        Fact("step:test_drive", "Step", {"step_code": "test_drive", "name": "试驾体验", "sequence": 5, "required": True}, p_manual),
        Fact("step:objection", "Step", {"step_code": "objection", "name": "异议处理", "sequence": 6, "required": False}, p_dialogue),
        Fact("step:decision", "Step", {"step_code": "decision", "name": "购买决策", "sequence": 7, "required": True}, p_manual),
        Fact("task:testdrive", "FollowUpTask", {"task_type": "test_drive_confirmation", "due_at": "2026-08-30T10:00:00+08:00", "status": "open"}, p_manual),
        Fact("resource:tool", "ContextResource", {"context_type": "tool", "title": "发送实拍视频", "content": "发送产品视频并确认试驾时间", "status": "approved"}, p_manual),
        Fact("resource:rule", "ContextResource", {"context_type": "rule", "title": "客户隐私规则", "content": "仅使用已授权的客户信息", "status": "approved"}, p_pull),
        Fact("resource:workflow", "ContextResource", {"context_type": "workflow", "title": "试驾确认流程", "content": "确认时间—安排车辆—记录反馈", "status": "approved"}, p_manual),
        Fact("resource:knowledge", "ContextResource", {"context_type": "knowledge", "title": "产品知识", "content": "蟹行模式与三排空间", "status": "approved"}, p_pull),
        Fact("resource:memory", "ContextResource", {"context_type": "memory", "title": "历史跟进", "content": "累计跟进2次，上次为首次接待", "status": "approved"}, p_manual),
        Fact("resource:glossary", "ContextResource", {"context_type": "glossary", "title": "业务术语", "content": "首访、增购、试驾、分流点", "status": "approved"}, p_pull),
        Fact("resource:response", "ContextResource", {"context_type": "response", "title": "跟进话术", "content": "发送视频并邀请夫妻共同试驾", "status": "approved"}, p_manual),
    ]
    for fact in facts:
        projector.project_fact(fact)

    relations = [
        Relation("r:customer-journey", "HAS_JOURNEY", "customer:zhao", "journey:j1", p_cdc),
        Relation("r:journey-stage-need", "HAS_STAGE", "journey:j1", "stage:need", p_cdc),
        Relation("r:journey-stage-compare", "HAS_STAGE", "journey:j1", "stage:compare", p_cdc),
        Relation("r:journey-stage-testdrive", "HAS_STAGE", "journey:j1", "stage:testdrive", p_cdc),
        Relation("r:journey-stage-objection", "HAS_STAGE", "journey:j1", "stage:objection", p_cdc),
        Relation("r:journey-stage-decision", "HAS_STAGE", "journey:j1", "stage:decision", p_cdc),
        Relation("r:stage-need-entry", "HAS_STEP", "stage:need", "step:entry", p_cdc),
        Relation("r:stage-need-capture", "HAS_STEP", "stage:need", "step:need_capture", p_cdc),
        Relation("r:stage-compare-recommend", "HAS_STEP", "stage:compare", "step:product_recommend", p_cdc),
        Relation("r:stage-compare-competitor", "HAS_STEP", "stage:compare", "step:competitor_compare", p_cdc),
        Relation("r:stage-testdrive-step", "HAS_STEP", "stage:testdrive", "step:test_drive", p_cdc),
        Relation("r:stage-objection-step", "HAS_STEP", "stage:objection", "step:objection", p_cdc),
        Relation("r:stage-decision-step", "HAS_STEP", "stage:decision", "step:decision", p_cdc),
        Relation("r:step-entry-next", "NEXT_STEP", "step:entry", "step:need_capture", p_cdc),
        Relation("r:step-capture-next", "NEXT_STEP", "step:need_capture", "step:product_recommend", p_cdc),
        Relation("r:step-recommend-next", "NEXT_STEP", "step:product_recommend", "step:competitor_compare", p_cdc),
        Relation("r:step-competitor-next", "NEXT_STEP", "step:competitor_compare", "step:test_drive", p_cdc),
        Relation("r:step-testdrive-next", "NEXT_STEP", "step:test_drive", "step:objection", p_cdc),
        Relation("r:step-objection-next", "NEXT_STEP", "step:objection", "step:decision", p_cdc),
        Relation("r:journey-visit", "HAS_EVENT", "journey:j1", "event:visit", p_dialogue),
        Relation("r:journey-compare", "HAS_EVENT", "journey:j1", "event:compare", p_dialogue),
        Relation("r:journey-testdrive", "HAS_EVENT", "journey:j1", "event:testdrive", p_manual),
        Relation("r:visit-step", "IN_STEP", "event:visit", "step:entry", p_dialogue),
        Relation("r:compare-step", "IN_STEP", "event:compare", "step:competitor_compare", p_dialogue),
        Relation("r:testdrive-step", "IN_STEP", "event:testdrive", "step:test_drive", p_manual),
        Relation("r:visit-intent", "EXPRESSES_INTENT", "event:visit", "intent:family", p_dialogue),
        Relation("r:compare-intent", "EXPRESSES_INTENT", "event:compare", "intent:smart", p_dialogue),
        Relation("r:visit-action", "PERFORMS_ACTION", "event:visit", "action:need_capture", p_dialogue),
        Relation("r:compare-action", "PERFORMS_ACTION", "event:compare", "action:compare", p_dialogue),
        Relation("r:visit-product", "MENTIONS_PRODUCT", "event:visit", "product:mengshi917", p_dialogue),
        Relation("r:compare-product", "MENTIONS_PRODUCT", "event:compare", "product:mengshi917", p_dialogue),
        Relation("r:compare-competitor", "COMPARES_WITH", "event:compare", "competitor:lixiang_l9", p_dialogue),
        Relation("r:testdrive-outcome", "RESULTS_IN", "event:testdrive", "outcome:pending", p_manual),
        Relation("r:visit-guide", "PERFORMED_BY", "event:visit", "guide:chen", p_dialogue),
        Relation("r:visit-store", "HELD_AT", "event:visit", "store:flash", p_dialogue),
        Relation("r:journey-conversation", "HAS_CONVERSATION", "journey:j1", "conversation:first", p_dialogue),
        Relation("r:journey-followup", "HAS_FOLLOW_UP", "journey:j1", "task:testdrive", p_manual),
        Relation("r:journey-need", "HAS_NEED", "customer:zhao", "need:family_space", p_dialogue),
    ]
    for resource_id in ("resource:tool", "resource:rule", "resource:workflow", "resource:knowledge", "resource:memory", "resource:glossary", "resource:response"):
        relations.append(Relation(f"r:context:{resource_id}", "SUPPLIES_CONTEXT", "journey:j1", resource_id, p_manual))
    for relation in relations:
        projector.project_relation(relation)

    machine = JourneyStateMachine(pack.journey_template("retail_vehicle_purchase"))
    transitions = [
        machine.apply("journey:j1", "event:visit", "step:need_capture"),
        machine.apply("journey:j1", "event:compare", "step:product_recommend"),
        machine.apply("journey:j1", "event:compare", "step:competitor_compare"),
        machine.apply("journey:j1", "event:testdrive", "step:test_drive"),
    ]
    subgraph = query_subgraph(graph, ["journey:j1"], hops=2)
    context_result = ContextAssembler(
        graph,
        blocks=pack.context_blocks,
        context_revision=f"{pack.pack_id}@{pack.revision}",
    ).assemble_with_trace(
        "journey:j1",
        runtime={"authenticated": True},
        observation={"topic": "competitor_compare"},
        state={"current_step": "step:test_drive"},
        disclosure_level=1,
    )
    return {
        "facts": [fact.to_dict() for fact in facts],
        "relations": [relation.to_dict() for relation in relations],
        "subgraph": subgraph,
        "transitions": [asdict(item) for item in transitions],
        "context": context_result["contexts"],
        "context_trace": context_result["trace"],
        "context_selection": context_result["selection"],
    }


def main() -> int:
    print(json.dumps(build_sample_payload(), ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

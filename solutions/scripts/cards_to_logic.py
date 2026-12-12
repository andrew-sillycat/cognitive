#!/usr/bin/env python3
"""决策知识卡字典 → LogicDef YAML。

卡片是 Logic 的契约层：decision_target=intent，input_fact_conditions=condition，
prohibited_inferences=prohibitions。转换只做机械映射，不发明语义。

用法：
    python3 cards_to_logic.py <card_dictionary.json> [--out logic.yaml] [--applies-to WorkItem]

约定：
  * 语义类 operator 保持原样输出。后端 evalPredicate 会把它们判为 undecidable → review，
    不会静默当未命中，所以未实现的语义能力在运行期是可见的。
  * FACT-* 映射成 <applies_to>.<snake_case>，与 model pack 里 WorkItem 的抽取事实属性对位。
  * pipeline_stage 不落 LogicDef（那是编排事实），单独输出到 rule_set.stages。
"""
from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path

# FACT-* → 实体属性名。与 entities-application.yaml 的 WorkItem 抽取事实一一对应。
FACT_PROPERTY = {
    "FACT-CURRENT-TASK": "current_task",
    "FACT-ACTION": "action",
    "FACT-BUSINESS-OBJECT": "business_object",
    "FACT-OBJECT-CLASS": "object_class",
    "FACT-REQUESTED-CHANGE": "requested_change",
    "FACT-DELIVERABLE": "deliverable",
    "FACT-MODALITY": "modality",
    "FACT-PROCESS-STAGE": "process_stage",
    "FACT-PROCEDURE-SIGNAL": "procedure_signal",
    "FACT-FUNDING-INVESTMENT": "funding_investment",
    "FACT-ACTOR-RELATION": "actor_relation",
    "FACT-JURISDICTION": "jurisdiction",
    "FACT-DEADLINE": "deadline_fact",
    "FACT-SOURCE-EVIDENCE": "source_evidence",
}

# 卡片阶段 → logic_type。卡片本身不声明 logic_type，按裁决性质归类。
STAGE_LOGIC_TYPE = {1: "constraint", 2: "inference", 3: "inference",
                    4: "inference", 5: "inference", 6: "inference", 7: "validation"}

# 全局治理兜底卡是平台红线，强度更硬。
STAGE_STRENGTH = {7: "hard"}


def logic_id(card_id: str) -> str:
    """CARD-CO-TERRITORY-001 → card_co_territory。去掉序号后缀。"""
    body = re.sub(r"-\d+$", "", card_id)
    return body.lower().replace("-", "_")


def fact_ref(fact_id: str, applies_to: str) -> str:
    prop = FACT_PROPERTY.get(fact_id)
    if prop is None:
        raise SystemExit(f"未登记的 fact_id: {fact_id}；请先在 FACT_PROPERTY 与本体实体里补齐")
    return f"{applies_to}.{prop}"


def build_condition(card: dict, applies_to: str) -> dict:
    """input_fact_conditions → condition.all；activation_paths 是自然语言，不进 condition。"""
    predicates = []
    for cond in card.get("input_fact_conditions", []):
        p = {"fact": fact_ref(cond["fact_id"], applies_to), "operator": cond["operator"]}
        if "value" in cond:
            p["value"] = cond["value"]
        predicates.append(p)
    return {"all": predicates} if predicates else {}


def build_reads(card: dict, applies_to: str) -> list[str]:
    """读取声明 = 谓词读到的事实 + 卡片声明的职责关系类型。"""
    reads = [fact_ref(c["fact_id"], applies_to) for c in card.get("input_fact_conditions", [])]
    reads += card.get("applicable_responsibility_relations", [])
    seen, out = set(), []
    for r in reads:
        if r not in seen:
            seen.add(r)
            out.append(r)
    return out


def convert_card(card: dict, applies_to: str, domain: str) -> dict:
    stage = card.get("pipeline_stage", {}).get("stage", 0)
    lid = logic_id(card["knowledge_card_id"])

    logic = {
        "id": lid,
        "name": card["name"],
        "version": card.get("version", "0.1.0").lstrip("V"),
        "intent": card["decision_target"],
        "logic_type": STAGE_LOGIC_TYPE.get(stage, "inference"),
        "supply": {
            "kind": "expert",
            "descriptor": {
                "source_ref": "decision_knowledge_card_dictionary",
                "provenance_ref": f"PROV-{lid}",
                "domain": domain,
            },
        },
        # 卡片全是智能裁决：它们规定推导边界，不保存案例答案。
        "resolution": {"kind": "reasoning"},
        "applies_to": applies_to,
        "strength": STAGE_STRENGTH.get(stage, "firm"),
        "on_conflict": "require_human_review",
        "scope": {"domain": domain},
        "reads": build_reads(card, applies_to),
        # unit_binding_policy=responsibility_evidence_only 落在 output 的类型上：
        # 卡片只出角色槽，具体单位由职责证据绑定，不由卡片指定。
        "output": {
            "name": "role_slot",
            "type": "RoleSlot" if card.get("unit_binding_policy") == "responsibility_evidence_only" else "LogicDecision",
            "description": " / ".join(card.get("inferable_conclusions", [])),
        },
        "prohibitions": card.get("prohibited_inferences", []),
        "boundaries": card.get("counterexamples_or_boundaries", []),
        "review_when": card.get("review_conditions", []),
        "evidence": {"required": True, "source_span_required": True,
                     "fields": [fact_ref("FACT-SOURCE-EVIDENCE", applies_to)]},
        "trace": {"emit_event": "rule_matched", "expose_to_timeline": True},
    }

    if card.get("priority"):
        logic["priority"] = card["priority"]
    if card.get("mutually_exclusive"):
        logic["exclusive_with"] = [logic_id(x) for x in card["mutually_exclusive"]]

    cond = build_condition(card, applies_to)
    if cond:
        logic["condition"] = cond

    profile = card.get("retrieval_profile") or {}
    retrieval = {}
    if profile.get("always_recall"):
        retrieval["always_recall"] = True
    if profile.get("surface_cues"):
        retrieval["surface_cues"] = profile["surface_cues"]
    if profile.get("semantic_queries"):
        retrieval["semantic_queries"] = profile["semantic_queries"]
    if retrieval:
        logic["retrieval"] = retrieval

    return logic


def build_stages(cards: list[dict]) -> list[dict]:
    """pipeline_stage → rule_set.stages。位次属于编排，不属于事理自身。"""
    buckets: dict[int, dict] = {}
    for card in cards:
        ps = card.get("pipeline_stage") or {}
        no = ps.get("stage", 0)
        b = buckets.setdefault(no, {"stage": no, "name": ps.get("stage_name", "未命名"), "_pos": []})
        b["_pos"].append((ps.get("position", 0), logic_id(card["knowledge_card_id"])))
    stages = []
    for no in sorted(buckets):
        b = buckets[no]
        b["rules"] = [lid for _, lid in sorted(b.pop("_pos"))]
        stages.append(b)
    return stages


def emit_yaml(logics: list[dict], stages: list[dict]) -> str:
    try:
        import yaml
    except ImportError:
        raise SystemExit("需要 PyYAML：pip install pyyaml")

    class Dumper(yaml.SafeDumper):
        def increase_indent(self, flow=False, indentless=False):
            return super().increase_indent(flow, False)

    head = (
        "# 由 cognitive-solutions/scripts/cards_to_logic.py 从决策知识卡字典生成，请勿手改。\n"
        "# 卡片是 Logic 的契约层：decision_target→intent，prohibited_inferences→prohibitions。\n"
        "# 全部 resolution=reasoning —— 卡片只规定推导边界，确定性实现另行结晶。\n"
    )
    body = yaml.dump({"logic": logics}, Dumper=Dumper, allow_unicode=True,
                     sort_keys=False, default_flow_style=False, width=120)
    tail = "\n# ── 分段编排：贴到对应 CapabilityDef 的 rule_set 下 ──\n"
    tail += yaml.dump({"rule_set": {"version": "1.0.0", "stages": stages}}, Dumper=Dumper,
                      allow_unicode=True, sort_keys=False, default_flow_style=False, width=120)
    return head + body + tail


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("dictionary", type=Path)
    ap.add_argument("--out", type=Path, help="输出 YAML，默认打到 stdout")
    ap.add_argument("--applies-to", default="WorkItem")
    ap.add_argument("--domain", default="government_oa_drafting")
    args = ap.parse_args()

    data = json.loads(args.dictionary.read_text(encoding="utf-8"))
    cards = data.get("cards", [])
    if not cards:
        raise SystemExit("字典里没有 cards")

    logics = [convert_card(c, args.applies_to, args.domain) for c in cards]
    text = emit_yaml(logics, build_stages(cards))

    if args.out:
        args.out.write_text(text, encoding="utf-8")
        gapless = [l["id"] for l in logics if not l["prohibitions"]]
        print(f"已写出 {len(logics)} 条事理 → {args.out}", file=sys.stderr)
        if gapless:
            print(f"警告：{len(gapless)} 条缺 prohibitions：{', '.join(gapless)}", file=sys.stderr)
    else:
        print(text)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

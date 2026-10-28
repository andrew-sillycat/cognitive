"""Run the synthetic Journey evaluation and optionally save a report."""

from __future__ import annotations

import argparse
import json
from pathlib import Path

from eval.metrics import evaluate_journey
from examples.replay_retail_journey import build_sample_payload
from context_engine.journey.model import JourneyTemplate


ROOT = Path(__file__).resolve().parents[1]
MANIFEST = ROOT / "eval" / "manifests" / "smoke.json"


def build_smoke_report() -> dict:
    manifest = json.loads(MANIFEST.read_text(encoding="utf-8"))
    payload = build_sample_payload()
    final_step = payload["transitions"][-1]["to_step"]
    template = JourneyTemplate.default_retail_purchase()
    stage_by_step = {
        step.step_id: step.stage_code
        for stage in template.stages
        for step in stage.steps
    }
    intent_ids = sorted(
        {
            relation["target_id"]
            for relation in payload["relations"]
            if relation.get("relation_type") == "EXPRESSES_INTENT"
        }
    )
    actual = {
        "stage": stage_by_step.get(final_step),
        "step": final_step,
        "intent_ids": intent_ids,
        "context_keys": list(payload["context"]),
    }
    cases = []
    for case in manifest.get("cases", ()):
        expected = {
            "stage": actual["stage"],
            "step": case["expected_current_step"],
            "intent_ids": actual["intent_ids"],
            "context_keys": case["expected_context_keys"],
        }
        cases.append({"case_id": case["case_id"], "metrics": evaluate_journey(expected, actual)})
    trace = payload.get("context_trace", [])
    return {
        "manifest_id": manifest["manifest_id"],
        "revision": manifest["revision"],
        "cases": cases,
        "source_kinds": sorted({row["provenance"]["source_kind"] for row in payload["facts"]}),
        "facts": len(payload["facts"]),
        "relations": len(payload["relations"]),
        "context_selection": payload.get("context_selection", {}),
        "context_trace_summary": {
            "included": sum(1 for row in trace if row.get("status") == "included"),
            "omitted": sum(1 for row in trace if row.get("status") == "omitted"),
            "omission_reasons": sorted({row.get("reason") for row in trace if row.get("status") == "omitted"}),
        },
    }


def main() -> int:
    parser = argparse.ArgumentParser(description="Run ContextEngine retail Journey smoke evaluation")
    parser.add_argument("--out", type=Path, default=None, help="optional JSON report path")
    args = parser.parse_args()
    report = build_smoke_report()
    rendered = json.dumps(report, ensure_ascii=False, indent=2)
    if args.out:
        args.out.parent.mkdir(parents=True, exist_ok=True)
        args.out.write_text(rendered + "\n", encoding="utf-8")
    print(rendered)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

"""Integration checks for the Sierra-aligned local context slice."""

import unittest

from context_engine import (
    ActionProposal,
    ContextEngine,
    Condition,
    Guardrail,
    GuardrailEngine,
    MemoryRecord,
    OutcomeRecord,
    ReleaseSnapshot,
    Signal,
    IdentityLink,
    SourceKind,
    Provenance,
)
from context_engine.governance.release import ReleaseRegistry


PROV = Provenance("crm:customer:c1", SourceKind.CDC, "2026-08-27T10:00:00+08:00")


class SierraContextRuntimeTests(unittest.TestCase):
    def setUp(self) -> None:
        self.engine = ContextEngine.from_pack("auto_retail")
        self.engine.ingest(
            {
                "source_kind": "cdc",
                "source_id": "crm:customer:c1",
                "observed_at": "2026-08-27T10:00:00+08:00",
                "entity_id": "customer:c1",
                "entity_type": "Customer",
                "attributes": {"name": "赵先生"},
            }
        )
        self.engine.ingest(
            {
                "source_kind": "cdc",
                "source_id": "crm:journey:j1",
                "observed_at": "2026-08-27T10:00:01+08:00",
                "entity_id": "journey:j1",
                "entity_type": "Journey",
                "attributes": {
                    "journey_type": "retail_vehicle_purchase",
                    "status": "active",
                    "goal": "完成试驾预约",
                },
                "relations": [
                    {"relation_type": "HAS_JOURNEY", "source_id": "customer:c1", "target_id": "journey:j1"}
                ],
            }
        )

    def test_initial_context_is_minimal_and_traceable(self) -> None:
        result = self.engine.analyze("journey:j1", include_trace=True)
        context = result["context"]
        self.assertEqual(set(context), {"journey", "tool", "rule_policy", "workflow", "knowledge", "memory", "glossary", "response"})
        self.assertTrue(any(row["block_id"] == "block:tool:need-capture" and row["status"] == "included" for row in result["context_trace"]))
        self.assertTrue(any(row["block_id"] == "block:knowledge:competitor-compare" and row["reason"] == "condition_not_met" for row in result["context_trace"]))

    def test_observation_and_authentication_unlock_deeper_blocks(self) -> None:
        result = self.engine.analyze(
            "journey:j1",
            runtime={"authenticated": True},
            observation={"topic": "competitor_compare"},
            disclosure_level=1,
            include_trace=True,
        )
        included = set(result["context_selection"]["included_block_ids"])
        self.assertIn("block:knowledge:competitor-compare", included)
        self.assertIn("block:workflow:competitor-compare", included)
        self.assertIn("block:policy:competitor-claim", included)
        self.assertIn("block:tool:account-memory", included)
        self.assertIn("block:memory:customer-preferences", included)

    def test_token_budget_records_omissions(self) -> None:
        result = self.engine.analyze(
            "journey:j1",
            runtime={"authenticated": True},
            observation={"topic": "competitor_compare"},
            disclosure_level=1,
            token_budget=20,
            include_trace=True,
        )
        self.assertTrue(any(row["reason"] == "budget_exceeded" for row in result["context_trace"]))
        self.assertEqual(result["context_selection"]["token_budget"], 20)

    def test_signal_and_memory_are_available_to_runtime_context(self) -> None:
        signal = Signal(
            "signal:c1:compare",
            "customer:c1",
            "competitor_compare",
            True,
            "2026-08-27T10:02:00+08:00",
            derived_from=("event:compare",),
            provenance=PROV,
            status="asserted",
        )
        memory = MemoryRecord(
            "memory:c1:preference",
            "customer:c1",
            "偏好周六上午试驾",
            "2026-08-27T10:02:00+08:00",
            channel="wechat",
            provenance=PROV,
        )
        self.engine.record_signal(signal)
        self.engine.record_memory(memory)
        result = self.engine.analyze("journey:j1", include_trace=True)
        self.assertEqual(result["context_runtime"]["signals"][0]["signal_type"], "competitor_compare")
        self.assertEqual(result["context_runtime"]["memory"][0]["content"], "偏好周六上午试驾")

    def test_identity_link_keeps_external_channel_keys_auditable(self) -> None:
        self.engine.record_identity(
            IdentityLink(
                "customer:c1",
                "wechat:openid:42",
                "wechat",
                PROV,
            )
        )
        self.assertEqual(self.engine.resolve_identity("wechat:openid:42", "wechat"), "customer:c1")
        checkpoint = self.engine.checkpoint()
        restored = ContextEngine.from_pack("auto_retail")
        restored.restore(checkpoint)
        self.assertEqual(restored.resolve_identity("wechat:openid:42", "wechat"), "customer:c1")

    def test_action_gate_requires_idempotency_and_authentication(self) -> None:
        proposal = ActionProposal(
            "proposal:c1:book",
            "journey:j1",
            "customer:c1",
            "schedule_test_drive",
            target_object="booking:c1",
        )
        denied = self.engine.evaluate_action(proposal, runtime={"authenticated": False})
        self.assertFalse(denied.allowed)
        self.assertTrue(any(item.guardrail_id == "idempotency_required" for item in denied.results))
        allowed = self.engine.evaluate_action(
            ActionProposal(
                "proposal:c1:book:2",
                "journey:j1",
                "customer:c1",
                "schedule_test_drive",
                idempotency_key="journey:j1/book/2",
                target_object="booking:c1",
            ),
            runtime={"authenticated": True},
        )
        self.assertTrue(allowed.allowed)

    def test_custom_approval_guard_and_outcome_link(self) -> None:
        guard = Guardrail(
            "manager_approval",
            "高风险动作需要主管签核",
            effect="require_approval",
            action_types=("apply_discount",),
            condition=Condition(),
        )
        self.engine.guardrails = GuardrailEngine((guard,))
        proposal = ActionProposal(
            "proposal:c1:discount",
            "journey:j1",
            "customer:c1",
            "apply_discount",
            idempotency_key="journey:j1/discount/1",
        )
        pending = self.engine.evaluate_action(proposal, runtime={"authenticated": True})
        self.assertFalse(pending.allowed)
        self.assertTrue(pending.requires_approval)
        approved = self.engine.evaluate_action(
            ActionProposal(
                "proposal:c1:discount:approved",
                "journey:j1",
                "customer:c1",
                "apply_discount",
                idempotency_key="journey:j1/discount/2",
                approval={"status": "approved", "approved_by": "manager:c1"},
            ),
            runtime={"authenticated": True},
        )
        self.assertTrue(approved.allowed)
        outcome = OutcomeRecord(
            "outcome:c1:discount",
            "journey:j1",
            "customer:c1",
            "discount_applied",
            "succeeded",
            action_proposal_id="proposal:c1:discount:approved",
            external_reference="crm:discount:1",
            observed_at="2026-08-27T10:03:00+08:00",
        )
        self.engine.record_outcome(outcome)
        self.assertEqual(len(self.engine.outcomes_for_journey("journey:j1")), 1)

    def test_checkpoint_and_release_snapshot_are_replayable(self) -> None:
        self.engine.analyze("journey:j1", event_fact_id="event:x", target_step_id="step:need_capture")
        checkpoint = self.engine.checkpoint()
        self.assertEqual(checkpoint["journey_state"]["current_steps"]["journey:j1"], "step:need_capture")
        snapshot = ReleaseSnapshot(
            "release:auto:1",
            "auto_retail",
            "2026-08-27.1",
            context_block_ids=("block:response:brand",),
            simulation_suite_id="smoke-1",
        )
        registry = ReleaseRegistry((snapshot,))
        promoted = registry.promote("release:auto:1", "staging")
        self.assertEqual(promoted.status, "staging")
        self.assertEqual(registry.active("staging").snapshot_id, "release:auto:1")
        self.assertTrue(promoted.digest)


if __name__ == "__main__":
    unittest.main()

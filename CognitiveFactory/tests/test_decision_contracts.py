import json
import unittest

from context_engine.decision.contracts import (
    ActionProposal,
    Approval,
    DecisionRecord,
    GuardrailResult,
    OutcomeRecord,
)


class DecisionContractTests(unittest.TestCase):
    def test_action_proposal_is_json_safe_and_auditable(self) -> None:
        proposal = ActionProposal(
            id="proposal:001",
            journey_id="journey:j1",
            subject_id="customer:zhao",
            action_type="schedule_test_drive",
            parameters={"slot": "2026-08-30T10:00:00+08:00"},
            reason="客户已确认周六试驾",
            evidence=[{"source_id": "manual-card:001", "quote": "周六上午"}],
            context_revision="ctx:auto-retail@2026-08-27.1",
            idempotency_key="journey:j1/schedule-test-drive/001",
            approval=Approval(required=True, status="required"),
            expected_outcome={"status": "confirmed"},
            actor_identity="agent:sales-assistant",
            guardrail_ids=("identity_verified",),
            target_object={"entity_type": "Appointment", "id": "appointment:pending"},
        )
        payload = proposal.to_dict()
        json.dumps(payload, ensure_ascii=False)
        self.assertEqual(payload["id"], "proposal:001")
        self.assertEqual(payload["journey_id"], "journey:j1")
        self.assertEqual(payload["subject_id"], "customer:zhao")
        self.assertEqual(payload["context_revision"], "ctx:auto-retail@2026-08-27.1")
        self.assertEqual(payload["idempotency_key"], "journey:j1/schedule-test-drive/001")
        self.assertTrue(payload["approval"]["required"])
        self.assertEqual(payload["target_object"]["entity_type"], "Appointment")
        self.assertEqual(proposal.proposal_id, proposal.id)

    def test_action_proposal_wire_aliases_round_trip(self) -> None:
        proposal = ActionProposal.from_mapping({
            "proposal_id": "proposal:alias",
            "journey_id": "journey:j1",
            "subject": "customer:zhao",
            "action": "book",
            "target": "appointment:1",
            "context_revision": "ctx:2",
        })
        self.assertEqual(proposal.id, "proposal:alias")
        self.assertEqual(proposal.subject, "customer:zhao")
        self.assertEqual(proposal.action, "book")
        self.assertEqual(proposal.target, "appointment:1")
        self.assertEqual(ActionProposal.from_json(proposal.to_json()), proposal)

    def test_decision_guardrail_and_outcome_keep_evidence_chain(self) -> None:
        decision = DecisionRecord(
            id="decision:001",
            journey_id="journey:j1",
            subject_id="customer:zhao",
            decision="propose_action",
            reason="满足试驾前置条件",
            evidence=["event:testdrive"],
            context_revision="ctx:1",
            approval={"status": "approved", "approved_by": "human:chen"},
            action_proposal_id="proposal:001",
        )
        guardrail = GuardrailResult(
            id="guardrail-result:001",
            journey_id="journey:j1",
            subject_id="customer:zhao",
            guardrail_id="identity_verified",
            passed=True,
            reason="身份已核验",
            evidence=[{"source_id": "crm:001"}],
            context_revision="ctx:1",
            policy_revision="policy:3",
        )
        outcome = OutcomeRecord(
            id="outcome:001",
            journey_id="journey:j1",
            subject_id="customer:zhao",
            outcome_type="test_drive_booked",
            status="succeeded",
            reason="外部预约系统已确认",
            evidence=[{"external_reference": "booking:7788"}],
            context_revision="ctx:1",
            action_proposal_id="proposal:001",
            external_reference="booking:7788",
            observed_at="2026-08-27T10:01:00+08:00",
        )
        for record in (decision, guardrail, outcome):
            payload = record.to_dict()
            json.dumps(payload, ensure_ascii=False)
            self.assertEqual(payload["journey_id"], "journey:j1")
            self.assertEqual(payload["subject_id"], "customer:zhao")
            self.assertEqual(payload["context_revision"], "ctx:1")
            self.assertTrue(payload["evidence"])

        self.assertTrue(guardrail.allowed)
        self.assertEqual(decision.decision_type, "propose_action")
        self.assertEqual(outcome.outcome, "test_drive_booked")

    def test_contracts_reject_blank_identity_and_non_boolean_guardrail(self) -> None:
        with self.assertRaises(ValueError):
            ActionProposal("", "journey:j1", "customer:zhao", "notify")
        with self.assertRaises(TypeError):
            GuardrailResult(
                "guardrail-result:bad",
                "journey:j1",
                "customer:zhao",
                "policy:1",
                passed="yes",
            )

    def test_nested_inputs_are_detached(self) -> None:
        parameters = {"nested": {"values": ["before"]}}
        proposal = ActionProposal(
            "proposal:detach",
            "journey:j1",
            "customer:zhao",
            "noop",
            parameters=parameters,
        )
        parameters["nested"]["values"].append("after")
        self.assertEqual(proposal.to_dict()["parameters"]["nested"]["values"], ["before"])


if __name__ == "__main__":
    unittest.main()

import unittest

from eval.metrics import evaluate_journey, set_precision_recall
from eval.runner import EvaluationRunner


class EvalMetricsTests(unittest.TestCase):
    def test_set_precision_recall(self) -> None:
        result = set_precision_recall({"intent:smart", "intent:family"}, {"intent:smart", "intent:price"})
        self.assertEqual(result["true_positive"], 1)
        self.assertEqual(result["false_positive"], 1)
        self.assertEqual(result["false_negative"], 1)
        self.assertEqual(result["precision"], 0.5)
        self.assertEqual(result["recall"], 0.5)

    def test_evaluate_journey_reports_stage_step_and_context(self) -> None:
        result = evaluate_journey(
            {"stage": "test_drive", "step": "step:test_drive", "intent_ids": ["intent:smart"], "context_keys": ["journey", "knowledge"]},
            {"stage": "test_drive", "step": "step:test_drive", "intent_ids": ["intent:smart"], "context_keys": ["journey", "knowledge"]},
        )
        self.assertEqual(result["stage_accuracy"], 1.0)
        self.assertEqual(result["step_accuracy"], 1.0)
        self.assertEqual(result["intent"]["recall"], 1.0)
        self.assertEqual(result["context_key_coverage"], 1.0)

    def test_runner_keeps_case_manifest_separate_from_predictor(self) -> None:
        runner = EvaluationRunner(lambda case: {"stage": case["prediction_stage"]})
        report = runner.run([{
            "case_id": "case-1",
            "prediction_stage": "need_discovery",
            "expected": {"stage": "need_discovery"},
        }])
        self.assertEqual(report["case_count"], 1)
        self.assertEqual(report["cases"][0]["metrics"]["stage_accuracy"], 1.0)


if __name__ == "__main__":
    unittest.main()

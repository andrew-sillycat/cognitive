"""Contract tests for the Sierra-inspired Context Block slice."""

import json
import unittest

from context_engine.context.blocks import (
    ContextBlock,
    ProgressiveDisclosure,
    select_visible_blocks,
)
from context_engine.context.conditions import Condition, ConditionResult


class ContextConditionTests(unittest.TestCase):
    def setUp(self) -> None:
        self.context = {
            "journey": {"stage": "product_compare", "authenticated": True},
            "customer": {"tags": ["vip", "fleet"], "name": "赵先生"},
            "order": {"total": 1200},
        }

    def test_leaf_operators_and_nested_paths(self) -> None:
        cases = (
            (Condition(path="journey.stage", equals="product_compare"), True),
            (Condition(path="journey.stage", in_=["need_discovery", "product_compare"]), True),
            (Condition(path="customer.tags", contains="vip"), True),
            (Condition(path="journey.authenticated", exists=True), True),
            (Condition(path="missing.field", exists=False), True),
            (Condition(path="order.total", gte=1000), True),
            (Condition(path="order.total", lte=1000), False),
        )
        for condition, expected in cases:
            with self.subTest(condition=condition.to_dict()):
                result = condition.evaluate(self.context)
                self.assertEqual(result.matched, expected)
                self.assertIsInstance(result, ConditionResult)
                self.assertEqual(result.to_dict()["operator"], condition.operator)

    def test_logical_operators_keep_explainable_children(self) -> None:
        authenticated = Condition(path="journey.authenticated", equals=True)
        compare = Condition(path="journey.stage", equals="product_compare")
        not_missing = Condition.not_(Condition(path="missing", exists=True))

        condition = Condition.all(authenticated, Condition.any(compare, not_missing))
        result = condition.evaluate(self.context)

        self.assertTrue(result)
        self.assertEqual(condition.to_dict(), {
            "all": [
                {"path": "journey.authenticated", "equals": True},
                {"any": [
                    {"path": "journey.stage", "equals": "product_compare"},
                    {"not": {"path": "missing", "exists": True}},
                ]},
            ]
        })
        self.assertEqual(len(result.children), 2)
        self.assertTrue(all(isinstance(child, ConditionResult) for child in result.children))

    def test_condition_json_round_trip_is_deterministic(self) -> None:
        condition = Condition.from_dict({
            "all": [
                {"path": "order.total", "gte": 1000},
                {"path": "customer.tags", "contains": "vip"},
            ]
        })
        encoded = condition.to_json()
        restored = Condition.from_json(encoded)
        self.assertEqual(restored, condition)
        self.assertEqual(json.loads(encoded), condition.to_dict())


class ContextBlockTests(unittest.TestCase):
    def setUp(self) -> None:
        self.context = {
            "journey": {"stage": "product_compare"},
            "customer": {"tags": ["vip"]},
        }

    def test_block_is_conditionally_visible_and_serializable(self) -> None:
        block = ContextBlock(
            id="knowledge:compare",
            type="knowledge",
            content={"text": "车型对比知识"},
            condition=Condition(path="journey.stage", equals="product_compare"),
            scope={"channel": "wechat"},
            version="2026.08.27",
            priority=10,
            provenance={"source_id": "kb-1", "version": "3"},
        )
        self.assertTrue(block.visible(self.context))
        payload = block.to_dict()
        self.assertEqual(payload["id"], "knowledge:compare")
        self.assertEqual(payload["type"], "knowledge")
        self.assertEqual(json.loads(block.to_json()), payload)
        self.assertEqual(ContextBlock.from_json(block.to_json()), block)

    def test_progressive_disclosure_hides_deeper_block_until_requested(self) -> None:
        block = ContextBlock(
            block_id="policy:refund",
            context_type="rule",
            content="退款政策",
            disclosure=ProgressiveDisclosure(level=1),
        )
        self.assertFalse(block.visible(self.context))
        self.assertTrue(block.visible(self.context, disclosure_level=1))

    def test_select_visible_blocks_is_priority_then_id_ordered(self) -> None:
        blocks = [
            ContextBlock("b", "memory", "B", priority=1),
            ContextBlock("a", "memory", "A", priority=1),
            ContextBlock("top", "journey", "T", priority=5),
            ContextBlock("hidden", "knowledge", "H", condition={"path": "x", "equals": 1}),
        ]
        selected = select_visible_blocks(blocks, self.context)
        self.assertEqual([block.id for block in selected], ["top", "a", "b"])
        self.assertEqual([block.id for block in select_visible_blocks(blocks, self.context, max_blocks=2)], ["top", "a"])


if __name__ == "__main__":
    unittest.main()

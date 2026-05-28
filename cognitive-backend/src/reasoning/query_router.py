from typing import Any

from src.reasoning.intent.rule_match import Intent


class QueryRouter:
    def __init__(self, entities_store: list[dict[str, Any]] | None = None):
        self._store = entities_store or []

    def set_store(self, store: list[dict[str, Any]]) -> None:
        self._store = store

    def execute(self, intent: Intent) -> dict[str, Any]:
        if intent.intent_type == "unknown":
            return {"status": "no_answer", "reason": "无法识别查询意图"}

        subject = (intent.params or {}).get("subject", "")
        matches = self._search(intent.entity_type or "", subject)

        if not matches:
            return {
                "status": "gap",
                "reason": f"未找到'{subject}'相关数据",
                "suggestion": "建议配置数据源进行采集",
            }

        if intent.intent_type == "price_query":
            return self._price_response(matches)
        elif intent.intent_type == "spec_query":
            return self._spec_response(matches)
        elif intent.intent_type == "list_query":
            return self._list_response(matches)

        return {"status": "ok", "data": matches}

    def _search(self, entity_type: str, subject: str) -> list[dict]:
        results = []
        for entity in self._store:
            if entity.get("entity_type") != entity_type:
                continue
            if entity.get("quality_state") == "rejected":
                continue
            props = entity.get("props", {})
            identity = entity.get("identity_fields", {})
            searchable = f"{identity.get('brand', '')}{identity.get('model_series', '')}{identity.get('trim_name', '')}"
            searchable_spaced = f"{identity.get('brand', '')} {identity.get('model_series', '')} {identity.get('trim_name', '')}"
            if subject in searchable or subject in searchable_spaced:
                results.append(entity)
        return results

    def _price_response(self, matches: list[dict]) -> dict[str, Any]:
        items = []
        for m in matches:
            props = m.get("props", {})
            items.append({
                "trim": m["identity_fields"].get("trim_name", ""),
                "guide_price": props.get("guide_price"),
                "actual_price_low": props.get("actual_price_low"),
                "actual_price_high": props.get("actual_price_high"),
            })
        return {"status": "ok", "intent": "price_query", "data": items}

    def _spec_response(self, matches: list[dict]) -> dict[str, Any]:
        return {"status": "ok", "intent": "spec_query", "data": [m["props"] for m in matches]}

    def _list_response(self, matches: list[dict]) -> dict[str, Any]:
        items = [m["identity_fields"] for m in matches]
        return {"status": "ok", "intent": "list_query", "data": items}

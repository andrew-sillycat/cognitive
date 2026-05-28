from typing import Any


class ProvenanceTracker:
    def __init__(self, entities_store: list[dict[str, Any]] | None = None):
        self._store = entities_store or []

    def set_store(self, store: list[dict[str, Any]]) -> None:
        self._store = store

    def get_provenance(self, entity_id: str) -> dict[str, Any] | None:
        for entity in self._store:
            if entity.get("entity_id") == entity_id:
                return entity.get("provenance")
        return None

    def enrich_response(self, response: dict[str, Any], entity_ids: list[str]) -> dict[str, Any]:
        provenance_list = []
        for eid in entity_ids:
            prov = self.get_provenance(eid)
            if prov:
                provenance_list.append({"entity_id": eid, **prov})
        response["provenance"] = provenance_list
        return response

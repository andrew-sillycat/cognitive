import re
from typing import Any

from src.core.ontology.loader import OntologyLoader
from src.core.ontology.projector import OntologyProjector
from src.workers.celery_app import celery_app

INTERVAL_RE = re.compile(r"(\d+)(d|h|m)")

INTERVAL_SECONDS = {"d": 86400, "h": 3600, "m": 60}


def parse_interval(interval: str) -> int:
    m = INTERVAL_RE.match(interval)
    if not m:
        return 86400
    return int(m.group(1)) * INTERVAL_SECONDS[m.group(2)]


class Scheduler:
    def __init__(self, domain: str = "auto_retail"):
        self.domain = domain
        self._loader = OntologyLoader()

    def generate_schedule(self) -> list[dict[str, Any]]:
        ontology = self._loader.load(self.domain)
        projector = OntologyProjector(ontology)
        tasks = []

        for entity_type in ontology.entity_types:
            view = projector.scheduler_view(entity_type)
            for source in view.sources:
                interval = self._min_interval(view.freshness_rules)
                tasks.append({
                    "entity_type": entity_type,
                    "source": source,
                    "interval_seconds": interval,
                    "priority": self._max_priority(view.freshness_rules),
                })

        return tasks

    def _min_interval(self, rules: dict[str, dict[str, str]]) -> int:
        if not rules:
            return 86400
        intervals = [parse_interval(r["interval"]) for r in rules.values()]
        return min(intervals)

    def _max_priority(self, rules: dict[str, dict[str, str]]) -> str:
        priorities = {"critical": 0, "high": 1, "normal": 2, "low": 3}
        best = "low"
        for r in rules.values():
            p = r.get("priority", "normal")
            if priorities.get(p, 3) < priorities.get(best, 3):
                best = p
        return best


@celery_app.task(name="harvest.schedule_tick")
def schedule_tick(domain: str = "auto_retail") -> list[dict[str, Any]]:
    scheduler = Scheduler(domain)
    return scheduler.generate_schedule()

"""PCA (Proposed Course of Action) ContextEngine runtime.

This module is the migration boundary for the current EventRouting runtime.
The migrated implementation remains a domain package under ``runtime`` and
is loaded without importing EventRouting's repository or its mutable working
tree.  The package exposes the same capability contract used by EventRouting:
document evidence selection, ActionClaim/WorkItem compilation, graph recall,
responsibility ledgers, proof/role adjudication, validation and summary
projection.

The runtime deliberately keeps model credentials and evaluation Gold outside
the generated artifact.  A caller supplies an OpenAI-compatible model client
or an environment file at execution time. PCA ends at the released routing
proposal; downstream execution and feedback are outside this adapter.
"""

from __future__ import annotations

from contextlib import contextmanager
import importlib
import json
import os
from pathlib import Path
import sys
import tempfile
from typing import Any, Iterable, Iterator, Mapping

from .model_projection import project_pca_result
from ...routing import RoutingCaseStore


PACKAGE_ROOT = Path(__file__).resolve().parent
_DEPLOYMENT_ROOT = os.environ.get("COGNITIVE_RUNTIME_PACKAGE_ROOT")
PROJECT_ROOT = Path(_DEPLOYMENT_ROOT).resolve() if _DEPLOYMENT_ROOT else PACKAGE_ROOT.parents[2]
# Keep the migrated domain data/code outside ``context_engine``.  The generic
# ContextEngine boundary must never accidentally discover EventRouting's
# domain files while scanning its own implementation tree.
RUNTIME_ROOT = PROJECT_ROOT if _DEPLOYMENT_ROOT else PROJECT_ROOT / "pca_runtime"
SCRIPTS_ROOT = RUNTIME_ROOT / "scripts"
DATA_ROOT = RUNTIME_ROOT if _DEPLOYMENT_ROOT else RUNTIME_ROOT / "data"
KNOWLEDGE_ROOT = DATA_ROOT / "knowledge"
CONFIG_PATH = DATA_ROOT / "config" / "runtime.json"
PROCEDURE_QUALIFIER_PATH = (
    (PROJECT_ROOT / "ontology" / "procedure_qualifiers.json")
    if _DEPLOYMENT_ROOT else (
        PROJECT_ROOT / "runtime" / "data" / "industries" / "pca-context-engine"
        / "ontology" / "procedure_qualifiers.json"
    )
)


@contextmanager
def _script_import_path() -> Iterator[None]:
    """Expose the migrated flat script bundle while importing it.

    EventRouting's scripts intentionally use flat imports because they were
    originally executed as a Skill directory.  Keeping the source unchanged
    makes this migration auditable; the context manager confines that legacy
    import convention to this adapter and restores ``sys.path`` afterwards.
    """

    value = str(SCRIPTS_ROOT)
    inserted = value not in sys.path
    if inserted:
        sys.path.insert(0, value)
    try:
        yield
    finally:
        if inserted:
            try:
                sys.path.remove(value)
            except ValueError:
                pass


class PCAContextEngine:
    """Run the migrated EventRouting capability as a PCA ContextEngine.

    ``run_case`` is the full current EventRouting chain and is the preferred
    path for evaluation.  ``route_document`` is a small convenience for an
    integration that only has a DocumentPackage text payload.
    """

    engine_id = "pca-context-engine"
    capability_revision = "pca-runtime/2026-09-04.1"

    def __init__(
        self,
        *,
        data_root: str | Path | None = None,
        env_path: str | Path | None = None,
        provider: str | None = None,
        model: str | None = None,
        co_model: str | None = None,
        graph_rag_mode: str = "graph_fts",
        case_db_path: str | Path = ":memory:",
        knowledge_index_path: str | Path | None = None,
        procedure_qualifier_catalog: Mapping[str, Any] | None = None,
        procedure_qualifier_mode: str | None = None,
        candidate_ranking_mode: str | None = None,
    ) -> None:
        self.data_root = Path(data_root or DATA_ROOT).resolve()
        self.knowledge_root = self.data_root / "knowledge"
        self.env_path = Path(env_path).resolve() if env_path else None
        self.provider = provider
        self.model_name = model
        self.co_model_name = co_model
        self.graph_rag_mode = graph_rag_mode
        if procedure_qualifier_catalog is None and PROCEDURE_QUALIFIER_PATH.is_file():
            loaded_catalog = json.loads(PROCEDURE_QUALIFIER_PATH.read_text(encoding="utf-8"))
        else:
            loaded_catalog = dict(procedure_qualifier_catalog or {})
        if not isinstance(loaded_catalog, Mapping):
            raise TypeError("procedure_qualifier_catalog must be an object")
        self.procedure_qualifier_catalog = dict(loaded_catalog)
        self.procedure_qualifier_mode = str(
            procedure_qualifier_mode
            or self.procedure_qualifier_catalog.get("default_mode")
            or "off"
        ).strip().lower()
        self.case_store = RoutingCaseStore(case_db_path)
        with _script_import_path():
            self._runtime = importlib.import_module("routing_runtime")
            self._knowledge_gateway = importlib.import_module("knowledge_gateway")
            self._model_client = importlib.import_module("model_client")
            self._embedding_client = importlib.import_module("embedding_client")
        # These globals are only compatibility defaults for the migrated flat
        # runtime.  Every evaluation call still passes the data directory and
        # store explicitly.
        self._runtime.DATA_DIR = self.knowledge_root
        self._runtime.CONFIG_PATH = self.data_root / "config" / "runtime.json"
        self._runtime.ENV_PATH = self.env_path or self._runtime.ENV_PATH
        if self.env_path is not None:
            # GraphRAG's optional vector channel resolves its own default env
            # path. Keep it on the same execution-time credential boundary as
            # the chat client without copying secrets into the bundle.
            self._model_client.DEFAULT_ENV_PATH = self.env_path
            self._embedding_client.DEFAULT_ENV_PATH = self.env_path
        self.store = self._knowledge_gateway.KnowledgeSpace(
            self.knowledge_root,
            graph_rag_mode=graph_rag_mode,
        )
        if knowledge_index_path is not None:
            # Derived indexes are writable deployment state, not release data.
            index_path = Path(knowledge_index_path).resolve()
            self.store.graph_rag.db_path = index_path
            if self.store.graph_rag.graph_backend == "ladybug":
                self.store.graph_rag.graph_db_path = index_path.parent / "runtime.lbdb"
                self.store.graph_rag.ladybug = self.store.graph_rag.ladybug.__class__(
                    self.store.graph_rag.graph_db_path
                )
        if candidate_ranking_mode is not None:
            mode = str(candidate_ranking_mode).strip().lower()
            if mode not in {"off", "rrf_evidence"}:
                raise ValueError(
                    "candidate_ranking_mode must be 'off' or 'rrf_evidence'"
                )
            ranking_config = dict(self.store.runtime_config.get("candidate_ranking") or {})
            ranking_config["enabled"] = mode != "off"
            ranking_config["mode"] = mode
            self.store.runtime_config["candidate_ranking"] = ranking_config

    def initialize_indexes(self, *, force: bool = False) -> dict[str, Any]:
        """Load the release snapshot or build the SQLite/Ladybug indexes."""

        if not self.store.graph_rag_config.get("enabled", True):
            status = {
                "status": "disabled",
                "reason": "runtime_config.graph_rag.enabled=false",
            }
        elif force:
            if "vector" not in set(self.store.graph_rag_config.get("channels") or ()):
                self.store.graph_rag.vector_config["enabled"] = False
            self.store.graph_rag.build()
            status = self.store.graph_rag.status(rebuilt=True)
        else:
            if "vector" not in set(self.store.graph_rag_config.get("channels") or ()):
                self.store.graph_rag.vector_config["enabled"] = False
            status = self.store.graph_rag.ensure()
        self.store._graph_rag_status = dict(status)
        return dict(status)

    @property
    def knowledge_fingerprint(self) -> str:
        return str(self.store.fingerprint)

    @property
    def runtime_root(self) -> Path:
        return RUNTIME_ROOT

    @property
    def knowledge_revisions(self) -> Mapping[str, Any]:
        return dict(self.store.revisions)

    @property
    def runtime_module(self) -> Any:
        """Expose the migrated module for advanced evaluation tooling."""

        return self._runtime

    def model_client(self, *, model: str | None = None, co: bool = False) -> Any:
        """Create a model client using execution-time credentials."""

        selected = model or (self.co_model_name if co else None) or self.model_name
        with _script_import_path():
            return self._model_client.OpenAICompatClient(
                env_path=self.env_path,
                provider=self.provider,
                model=selected,
            )

    def run_case(
        self,
        case: Mapping[str, Any] | str | Path,
        *,
        model: Any | None = None,
        co_model: Any | None = None,
        threshold: int = 12,
        work_item_route_threshold: int = 4,
        extraction_ir_mode: str | None = None,
        v6_lead_projection: bool = False,
        action_profile_prompt: bool = False,
        fact_snapshot_dir: str | Path | None = None,
        fact_snapshot_mode: str = "off",
        assignment_events: Iterable[Mapping[str, Any]] | None = None,
        official_form_candidates: Iterable[Mapping[str, Any]] | None = None,
        responsibility_data_plane_mode: str | None = None,
        answer_requires_closed_proof: bool | None = None,
        source_side_candidate_mode: str | None = None,
        source_document_proof_mode: str | None = None,
    ) -> dict[str, Any]:
        """Execute the full migrated EventRouting runtime for one case."""

        temporary: Path | None = None
        source_payload: dict[str, Any]
        if isinstance(case, (str, Path)):
            source_path = Path(case).resolve()
            source_payload = json.loads(source_path.read_text(encoding="utf-8"))
            if assignment_events is not None:
                source_payload["assignment_events"] = [
                    dict(row) for row in assignment_events
                    if isinstance(row, Mapping)
                ]
            if official_form_candidates is not None:
                source_payload["official_form_candidates"] = [
                    dict(row) for row in official_form_candidates
                    if isinstance(row, Mapping)
                ]
            if assignment_events is not None or official_form_candidates is not None:
                handle = tempfile.NamedTemporaryFile(
                    prefix="pca-case-events-",
                    suffix=".source.json",
                    mode="w",
                    encoding="utf-8",
                    delete=False,
                )
                temporary = Path(handle.name)
                try:
                    json.dump(source_payload, handle, ensure_ascii=False)
                finally:
                    handle.close()
                source_path = temporary
        elif isinstance(case, Mapping):
            source_payload = dict(case)
            if assignment_events is not None:
                source_payload["assignment_events"] = [
                    dict(row) for row in assignment_events
                    if isinstance(row, Mapping)
                ]
            if official_form_candidates is not None:
                source_payload["official_form_candidates"] = [
                    dict(row) for row in official_form_candidates
                    if isinstance(row, Mapping)
                ]
            handle = tempfile.NamedTemporaryFile(
                prefix="pca-case-",
                suffix=".source.json",
                mode="w",
                encoding="utf-8",
                delete=False,
            )
            temporary = Path(handle.name)
            try:
                json.dump(source_payload, handle, ensure_ascii=False)
            finally:
                handle.close()
            source_path = temporary
        else:
            raise TypeError("case must be a source path or mapping")

        case_id = str(source_payload.get("case_id") or source_path.stem.removesuffix(".source")).strip()
        document_ids = [
            str(row.get("file_id") or row.get("id") or "").strip()
            for row in source_payload.get("files") or []
            if isinstance(row, Mapping) and str(row.get("file_id") or row.get("id") or "").strip()
        ]
        if not document_ids:
            document_ids = [f"document:{case_id}"]
        self.case_store.start(
            case_id,
            source_document_ids=tuple(document_ids),
            knowledge_revision=self.knowledge_fingerprint,
            runtime_revision=self.capability_revision,
            payload={"source_kind": "document_case", "source_path": str(source_path)},
        )

        stage_targets = {
            ("01", "passed"): "evidence_ready",
            ("03", "passed"): "matter_compiled",
            ("04", "running"): "reasoning",
            ("06", "running"): "adjudicating",
            ("08", "passed"): "proof_checked",
            ("08", "review"): "proof_checked",
        }

        def persist_runtime_event(event: Mapping[str, Any]) -> None:
            self.case_store.record_runtime_event(case_id, event)
            target = stage_targets.get((str(event.get("stage") or ""), str(event.get("status") or "")))
            if not target:
                return
            current = self.case_store.get(case_id).current_state
            if current != target:
                self.case_store.transition(
                    case_id,
                    target,
                    event_type=f"case.{target}",
                    payload={"runtime_stage": event.get("stage"), "label": event.get("label")},
                )

        active_model = model or self.model_client()
        active_co_model = co_model
        if active_co_model is None and self.co_model_name and self.co_model_name != self.model_name:
            active_co_model = self.model_client(co=True)
        snapshot_dir = Path(fact_snapshot_dir).resolve() if fact_snapshot_dir else None
        try:
            with _script_import_path(), self._runtime.topology_event_sink(persist_runtime_event):
                try:
                    result = self._runtime.run_case(
                        source_path=source_path,
                        model=active_model,
                        co_model=active_co_model,
                        store=self.store,
                        threshold=max(0, int(threshold)),
                        work_item_route_threshold=max(0, int(work_item_route_threshold)),
                        extraction_ir_mode=extraction_ir_mode,
                        v6_lead_projection=bool(v6_lead_projection),
                        action_profile_prompt=bool(action_profile_prompt),
                        fact_snapshot_dir=snapshot_dir,
                        fact_snapshot_mode=fact_snapshot_mode,
                        procedure_qualifier_catalog=self.procedure_qualifier_catalog,
                        procedure_qualifier_mode=self.procedure_qualifier_mode,
                        responsibility_data_plane_mode=responsibility_data_plane_mode,
                        answer_requires_closed_proof=answer_requires_closed_proof,
                        source_side_candidate_mode=source_side_candidate_mode,
                        source_document_proof_mode=source_document_proof_mode,
                    )
                except Exception as exc:
                    current = self.case_store.get(case_id).current_state
                    if current != "failed":
                        self.case_store.transition(
                            case_id,
                            "failed",
                            event_type="case.failed",
                            payload={"error_type": type(exc).__name__, "error": str(exc)},
                        )
                    raise
        finally:
            if temporary is not None:
                temporary.unlink(missing_ok=True)
        result.setdefault("pca_context_engine", {})
        result["pca_context_engine"].update(
            {
                "engine_id": self.engine_id,
                "capability_revision": self.capability_revision,
                "knowledge_fingerprint": self.knowledge_fingerprint,
                "knowledge_revisions": self.knowledge_revisions,
                "runtime_bundle": "pca-runtime",
                "procedure_qualifier_revision": str(
                    self.procedure_qualifier_catalog.get("revision") or ""
                ),
                "procedure_qualifier_mode": self.procedure_qualifier_mode,
            }
        )
        # Compile the domain output first to obtain stable matter/work-item ids,
        # then persist the terminal case state and bind the final proposal to it.
        draft_model = project_pca_result(result, revision=self.capability_revision)
        draft_case = draft_model["routing_case"]
        draft_proposal = draft_model["pca_proposal"]
        current = self.case_store.get(case_id).current_state
        for state in ("evidence_ready", "matter_compiled", "reasoning", "adjudicating", "proof_checked"):
            if current == state:
                continue
            ordering = ["received", "evidence_ready", "matter_compiled", "reasoning", "adjudicating", "proof_checked"]
            if ordering.index(current) < ordering.index(state):
                self.case_store.transition(case_id, state, event_type=f"case.{state}")
                current = state
        final_state = "review_required" if draft_proposal["status"] == "review" else "proposed"
        routing_case = self.case_store.transition(
            case_id,
            final_state,
            event_type="review.required" if final_state == "review_required" else "proposal.created",
            responsibility_matter_ids=tuple(draft_case.get("responsibility_matter_ids") or ()),
            work_item_ids=tuple(draft_case.get("work_item_ids") or ()),
            proposal_id=str(draft_proposal["id"]),
            payload={"route_id": draft_proposal["route_id"]},
        )
        result["pca_model"] = project_pca_result(
            result,
            routing_case=routing_case,
            revision=self.capability_revision,
        )
        return result

    def route_document(
        self,
        document_text: str,
        *,
        case_id: str = "pca-case-001",
        document_package: Mapping[str, Any] | None = None,
        model: Any | None = None,
        co_model: Any | None = None,
        **kwargs: Any,
    ) -> dict[str, Any]:
        """Run the public document-facing route operation.

        This uses the migrated module's full route path and does not expose
        EventRouting's source checkout.  ``run_case`` remains the richer path
        when a benchmark source package (attachments and provenance included)
        is available.
        """

        payload = dict(document_package or {})
        document = dict(payload.get("document") or {})
        source_content = dict(payload.get("source_content") or {})
        source_content["primary_text"] = document_text
        payload.update({
            "schema_version": "pca-document-case/2.0",
            "case_id": case_id,
            "document": document,
            "source_content": source_content,
            "files": list(payload.get("files") or []),
        })
        return self.run_case(payload, model=model, co_model=co_model, **kwargs)


__all__ = [
    "PCAContextEngine",
    "DATA_ROOT",
    "KNOWLEDGE_ROOT",
    "PACKAGE_ROOT",
    "PROCEDURE_QUALIFIER_PATH",
]

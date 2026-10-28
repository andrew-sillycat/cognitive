"""Minimal MCP stdio server for running a CognitiveFactory artifact in DSH.

Start it from the CognitiveFactory root:

    PYTHONPATH=. python3 -m context_engine.adapters.deepseek_harness.server \
      --artifact /path/to/pca-context-engine.json

stdout is reserved for newline-delimited JSON-RPC.  Diagnostics belong on
stderr so the DeepSeek Harness MCP client can parse the stream safely.
"""

from __future__ import annotations

import argparse
import json
import sys
from collections.abc import Mapping
from pathlib import Path
from typing import Any, Callable

from .package_loader import LoadedPackage, load_package
from .protocol import envelope, request_context
from .tool_manifest import tool_manifest
from .trace_sink import TraceSink


MCP_PROTOCOL_VERSION = "2025-06-18"


def _send(message: Mapping[str, Any]) -> None:
    sys.stdout.write(json.dumps(dict(message), ensure_ascii=False, separators=(",", ":")) + "\n")
    sys.stdout.flush()


def _text_result(payload: Mapping[str, Any]) -> dict[str, Any]:
    value = dict(payload)
    return {
        "content": [{"type": "text", "text": json.dumps(value, ensure_ascii=False, sort_keys=True)}],
        "structuredContent": value,
    }


class McpReferenceServer:
    def __init__(self, loaded: LoadedPackage, *, bootstrap_records: list[Mapping[str, Any]] | None = None) -> None:
        self.loaded = loaded
        self.trace_sink = TraceSink()
        for record in bootstrap_records or []:
            self.loaded.runtime.ingest(record)
        self._handlers: dict[str, Callable[[Mapping[str, Any]], Mapping[str, Any]]] = {
            "context_get": self.context_get,
            "reasoning_run": self.reasoning_run,
            "reasoning_explain": self.reasoning_explain,
            "action_propose": self.action_propose,
            "trace_submit": self.trace_submit,
        }

    def _analyze(self, arguments: Mapping[str, Any], *, explain: bool = False) -> dict[str, Any]:
        artifact = self.loaded.artifact
        if self.loaded.pca_runtime is not None and (
            arguments.get("source_case")
            or arguments.get("case")
            or arguments.get("source_case_path")
            or arguments.get("document_text")
        ):
            case = arguments.get("source_case") or arguments.get("case")
            if case is None and arguments.get("source_case_path"):
                case = str(arguments["source_case_path"])
            if case is None:
                case = {
                    "schema_version": "pca-document-case/2.0",
                    "case_id": str(arguments.get("case_id") or "pca-mcp-case"),
                    "document": dict(arguments.get("document") or {}),
                    "source_content": {"primary_text": str(arguments.get("document_text") or "")},
                    "files": [],
                }
            result = self.loaded.pca_runtime.run_case(
                case,
                fact_snapshot_mode=str(arguments.get("fact_snapshot_mode") or "off"),
                assignment_events=(
                    arguments.get("assignment_events")
                    if isinstance(arguments.get("assignment_events"), list)
                    else None
                ),
                responsibility_data_plane_mode=(
                    str(arguments.get("responsibility_data_plane_mode") or "").strip() or None
                ),
                answer_requires_closed_proof=(
                    bool(arguments.get("answer_requires_closed_proof"))
                    if "answer_requires_closed_proof" in arguments
                    else None
                ),
                source_document_proof_mode=(
                    str(arguments.get("source_document_proof_mode") or "").strip() or None
                ),
            )
            trace = (result.get("model_result") or {}).get("trace") or {}
            pca_model = result.get("pca_model") or {}
            proposal = pca_model.get("pca_proposal") or {}
            return envelope(
                {
                    "status": "pca_reasoning_completed",
                    "result": result,
                    "proof": pca_model.get("role_assignments") or [],
                    "evidence_refs": proposal.get("evidence_refs") or [],
                    "action_proposals": [proposal] if proposal else [],
                    "artifact_id": artifact.artifact_id,
                    "artifact_digest": artifact.digest,
                    "knowledge_release": artifact.knowledge_release,
                    "permission_context": {"source": "reference-sidecar", "trusted": False},
                },
                trace_ref=str(trace.get("trace_id") or "") or None,
            )
        if self.loaded.pca_runtime is not None:
            case_id = str(arguments.get("case_id") or "").strip()
            if not case_id:
                raise ValueError("PCA tools require source_case, source_case_path, document_text, or case_id")
            routing_case = self.loaded.pca_runtime.case_store.get(case_id)
            return envelope({
                "status": "pca_context_ready",
                "result": {"pca_model": {"routing_case": routing_case.to_dict()}},
                "proof": [],
                "evidence_refs": [],
                "action_proposals": [],
                "artifact_id": artifact.artifact_id,
                "artifact_digest": artifact.digest,
                "knowledge_release": artifact.knowledge_release,
                "permission_context": {"source": "reference-sidecar", "trusted": False},
            })
        request = request_context(
            arguments,
            artifact_id=artifact.artifact_id,
            artifact_digest=artifact.digest,
            knowledge_release=artifact.knowledge_release,
        )
        result = self.loaded.runtime.analyze(
            request["journey_id"],
            runtime=request["runtime"],
            observation=request["observation"],
            state=request["state"] or None,
            disclosure_level=request["disclosure_level"],
            include_trace=True,
            explain=explain,
            audit=True,
        )
        trace = result.get("audit_trace") or {}
        trace_ref = trace.get("trace_id")
        return envelope(
            {
                "status": "context_ready",
                "result": result,
                "proof": [],
                "evidence_refs": [],
                "action_proposals": [],
                "artifact_id": artifact.artifact_id,
                "artifact_digest": artifact.digest,
                "knowledge_release": artifact.knowledge_release,
                "session_id": request["session_id"],
                "permission_context": request["permission_context"],
            },
            trace_ref=trace_ref,
        )

    def context_get(self, arguments: Mapping[str, Any]) -> Mapping[str, Any]:
        result = self._analyze(arguments)
        runtime_result = result["result"]
        context = runtime_result.get("pca_model") or runtime_result.get("context", {})
        return {"context": context, **{key: value for key, value in result.items() if key != "result"}}

    def reasoning_run(self, arguments: Mapping[str, Any]) -> Mapping[str, Any]:
        return self._analyze(arguments)

    def reasoning_explain(self, arguments: Mapping[str, Any]) -> Mapping[str, Any]:
        result = self._analyze(arguments, explain=True)
        return {"explanation": result["result"], **{key: value for key, value in result.items() if key != "result"}}

    def action_propose(self, arguments: Mapping[str, Any]) -> Mapping[str, Any]:
        if not isinstance(arguments, Mapping):
            raise TypeError("tool arguments must be an object")
        proposal = arguments.get("proposal")
        # The model cannot self-assert authentication or permissions.  This
        # reference sidecar has no trusted identity provider, so guard
        # evaluation deliberately runs in the unauthenticated context.  A
        # production Harness plugin must inject verified claims here.
        runtime = {"authenticated": False}
        item = self.loaded.runtime.propose_action(proposal)
        decision = self.loaded.runtime.guardrails.evaluate(item, runtime)
        return envelope({
            "status": "proposal_evaluated",
            "proposal": item.to_dict(),
            "guard": decision.to_dict(),
            "permission_context": {"source": "reference-sidecar", "trusted": False},
        })

    def trace_submit(self, arguments: Mapping[str, Any]) -> Mapping[str, Any]:
        if not isinstance(arguments, Mapping):
            raise TypeError("tool arguments must be an object")
        return envelope(self.trace_sink.submit(arguments.get("trace") or {}))

    def dispatch(self, name: str, arguments: Mapping[str, Any]) -> Mapping[str, Any]:
        try:
            handler = self._handlers[name]
        except KeyError as exc:
            raise ValueError("unknown tool: %s" % name) from exc
        return handler(arguments)

    def serve(self) -> None:
        for line in sys.stdin:
            if not line.strip():
                continue
            request_id: Any = None
            try:
                request = json.loads(line)
                if not isinstance(request, Mapping):
                    raise ValueError("request must be an object")
                request_id = request.get("id")
                method = request.get("method")
                params = request.get("params") or {}
                if method == "initialize":
                    result = {
                        "protocolVersion": params.get("protocolVersion", MCP_PROTOCOL_VERSION),
                        "capabilities": {"tools": {"listChanged": False}},
                        "serverInfo": {"name": "cognitivefactory-runtime", "version": "0.1.0"},
                    }
                elif method == "notifications/initialized":
                    continue
                elif method == "tools/list":
                    result = {"tools": tool_manifest()}
                elif method == "tools/call":
                    name = str(params.get("name") or "")
                    result = _text_result(self.dispatch(name, params.get("arguments") or {}))
                elif method == "ping":
                    result = {}
                else:
                    if request_id is None:
                        continue
                    raise ValueError("unsupported MCP method: %s" % method)
                if request_id is not None:
                    _send({"jsonrpc": "2.0", "id": request_id, "result": result})
            except Exception as exc:
                if request_id is not None:
                    _send({"jsonrpc": "2.0", "id": request_id, "error": {"code": -32000, "message": str(exc)}})


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="CognitiveFactory MCP stdio reference adapter")
    parser.add_argument("--artifact", required=True, help="path to a CognitiveFactory artifact JSON")
    parser.add_argument(
        "--bootstrap",
        help="optional development fixture JSON containing source records; never part of the artifact",
    )
    parser.add_argument("--env-path", help="execution-time model environment file for PCA artifacts")
    parser.add_argument("--provider", help="model provider for PCA artifacts")
    parser.add_argument("--model", help="model name for PCA artifacts")
    parser.add_argument("--co-model", help="optional co-adjudication model for PCA artifacts")
    parser.add_argument(
        "--case-db-path",
        help="durable PCA RoutingCase SQLite path; defaults to COGNITIVE_SQLITE_PATH or :memory:",
    )
    args = parser.parse_args(argv)
    try:
        loaded = load_package(
            args.artifact,
            env_path=args.env_path,
            provider=args.provider,
            model=args.model,
            co_model=args.co_model,
            case_db_path=args.case_db_path,
        )
        bootstrap_records: list[Mapping[str, Any]] = []
        if args.bootstrap:
            payload = json.loads(Path(args.bootstrap).read_text(encoding="utf-8"))
            rows = payload.get("records", payload) if isinstance(payload, Mapping) else payload
            if isinstance(rows, Mapping):
                rows = [rows]
            if not isinstance(rows, list) or not all(isinstance(row, Mapping) for row in rows):
                raise ValueError("bootstrap must contain a JSON array of source records")
            bootstrap_records = [dict(row) for row in rows]
        McpReferenceServer(loaded, bootstrap_records=bootstrap_records).serve()
    except Exception as exc:
        print("cognitivefactory-mcp: %s" % exc, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())


__all__ = ["McpReferenceServer", "main"]

# PCA ContextEngine runtime bundle

This directory is the migrated execution bundle from
`EventRouting/runtime/skills/route-futian-document` and its governed runtime
data. It is intentionally outside `context_engine/`: the generic Factory must
not accidentally load a government-routing ABox while importing its own
engine modules.

## Included capability

The bundle contains the current EventRouting chain:

1. governed document/file selection and evidence compilation;
2. LLM responsibility fact extraction with ActionClaim and WorkItem repair;
3. complexity routing and responsibility-group preservation;
4. ontology/graph/FTS recall and the proof-v2 authority-function index;
5. responsibility evidence ledgers and bounded qualification;
6. lead/co adjudication, document-role projection and co-release policy;
7. role invariants, evidence validation, responsibility matrix and summary;
8. topology trace, usage accounting and replay-compatible result envelopes.

The Python scripts and the SOP Skills are migrated as one bundle and loaded
only through `context_engine.adapters.pca.PCAContextEngine`. The canonical SOP
files are under `skills/`, with `skills/manifest.json` binding each Skill to its
stage and contract. The pack manifest records the bundle revision and a content
SHA-256. Source cases, hidden references, credentials and external action
handles are not included.

The bundle uses JSON as the authority source and keeps a rebuildable SQLite /
FTS / optional `sqlite-vec` projection for incremental knowledge growth. A
published package carries the immutable baseline indexes under `indexes/`:
`knowledge.sqlite` for lexical/vector retrieval and `runtime.lbdb` for the
embedded LadybugDB graph. Ladybug is an in-process database, not a separate
server. At startup the bootstrap seeds the external, writable state copy from
that snapshot; the package directory is never modified. Graph traversal uses
Ladybug, while lexical/vector retrieval continues to use the SQLite sidecar.
Retrieval results remain candidates, not automatic responsibility proofs.

Evaluation and release are separate from bundle loading. A release report must
cover the complete suite, carry a current OA/dispatch/meeting or equivalent
source-authority signal for every case, and pass the whole-suite business-exact
threshold. Production additionally requires official labels; provisional Gold
is diagnostic only. Partial `--case`/`--offset`/`--limit` runs cannot release.

## Source-side candidate projection

`routing_facts.source_side_enrichment` can be consumed as a governed candidate
recall layer. A candidate must point back to visible source text and bind to a
unique `WorkItem`; it never becomes a lead/co role by itself. The runtime
default is `shadow`, which records coverage without changing the adjudication
packet. Use `source_side_candidate_mode="on"` (or the evaluation CLI switch
`--source-side-candidate-mode on`) only for a controlled A/B experiment; use
`off` as the control.

## Source-document lead proof (A/B)

The runtime also exposes `source_document_proof_mode`. In `shadow` (the
default), it reports E1 source-document lead proofs without changing the
decision. In `on`, and only with the responsibility data plane in `active`, a
source fact may be projected as a deterministic lead claim when it is bound to
the same WorkItem, points to visible evidence, and explicitly states
`牵头`/`主办`/`负责`/`具体实施`. The same contract accepts a governed
`current_office_routing` source row only when its subject and role predicate are
visible in the current document and bound to one WorkItem. OA/督办/交办/会签 proofs remain higher precedence; co mentions
are never closed by this channel. This path is deliberately opt-in so a
source-only A/B run can measure the effect without changing the production
default.

Input shape example: `runtime/data/industries/pca-context-engine/eval/fixtures/source-document-lead.example.json`.

无 `WorkItem ID` 的事件示例见
`runtime/data/industries/pca-context-engine/eval/fixtures/assignment-events-idless.example.json`。

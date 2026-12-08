-- Cognitive kernel PostgreSQL schema.
-- Source of truth: docs/specs/cognitive-kernel/02-architecture.md §3.1 and §3.2.
-- Every statement is idempotent so Migrate can run on startup and in CI.

CREATE EXTENSION IF NOT EXISTS age;
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS btree_gist;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM ag_catalog.ag_graph WHERE name = 'onto_graph') THEN
        PERFORM ag_catalog.create_graph('onto_graph');
    END IF;
END
$$;

-- ---------------------------------------------------------------------------
-- §3.1 TBox object-level version control (4 JSONB tables)
-- ---------------------------------------------------------------------------

-- 1. Content-addressed pool of objects/components.
CREATE TABLE IF NOT EXISTS semantic_blobs (
    digest          TEXT PRIMARY KEY,
    kind            TEXT NOT NULL,
    object_id       TEXT NOT NULL,
    canonical_doc   JSONB NOT NULL,
    dep_refs        JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_semantic_blobs_kind_id ON semantic_blobs(kind, object_id);
CREATE INDEX IF NOT EXISTS idx_semantic_blobs_deps_gin ON semantic_blobs USING GIN (dep_refs);

-- 2. Merkle commit DAG for concurrent agent branches and overlays.
CREATE TABLE IF NOT EXISTS semantic_commits (
    commit_id        TEXT PRIMARY KEY,
    pack_id          TEXT NOT NULL,
    parent_ids       JSONB NOT NULL DEFAULT '[]'::jsonb,
    base_release_id  TEXT,
    tree_map         JSONB NOT NULL,
    author_id        TEXT NOT NULL,
    author_kind      TEXT NOT NULL CHECK (author_kind IN ('agent', 'human')),
    message          TEXT NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_semantic_commits_pack ON semantic_commits(pack_id, created_at DESC);

-- 3. Immutable release: the only unit allowed to drive production evaluation.
CREATE TABLE IF NOT EXISTS semantic_releases (
    release_id           TEXT PRIMARY KEY,
    pack_id              TEXT NOT NULL,
    version              TEXT NOT NULL,
    commit_id            TEXT NOT NULL REFERENCES semantic_commits(commit_id),
    base_release_id      TEXT,
    merged_tree_map      JSONB NOT NULL,
    root_digest          TEXT NOT NULL,
    risk_tier            TEXT NOT NULL CHECK (risk_tier IN ('L1_ASSIST', 'L2_OPERATIONAL', 'L3_HIGH_RISK_DECISION')),
    compile_gate_report  JSONB NOT NULL,
    sandbox_report_id    TEXT,
    approved_by_human    TEXT NOT NULL,
    ed25519_key_id       TEXT NOT NULL,
    ed25519_sig          TEXT NOT NULL,
    released_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. Branch and activation-channel pointers with optimistic-lock CAS.
CREATE TABLE IF NOT EXISTS semantic_refs (
    scope       TEXT NOT NULL,
    ref_name    TEXT NOT NULL,
    target_id   TEXT NOT NULL,
    revision    BIGINT NOT NULL DEFAULT 1,
    updated_by  TEXT NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (scope, ref_name)
);

-- ---------------------------------------------------------------------------
-- §3.2 Write-side intermediate state (6 tables)
-- Access rule: only the admission verifier, transition guard, in-tx projector,
-- bitemporal rebuild and seal exporter may read fact_assertions/object_heads.
-- ---------------------------------------------------------------------------

-- 5. Case ledger, decoupled from long-lived subject state.
CREATE TABLE IF NOT EXISTS case_ledger (
    case_id               TEXT PRIMARY KEY,
    tenant_id             TEXT NOT NULL,
    carrier_ref           TEXT,
    release_ref           TEXT NOT NULL REFERENCES semantic_releases(release_id),
    subject_object_ref    TEXT NOT NULL,
    status                TEXT NOT NULL CHECK (status IN ('open', 'in_review', 'returned_for_evidence', 'approved', 'sealed')),
    source_read_closure   JSONB NOT NULL DEFAULT '[]'::jsonb,
    cards                 JSONB NOT NULL DEFAULT '{}'::jsonb,
    pending_draft_count   INT NOT NULL DEFAULT 0,
    latest_seal_digest    TEXT,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_case_ledger_tenant_carrier ON case_ledger(tenant_id, carrier_ref);

-- 6. ABox instance revision head and three-track state anchor.
CREATE TABLE IF NOT EXISTS object_heads (
    tenant_id              TEXT NOT NULL,
    graph_scope            TEXT NOT NULL,
    subject_ref            TEXT NOT NULL,
    entity_type            TEXT NOT NULL,
    instance_rev           BIGINT NOT NULL DEFAULT 1,
    last_tx_seq            BIGINT NOT NULL,
    schema_digest          TEXT NOT NULL,
    governed_release_ref   TEXT NOT NULL,
    business_state         TEXT,
    previous_state         TEXT,
    state_entered_at       TIMESTAMPTZ,
    last_transition_event  TEXT,
    epistemic_state        TEXT NOT NULL CHECK (epistemic_state IN ('DRAFT_CANDIDATE', 'ADOPTED', 'CONTESTED', 'SUPERSEDED', 'REJECTED')),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, graph_scope, subject_ref)
);

-- 7. Bitemporal append-only triple/assertion ledger.
CREATE TABLE IF NOT EXISTS fact_assertions (
    tx_seq             BIGSERIAL PRIMARY KEY,
    assertion_id       TEXT NOT NULL UNIQUE,
    tenant_id          TEXT NOT NULL,
    case_id            TEXT NOT NULL REFERENCES case_ledger(case_id),
    subject_ref        TEXT NOT NULL,
    instance_rev       BIGINT NOT NULL,
    predicate_ref      TEXT NOT NULL,
    object_value       JSONB NOT NULL,
    value_kind         TEXT NOT NULL CHECK (value_kind IN ('literal', 'ref', 'json', 'spatial')),
    origin_status      TEXT NOT NULL CHECK (origin_status IN ('FORMULA_COMPUTED', 'AI_DRAFT_PENDING', 'HUMAN_ADOPTED', 'HUMAN_AUTHORED', 'SUPERSEDED', 'REJECTED')),
    authority_kind     TEXT NOT NULL CHECK (authority_kind IN ('observation', 'analysis_adoption', 'customer_confirmation', 'write_approval')),
    actor_id           TEXT NOT NULL,
    actor_role         TEXT NOT NULL,
    card_id            TEXT,
    confidence         NUMERIC(5,4),
    valid_from         TIMESTAMPTZ NOT NULL,
    valid_to           TIMESTAMPTZ,
    valid_range        TSTZRANGE GENERATED ALWAYS AS (tstzrange(valid_from, valid_to, '[)')) STORED,
    recorded_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    supersedes_id      TEXT,
    evidence_anchors   JSONB NOT NULL,
    release_ref        TEXT NOT NULL,
    content_digest     TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_fact_assertions_case_subj ON fact_assertions(tenant_id, case_id, subject_ref, predicate_ref, tx_seq DESC);
CREATE INDEX IF NOT EXISTS idx_fact_assertions_bitemporal_gist ON fact_assertions USING GIST (tenant_id, subject_ref, valid_range);
CREATE INDEX IF NOT EXISTS idx_fact_assertions_evidence_gin ON fact_assertions USING GIN (evidence_anchors);

-- 8. In-transaction spatial projection, joined with AGE vertices on subject_ref.
CREATE TABLE IF NOT EXISTS entity_spatial_projection (
    tenant_id       TEXT NOT NULL,
    graph_scope     TEXT NOT NULL,
    subject_ref     TEXT NOT NULL,
    feature_name    TEXT NOT NULL,
    instance_rev    BIGINT NOT NULL,
    geom            GEOGRAPHY(Geometry, 4326) NOT NULL,
    geojson         JSONB NOT NULL,
    h3_r7           TEXT,
    h3_r9           TEXT,
    h3_r11          TEXT,
    valid_from      TIMESTAMPTZ NOT NULL,
    valid_to        TIMESTAMPTZ,
    valid_range     TSTZRANGE GENERATED ALWAYS AS (tstzrange(valid_from, valid_to, '[)')) STORED,
    PRIMARY KEY (tenant_id, graph_scope, subject_ref, feature_name, valid_from)
);
CREATE INDEX IF NOT EXISTS idx_entity_spatial_geom_gist ON entity_spatial_projection USING GIST (geom);
CREATE INDEX IF NOT EXISTS idx_entity_spatial_temporal_gist ON entity_spatial_projection USING GIST (tenant_id, graph_scope, valid_range);
CREATE INDEX IF NOT EXISTS idx_entity_spatial_h3 ON entity_spatial_projection(tenant_id, h3_r9);

-- 9. High-frequency trajectory references (carrier=ref, shape=series_ref only).
CREATE TABLE IF NOT EXISTS spatial_trajectories (
    trajectory_id    TEXT NOT NULL,
    tenant_id        TEXT NOT NULL,
    subject_ref      TEXT NOT NULL,
    feature_name     TEXT NOT NULL,
    started_at       TIMESTAMPTZ NOT NULL,
    ended_at         TIMESTAMPTZ NOT NULL,
    track_zm         GEOMETRY(LineStringZM, 4326) NOT NULL,
    summary_metrics  JSONB NOT NULL DEFAULT '{}'::jsonb,
    PRIMARY KEY (tenant_id, trajectory_id, started_at)
) PARTITION BY RANGE (started_at);
CREATE INDEX IF NOT EXISTS idx_spatial_trajectories_gist ON spatial_trajectories USING GIST (track_zm);
-- A DEFAULT partition keeps writes working until time-sliced partitions are
-- provisioned; it must be split before a matching range partition is added.
CREATE TABLE IF NOT EXISTS spatial_trajectories_default PARTITION OF spatial_trajectories DEFAULT;

-- 10. Attributable gate and security audit events.
CREATE TABLE IF NOT EXISTS audit_events (
    event_seq       BIGSERIAL PRIMARY KEY,
    event_id        TEXT NOT NULL UNIQUE,
    tenant_id       TEXT NOT NULL,
    case_id         TEXT,
    release_ref     TEXT NOT NULL,
    event_kind      TEXT NOT NULL,
    actor_id        TEXT NOT NULL,
    actor_kind      TEXT NOT NULL CHECK (actor_kind IN ('agent', 'human', 'system')),
    target_ref      TEXT NOT NULL,
    decision        TEXT NOT NULL CHECK (decision IN ('allow', 'deny', 'degraded_review')),
    reason_code     TEXT NOT NULL,
    logic_refs      JSONB NOT NULL DEFAULT '[]'::jsonb,
    not_executed    BOOLEAN NOT NULL DEFAULT TRUE,
    detail          JSONB NOT NULL,
    ed25519_sig     TEXT NOT NULL,
    occurred_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_audit_events_case_kind ON audit_events(tenant_id, case_id, event_kind, event_seq DESC);

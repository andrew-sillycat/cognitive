# cognitive-rag GraphRAG 隔离服务设计规格

> 日期: 2026-07-19  
> 状态: Approved  
> 场景: 经济运行分析中的问数、问因、口径解释与报告主张审计  
> 来源: `cognitive-document/90-调研报告/2026-07-17-经济运行分析-客户拜访纪要与产品思考.md`

## 1. 决策记录

```yaml
decision:
  service: cognitive-rag
  topology: independent_service
  language: go
  deployment_zone: customer_approved_security_domain
  product_shape: graphrag_context_service
  output: ContextBundle
  final_answer_owner: cognitive_runtime
  indexed_scope: evidence_and_object_graph
  first_acceptance: economic_analysis_vertical_slice

rationale:
  - GraphRAG 只承担证据检索、对象关联和解释路径，不替代结构化事实库。
  - 独立服务隔离向量、检索图、Embedding 和供应商依赖，避免 CGo 进入 Cognitive 进程。
  - 公共 API 使用稳定业务 ID，RAGFlow、Qdrant、Milvus、Memgraph、Neo4j 等仅作为可替换 Provider。
  - 最终答案仍由 Cognitive 运行时中的获批 LLM 生成，符合现有 LLM 所有权边界。
  - 客户涉密企业数据留在获批安全域，跨域只输出经过权限裁剪的上下文。

architecture_exception:
  conflicts_with_current_constraint:
    file: cognitive-backend/CLAUDE.md
    constraints:
      - cmd/cognitive-server is the only resident Web entry.
      - starting an independent HTTP service is forbidden.
  approved_direction: independent_service
  prerequisite:
    - Before implementation, amend and approve the repository architecture constraint to allow cognitive-rag as the single explicit exception.
    - The exception is limited to the customer-domain GraphRAG context service and does not permit arbitrary new resident services.
    - If that constraint change is not approved, implementation must stop; silently embedding the service in cognitive-backend is not an acceptable reinterpretation of this design.
```

## 2. 目标与非目标

```yaml
goals:
  - 将文档证据块、经济对象、AnalysisClaim、事实引用、方法版本和发布关系投影成可重建的证据对象图。
  - 支持语义召回、关键词召回、对象解析、图扩展、路径排序和引用链组装。
  - 返回答案生成所需的事实引用、证据、口径、版本、路径、审核状态和风险提示。
  - 保证租户、密级、节点、边和路径级权限裁剪，不泄露敏感对象存在性。
  - 通过稳定 Port 和 Provider 能力协商支持未来更换向量库、图库和 Embedding 服务。
  - 以经济运行分析金标查询验证完整纵切，而不只验证服务骨架。

non_goals:
  - global_community_detection
  - community_summary_generation
  - graph_machine_learning
  - authoritative_fact_storage
  - deterministic_economic_calculation
  - autonomous_fact_write
  - candidate_or_report_approval
  - final_answer_generation
  - full_five_year_backfill
  - production_ocr
  - report_publication
  - direct_ragflow_access
  - cross_customer_sensitive_index
```

## 3. 权威边界

```yaml
authority:
  sources_of_truth:
    facts: cognitive_authoritative_fact_api
    ontology: cognitive_ontology_domain_release
    source_artifacts: approved_object_storage_or_customer_filesystem
    methodology_and_release: cognitive_authoritative_api
  rebuildable_projections:
    - evidence_metadata
    - evidence_content_index
    - vector_index
    - graphrag_retrieval_graph
    - retrieval_trace
  rules:
    - cognitive-rag never writes authoritative facts.
    - FactReference is a pointer to authority, not a copied source of truth.
    - A value fetched for one request may appear in ContextBundle but cannot become authoritative in cognitive-rag.
    - Provider internal IDs never become business IDs or public API fields.
    - Index loss is recoverable by rebuilding from authoritative sources.
    - graphrag_retrieval_graph is an isolated search projection, not ontology graphstore and not an authoritative semantic store.
    - ontology StorageRegistry continues to own authoritative graphstore adapters; no Memgraph or Neo4j query dialect crosses either boundary.
```

## 4. 系统上下文

```text
用户问题
  │
  ▼
cognitive-backend / Cognitive Runtime
  ├─ 查询权威结构化事实
  ├─ 执行确定性 Logic
  └─ POST /v1/context:retrieve
                  │
                  ▼
            cognitive-rag
              ├─ Query Understanding
              ├─ Hybrid Retrieval
              ├─ Graph Expansion
              ├─ Authorization
              ├─ Ranking
              └─ ContextBundle
                  │
                  ├─ EmbeddingPort
                  ├─ VectorIndexPort
                  ├─ GraphRetrievalProjectionPort
                  ├─ EvidenceContentPort
                  ├─ AuthorityQueryPort
                  ├─ AuthorizationPort
                  └─ TraceStorePort

Cognitive Runtime
  ├─ 事实结果 + ContextBundle → 获批 LLM
  ├─ 生成带引用草稿
  └─ 确定性校验数字、口径和引用 → 用户答案
```

## 5. 服务职责

```yaml
service:
  owns:
    - evidence_chunk_indexing
    - semantic_vector_projection
    - evidence_object_graph_projection
    - hybrid_retrieval
    - bounded_graph_expansion
    - graph_path_explanation
    - permission_filtering
    - citation_chain_assembly
    - retrieval_evaluation_traces
    - index_reconciliation
  does_not_own:
    - authoritative_indicator_facts
    - deterministic_calculations
    - candidate_review
    - fact_publication
    - report_publication
    - final_llm_answer
```

## 6. 分层与组件

```yaml
layers:
  api:
    transport: HTTP_JSON
    contract: OpenAPI_3_1
    base_path: /v1
    responsibilities:
      - authenticate_request
      - validate_access_context
      - validate_schema
      - enforce_idempotency
      - map_domain_errors
    forbidden:
      - SQL
      - Cypher
      - provider_specific_fields
      - provider_internal_ids_as_business_ids

  application:
    services:
      IndexProjectionService:
        accepts:
          - EvidenceProjection
          - ObjectProjection
          - RelationProjection
        returns: ProjectionReceipt
      ContextRetrievalService:
        accepts: RetrievalRequest
        returns: ContextBundle
      PathExplanationService:
        accepts:
          - source_object_ref
          - target_object_ref
          - access_context
        returns: EvidenceBoundPath[]
      ReconciliationService:
        accepts:
          - projection_scope
          - source_watermark
        returns: ReconciliationReport

  domain:
    provider_agnostic: true

  ports:
    EmbeddingPort:
      operations: [embed_documents, embed_query]
    VectorIndexPort:
      operations: [upsert, delete, search, health, capabilities]
      GraphRetrievalProjectionPort:
        semantics: rebuildable_graphrag_search_projection
        operations: [upsert_nodes, upsert_edges, delete_projection, expand, explain_path, health, capabilities]
        constraints:
          - does not expose or mutate ontology authoritative graphstore.
          - does not accept provider query languages.
          - contains only evidence/object projections approved for retrieval.
    EvidenceContentPort:
      operations: [get_content, batch_get_content]
    AuthorityQueryPort:
      operations: [resolve_fact_refs, resolve_object_refs, resolve_release_refs, resolve_methodology_refs]
    AuthorizationPort:
      operations: [filter_nodes, filter_edges, redact_content]
    TraceStorePort:
      operations: [append_index_trace, append_retrieval_trace, get_trace]
```

## 7. 核心模型

```yaml
EvidenceProjection:
  identity: [tenant_id, evidence_ref, evidence_version_id]
  required:
    - tenant_id
    - evidence_ref
    - evidence_version_id
    - source_artifact_id
    - extraction_run_id
    - chunk_id
    - content_hash
    - locator
    - classification
    - visibility_scope
    - source_access_policy_ref
    - source_version
  optional:
    - content
    - valid_from
    - valid_to
    - ontology_release
    - solution_release
    - parser_version
    - schema_version
  locator:
    supported:
      - page
      - paragraph
      - table
      - row
      - column
      - cell
      - character_range
      - layout_coordinates

ObjectProjection:
  identity: [namespace, tenant_id, canonical_object_ref]
  required:
    - namespace
    - tenant_id
    - object_type
    - display_name
    - lifecycle_state
    - classification
    - source_version
  optional:
    - aliases
    - review_state
    - effective_period
  supported_first_slice:
    - indicator-definition-version
    - industry-definition
    - statistical-period
    - analysis-claim
    - monitoring-release
    - methodology-revision
    - comparability-bridge
    - contribution-result

RelationProjection:
  identity: [namespace, tenant_id, relation_ref]
  required:
    - namespace
    - tenant_id
    - relation_type
    - from_ref
    - to_ref
    - classification
    - source_version
  optional:
    - assertion_level
    - review_state
    - evidence_refs
    - effective_period
  semantic_guards:
    - preserve may_explain versus causes
    - preserve direct versus bridged versus restated versus broken
    - preserve same_as versus renamed_from versus replaced_by versus split_into versus merged_from

FactReference:
  semantics: reference_only
  required:
    - tenant_id
    - fact_id
    - fact_type
    - authority_uri
    - classification
    - visibility_scope
    - source_access_policy_ref
  optional:
    - release_ref
    - methodology_ref
    - evidence_refs

RetrievalTrace:
  fields:
    - query_hash
    - applied_filters
    - provider_versions
    - vector_hits
    - lexical_hits
    - graph_expansions
    - acl_rejections
    - ranking_features
    - selected_context_ids
```

## 8. 稳定身份与 Provider 映射

```yaml
identity:
  evidence_ref: "ev:<tenant>:<artifact>:<normalized-locator-hash>"
  evidence_version_id: "evv:<evidence-ref-hash>:<content-hash>:<source-version>"
  object_ref: "kos:<namespace>:<domain>:<object-type>:<object-id>:<version>"
  relation_ref: "rel:<namespace>:<relation-type>:<from-ref-hash>:<to-ref-hash>:<version>"
  namespace_rules:
    public_domain: tenant_id must equal the reserved public tenant and namespace must be public.
    tenant_projection: namespace must equal tenant and identity is scoped by tenant_id.
    cross_tenant_reuse: forbidden unless the source is an explicitly published public-domain object.
  invariants:
    - evidence_ref remains stable when the same source locator is reprocessed.
    - extraction_run_id is provenance and never part of the stable evidence_ref.
    - evidence_version_id changes when content or source version changes.
    - business IDs remain stable across provider migration.
    - reindexing the same evidence version does not change citations.
    - provider IDs remain inside adapter mapping storage.
  provider_id_examples:
    - ragflow_document_id
    - qdrant_point_id
    - milvus_primary_key
    - memgraph_internal_id
    - neo4j_element_id
```

## 9. Provider 计划

```yaml
providers:
  first_vertical_slice:
    embedding: deterministic_fixture_or_approved_api_adapter
    vector: deterministic_in_memory_adapter
    graph: in_memory_graph_adapter
    authority: cognitive_api_adapter
    evidence: cognitive_evidence_api_adapter
    reason: stabilize_contract_and_gold_tests_before_binding_production_products

  first_production_binding:
    embedding: approved_embedding_api_adapter
    vector: dintal_km_adapter
    retrieval_graph: memgraph_projection_adapter
    trace: sqlite_or_customer_database_adapter
    constraints:
      - cognitive-rag must call dintal-km, never RAGFlow directly.
      - Memgraph stores only the rebuildable GraphRAG retrieval projection and is not ontology graphstore.
      - ontology authoritative graphstore remains owned by ontology StorageRegistry and is accessed only through provider-neutral semantic APIs.
      - existing temporary upload IDs cannot be treated as stable join keys.
      - evidence chunk IDs and source locators must be preserved end to end.

  future_bindings:
    vector:
      - qdrant_adapter
      - milvus_adapter
      - pgvector_adapter
    retrieval_graph:
      - neo4j_projection_adapter
      - alternative_property_graph_projection_adapter
    embedding:
      - customer_local_embedding_adapter
      - approved_remote_embedding_adapter
```

## 10. Provider 能力协商

```yaml
VectorCapabilities:
  fields:
    - dimensions
    - metrics
    - metadata_filtering
    - hybrid_search
    - namespaces

GraphRetrievalCapabilities:
  fields:
    - bounded_expansion
    - shortest_path
    - temporal_filtering
    - node_acl_filtering
    - edge_acl_filtering

capability_policy:
  missing_required_capability:
    error: RAG_PROVIDER_CAPABILITY_UNAVAILABLE
    retryable: false
    behavior: fail_closed
  forbidden_fallbacks:
    - silently_ignore_security_filter
    - silently_drop_temporal_filter
    - silently_broaden_tenant_scope
    - silently_replace_graph_expansion_with_unbounded_search
```

## 11. 公共 API

```yaml
endpoints:
  - method: POST
    path: /v1/projections/evidence:upsert
    idempotent: true
    request: EvidenceProjectionBatch
    response: ProjectionReceipt

  - method: POST
    path: /v1/projections/objects:upsert
    idempotent: true
    request: ObjectProjectionBatch
    response: ProjectionReceipt

  - method: POST
    path: /v1/projections/relations:upsert
    idempotent: true
    request: RelationProjectionBatch
    response: ProjectionReceipt

  - method: POST
    path: /v1/projections:delete
    idempotent: true
    request: ProjectionDeleteRequest
    response: ProjectionReceipt

  - method: POST
    path: /v1/context:retrieve
    request: RetrievalRequest
    response: ContextBundle

  - method: POST
    path: /v1/paths:explain
    request: PathExplanationRequest
    response: PathExplanationResponse

  - method: POST
    path: /v1/index:reconcile
    request: ReconciliationRequest
    response: ReconciliationReport

  - method: GET
    path: /v1/providers/capabilities
    response: ProviderCapabilityReport

  - method: GET
    path: /v1/health
    response: HealthReport
```

## 12. 索引一致性

```yaml
indexing:
  delivery: at_least_once
  idempotency_key: "<tenant_id>:<projection_type>:<business_id>:<source_version>"
  steps:
    - validate_tenant_and_classification
    - resolve_canonical_references
    - reject_stale_source_version
    - persist_projection_metadata
    - generate_embedding_when_eligible
    - upsert_vector_projection
    - upsert_graph_projection
    - advance_projection_watermark
    - emit_projection_receipt

  visibility_gate:
    all_required:
      - metadata_committed
      - vector_committed_when_eligible
      - graph_committed

  partial_failure:
    - keep_previous_visible_version
    - mark_new_version_degraded
    - retry_idempotently
    - enqueue_reconciliation

  deletion:
    - write_tombstone
    - remove_from_retrieval_visibility_immediately
    - asynchronously_delete_provider_records

  source_coupling:
    - cognitive-rag does not subscribe directly to Cognitive database tables.
    - Cognitive sends stable projections through the API.
    - A future outbox or message broker may deliver the same projection contract.
```

## 13. 查询合同与数据流

```yaml
RetrievalRequest:
  required:
    - question
    - tenant_id
    - user_context
    - historical_view
  historical_view:
    allowed:
      - as_published
      - latest_comparable
    semantics:
      as_published: use the facts, release and methodology effective in the historical publication.
      latest_comparable: use only approved bridges or restatements and preserve broken boundaries.
  user_context:
    required:
      - principal_id
      - roles
      - clearance
      - purpose
  optional_scope:
    - domains
    - periods
    - object_types
    - release_refs
    - methodology_refs
  limits:
    vector_top_k: 30
    lexical_top_k: 30
    graph_hops: 2
    max_context_items: 12

retrieval_stages:
  - normalize_query_without_losing_business_terms
  - resolve_indicator_industry_period_aliases
  - retrieve_semantic_candidates
  - retrieve_lexical_exact_candidates
  - seed_graph_from_evidence_and_object_hits
  - expand_graph_within_hop_and_type_allowlist
  - fetch_authoritative_references_on_demand
  - exclude_rejected_content_and_apply_superseded_visibility_policy
  - apply_tenant_classification_node_edge_and_path_acl
  - enforce_period_methodology_and_release_filters
  - rank_with_explainable_features
  - deduplicate_and_diversify_evidence
  - assemble_context_bundle
  - append_retrieval_trace

ranking:
  eligibility:
    rejected: always_excluded
    superseded:
      default: excluded
      allowed_only_when:
        - historical_view equals as_published
        - the superseded item belonged to the selected historical release
      output_requirement: include superseded_by relation and historical status
  positive:
    - exact_business_term_match
    - semantic_similarity
    - direct_evidence_to_object_link
    - human_confirmed_claim
    - verified_fact_reference
    - matching_period
    - matching_methodology_revision
    - matching_monitoring_release
    - shorter_explanatory_path
    - independent_source_support
  negative:
    - model_hypothesis_without_support
    - broken_comparability
    - stale_methodology
    - weak_or_missing_locator
    - duplicate_source
    - broader_scope_than_question
```

## 14. ContextBundle

```yaml
ContextBundle:
  required_security_envelope:
    - tenant_id
    - effective_classification
    - visibility_scope
    - purpose_constraint
    - authorization_decision_ref
  classification_composition: highest classification among every returned fact, evidence item, node, edge and path segment after redaction
  fields:
    query_understanding:
      - resolved_terms
      - applied_scope
      - applied_historical_view
    authoritative_refs:
      item_security_fields:
        - tenant_id
        - classification
        - visibility_scope
        - purpose_constraint
        - authorization_decision_ref
      values:
        - facts
        - releases
        - methodologies
        - comparability_bridges
    evidence:
      item_fields:
        - evidence_id
        - excerpt
        - source_artifact_ref
        - locator
        - content_hash
        - assertion_level
        - review_state
        - classification_after_redaction
        - supports_refs
    graph:
      - nodes
      - edges
      - paths
    cautions:
      supported:
        - comparability_break
        - unverified_causality
        - conflicting_sources
        - redacted_enterprise_detail
        - missing_authoritative_fact
        - missing_period_coverage
    trace:
      - retrieval_trace_id
      - selected_item_reasons
  forbidden:
    - unverified_final_answer
    - fabricated_fact_value
    - hidden_provider_identifier
    - sensitive_path_existence_leak
```

## 15. 经济分析查询策略

```yaml
strategies:
  trend_evidence:
    example: 证券交易额增速近五年的依据是什么
    requires:
      - indicator_definition_versions
      - comparability_bridges
      - methodology_revisions
      - fact_references
      - source_evidence
    guards:
      - broken comparability is returned as a caution.
      - cognitive-rag does not calculate trend values.

  causal_explanation:
    example: 金融业本期改善主要由什么原因
    requires:
      - industry
      - fact_or_contribution_refs
      - analysis_claims
      - supporting_evidence
      - evidence_bound_paths
    guards:
      - model_hypothesis cannot become a confirmed cause.
      - relation strength preserves may_explain versus causes.

  methodology_change:
    example: 2025年1-2月和1-3月为什么不能直接使用同一指标口径
    requires:
      - methodology_revision_2025_1
      - methodology_revision_2025_2
      - indicator_change_edges
      - comparability_bridge
      - review_evidence

  report_claim_audit:
    example: 报告中运行承压的判断依据是什么
    requires:
      - analysis_claim
      - supporting_fact_refs
      - evidence_refs
      - assertion_level
      - review_state
      - release_ref
```

## 16. 安全模型

```yaml
security:
  deployment:
    zone: customer_approved_security_domain
    permits_sensitive_enterprise_evidence: true
  propagation:
    required_on:
      - evidence
      - object
      - relation
      - fact_reference
      - authority_response
      - embedding_metadata
      - context_graph_node
      - context_graph_edge
      - context_graph_path
      - context_bundle
      - retrieval_trace
    fields:
      - tenant_id
      - classification
      - visibility_scope
      - purpose_constraint
      - source_access_policy_ref
      - authorization_decision_ref
  query_filtering:
    order:
      - tenant
      - classification
      - row_and_object_acl
      - edge_acl
      - path_acl
      - field_and_excerpt_redaction
  fail_closed:
    - authorization_port_unavailable
    - provider_cannot_enforce_required_filter
    - classification_missing
    - path_contains_hidden_sensitive_relationship
  anti_leakage:
    - Removing node text is insufficient when an edge reveals sensitive existence.
    - If any path segment is unauthorized, omit the entire path.
    - Counts and ranking explanations must not reveal filtered candidates.
    - Enterprise name, detail value and contribution rank are independently filtered by clearance and purpose.
    - When detail is unauthorized but aggregation is authorized, return only an authority-provided aggregate; cognitive-rag never computes an ad hoc aggregate from hidden rows.
    - ContextBundle effective classification is the maximum classification of all retained items after redaction.
    - Logs must not contain raw enterprise content or embeddings.
  write_boundary:
    - cognitive-rag has no authority writer credentials.
    - final fact writes remain behind Cognitive controlled Writer and human approval.
```

## 17. 错误合同

```yaml
ErrorResponse:
  fields:
    - code
    - message
    - retryable
    - trace_id
    - details

errors:
  RAG_INVALID_REQUEST:
    retryable: false
  RAG_ACCESS_DENIED:
    retryable: false
    behavior: fail_closed_without_existence_leak
  RAG_PROVIDER_UNAVAILABLE:
    retryable: true
  RAG_PROVIDER_CAPABILITY_UNAVAILABLE:
    retryable: false
  RAG_STALE_PROJECTION:
    retryable: true
    returns: current_source_version
  RAG_AUTHORITY_UNAVAILABLE:
    retryable: true
    rule: evidence_only_context_requires_explicit_request_permission
  RAG_PARTIAL_INDEX_FAILURE:
    retryable: true
    behavior: keep_previous_visible_projection
```

## 18. 可观测性与审计

```yaml
observability:
  correlation:
    - request_id
    - tenant_id
    - cognitive_run_id
    - extraction_run_id
    - retrieval_trace_id

  metrics:
    indexing:
      - projection_lag_seconds
      - projection_success_rate
      - stale_write_rejections
      - vector_graph_consistency_failures
    retrieval:
      - latency_p50
      - latency_p95
      - semantic_hit_rate
      - lexical_hit_rate
      - graph_expansion_size
      - acl_rejection_count
      - citation_locator_coverage
      - context_precision_at_k
      - context_recall_at_k
      - unsupported_claim_rate
    provider:
      - provider_health
      - errors_by_code
      - capability_mismatch

  audit_retain:
    - request_scope
    - provider_versions
    - selected_business_ids
    - ranking_reasons
    - redaction_decisions

  never_log:
    - raw_sensitive_enterprise_content
    - embeddings
    - credentials
```

## 19. Provider 切换流程

```yaml
provider_switch:
  steps:
    - register_new_adapter
    - validate_required_capabilities
    - build_shadow_index
    - replay_gold_queries
    - compare_context_bundles
    - verify_security_equivalence
    - switch_read_traffic
    - retain_old_index_for_rollback_window
  unchanged:
    - OpenAPI_contract
    - business_ids
    - authority_sources
    - gold_queries
    - access_policy
  rollback:
    trigger:
      - hard_security_test_failure
      - material_gold_query_regression
      - provider_error_budget_exceeded
    action: switch_reads_to_previous_provider_projection
```

## 20. 第一阶段纵切验收

```yaml
acceptance:
  fixture_sources:
    - existing_restricted_economic_analysis_samples
    - parsed_evidence_chunks
    - economic_monitoring_domain_objects
    - reviewed_claims
    - methodology_and_comparability_relations
  fixture_scope:
    purpose: validate multi-year citation and comparability behavior, not complete production backfill
    minimum_year_coverage: 3
    selection: include at least one direct comparison, one approved bridge or restatement, and one broken or missing period boundary
    missing_year_behavior: return missing_period_coverage without fabricating evidence or values
    deferred_scope: full 39-indicator by five-year production backfill remains out of scope

  gold_queries:
    - id: trend-evidence-as-published
      question: 证券交易额增速近五年的历史发布依据是什么
      request:
        historical_view: as_published
      must_return:
        - applied_historical_view
        - historical_release_refs
        - historical_methodology_refs
        - indicator_version_refs
        - source_locators
      must_not:
        - substitute_latest_restated_values
        - fabricate_missing_year_values

    - id: trend-evidence-latest-comparable
      question: 证券交易额增速近五年按最新可比口径的依据是什么
      request:
        historical_view: latest_comparable
      must_return:
        - applied_historical_view
        - indicator_version_refs
        - approved_comparability_bridges
        - comparability_status
        - source_locators
      must_not:
        - fabricate_missing_year_values
        - hide_broken_comparability

    - id: industry-cause
      question: 金融业本期改善主要由什么原因
      request:
        historical_view: as_published
      must_return:
        - contribution_or_fact_refs
        - reviewed_analysis_claims
        - evidence_bound_paths
      must_not:
        - upgrade_model_hypothesis_to_confirmed_cause

    - id: methodology-break
      question: 2025年1-2月和1-3月为什么不能直接使用同一指标口径
      request:
        historical_view: as_published
      must_return:
        - both_methodology_revisions
        - changed_indicator_edges
        - comparability_bridge

    - id: claim-audit
      question: 报告中运行承压的判断依据是什么
      request:
        historical_view: as_published
      must_return:
        - claim_assertion_level
        - supporting_fact_refs
        - source_evidence
        - review_state

  test_suites:
    contract:
      - OpenAPI_schema_compatibility
      - provider_fields_never_leak
      - stable_business_ids_survive_adapter_swap
    indexing:
      - idempotent_replay
      - stale_update_rejected
      - partial_provider_failure_keeps_prior_version
      - tombstone_removes_retrieval_visibility
    retrieval:
      - semantic_only_baseline
      - lexical_only_baseline
      - graph_augmented_result
      - duplicate_evidence_suppression
      - temporal_filter
      - methodology_filter
      - historical_view_as_published
      - historical_view_latest_comparable
      - rejected_content_excluded
      - superseded_content_visible_only_in_selected_historical_release
    security:
      - tenant_isolation
      - classification_inheritance
      - node_acl
      - edge_acl
      - path_acl
      - enterprise_detail_redaction
      - enterprise_name_visibility_by_purpose
      - contribution_rank_visibility_by_purpose
      - fact_reference_classification_propagation
      - context_bundle_classification_composition
      - no_existence_leakage
    evaluation:
      - context_recall_at_k
      - context_precision_at_k
      - citation_locator_coverage
      - unsupported_claim_rate
      - provider_swap_equivalence

  hard_gates:
    - all security tests pass.
    - all gold queries return required reference types.
    - ContextBundle contains zero fabricated fact values.
    - every evidence item has a stable locator and content hash.
    - provider swap keeps public contract and business IDs unchanged.

  measured_thresholds:
    policy: establish from the first human-reviewed gold set; do not invent thresholds before labels exist.
```

## 21. 推荐仓库边界

```yaml
implementation_location:
  repository_relative: cognitive-rag/
  workspace_relative: cognitive/cognitive-rag/
  rule: future cognitive-rag implementation code lives here, not under cognitive-backend.
```

```text
cognitive-rag/
  cmd/cognitive-rag/
  api/openapi/
  internal/application/
  internal/domain/
  internal/ports/
  internal/adapters/
  internal/security/
  internal/trace/
  tests/contract/
  tests/scenario/
  go.mod

cognitive-solutions/
  domains/economic-monitoring/
    # 继续拥有稳定领域语义
  solutions/futian-economic-analysis/
    tools/
      cognitive-rag-context.contract.yaml
    tests/
      graphrag-gold-queries.yaml
      graphrag-expected-context.yaml
    samples/
      # 只保存允许进入仓库的脱敏样例或受限样例引用
```

```yaml
ownership:
  cognitive-rag:
    - generic_graphrag_runtime
    - vector_embedding_and_retrieval_graph_projection_adapters
    - security_and_trace_mechanisms
    - OpenAPI_contract
  cognitive-solutions:
    - economic_query_gold_sets
    - expected_reference_types
    - economic_domain_constraints
    - scenario_tool_binding
  cognitive-backend:
    - authoritative_fact_query
    - deterministic_logic
    - final_answer_orchestration
    - controlled_writer
    - review_and_publication
  cognitive-ontology:
    - authoritative_registry_and_graphstore_semantics
    - authoritative_graphstore_StorageRegistry_adapters
    - domain_release_and_relationship_authority
```

## 22. 已知前置修复

```yaml
prerequisites_before_implementation:
  - Amend and approve cognitive-backend/CLAUDE.md to permit cognitive-rag as the explicit independent-service exception.

prerequisites_before_production_binding:
  - Extend evidence records from locator-only metadata to durable retrievable evidence with content or stable content retrieval references.
  - Preserve page, table, row, column, cell and character positions from document chunks into EvidenceProjection.
  - Establish stable chunk-to-evidence-to-source IDs independent of RAGFlow document IDs.
  - Correct the dintal-km upload adapter so KB assignment and returned document identity are verifiable.
  - Add tenant, classification and ACL metadata to evidence retrieval and graph projections.
  - Define projection reconciliation between Cognitive authority, vector index and graph index.
  - Keep factingestion candidate and review durability outside cognitive-rag scope, but ensure published projections originate from durable reviewed state.
```

## 23. 完成定义

```yaml
done_when:
  - The architecture constraint has been amended and approved for the explicit cognitive-rag independent-service exception.
  - cognitive-rag can be deployed independently inside the customer security domain.
  - Cognitive can index economic evidence and object projections through versioned APIs.
  - Five approved gold queries, including both historical views, return stable ContextBundle structures with evidence-bound paths.
  - No provider-specific identifier or query language leaks through the public API.
  - Security tests prove tenant, classification, node, edge and path isolation.
  - A fixture provider swap demonstrates unchanged business IDs and public responses.
  - Final answer generation remains outside cognitive-rag and uses authoritative facts plus ContextBundle.
```

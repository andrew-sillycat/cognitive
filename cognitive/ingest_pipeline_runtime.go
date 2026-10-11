package cognitive

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/ontology/provenance"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
	ontologyvalidation "dintal.io/ontology/validation"
)

const defaultPipelineProductionRowLimit = 100000

// NewStructuredPipelineRuntimeAdapters 装配结构化知识管线的生产适配器。这里只
// 注册进程实际具备的实现；数据库、XLSX、Parquet 等未接入能力不会伪装成可运行。
func NewStructuredPipelineRuntimeAdapters(store PipelineRowArtifactStore, tasks IngestTaskStore, snapshot SnapshotProvider, gateway *ObjectGateway, maxRows int) (pipeline.RuntimeAdapterRegistry, error) {
	if store == nil || tasks == nil || snapshot == nil || gateway == nil {
		return nil, fmt.Errorf("pipeline runtime requires artifact store, task store, ontology snapshot and object gateway")
	}
	if maxRows <= 0 {
		maxRows = defaultPipelineProductionRowLimit
	}
	rowAdapter := pipeline.RuntimeAdapterFunc(func(ctx context.Context, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
		inputs, err := loadPipelineRowInputs(ctx, store, request.Inputs)
		if err != nil {
			return nil, err
		}
		rows, handled, err := pipeline.ExecuteBuiltinRows(request.Node, request.Target, inputs)
		if err != nil {
			return nil, err
		}
		if !handled {
			return nil, fmt.Errorf("row runtime does not implement %s", request.Node.OperatorRef)
		}
		return storePipelineRowOutputs(ctx, store, request, rows)
	})

	adapters := map[string]pipeline.RuntimeAdapter{
		"runtime://pipeline/source-file@1": pipeline.RuntimeAdapterFunc(func(ctx context.Context, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
			return executePipelineFileSource(ctx, store, tasks, request, maxRows)
		}),
		"runtime://pipeline/select@1":       rowAdapter,
		"runtime://pipeline/filter@1":       rowAdapter,
		"runtime://pipeline/dedup@1":        rowAdapter,
		"runtime://pipeline/aggregate@1":    rowAdapter,
		"runtime://pipeline/join@1":         rowAdapter,
		"runtime://pipeline/identity@1":     rowAdapter,
		"runtime://pipeline/entity-map@1":   rowAdapter,
		"runtime://pipeline/relation-map@1": rowAdapter,
		"runtime://pipeline/quality-gate@1": pipeline.RuntimeAdapterFunc(func(ctx context.Context, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
			return executePipelineQualityGate(ctx, store, snapshot, gateway, request)
		}),
		"runtime://pipeline/quarantine@1": pipeline.RuntimeAdapterFunc(func(ctx context.Context, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
			return executePipelineQuarantine(ctx, store, request)
		}),
		"runtime://pipeline/graph-upsert@1": pipeline.RuntimeAdapterFunc(func(ctx context.Context, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
			return executePipelineGraphUpsert(ctx, store, snapshot, gateway, request)
		}),
	}
	return pipeline.NewStaticRuntimeAdapterRegistry(adapters), nil
}

func executePipelineFileSource(ctx context.Context, store PipelineRowArtifactStore, tasks IngestTaskStore, request pipeline.RuntimeNodeRequest, maxRows int) (map[string][]pipeline.ArtifactRef, error) {
	task, err := tasks.Get(ctx, request.TaskID)
	if err != nil {
		return nil, fmt.Errorf("load pipeline source task: %w", err)
	}
	if task == nil || strings.TrimSpace(task.SourcePath) == "" {
		return nil, fmt.Errorf("pipeline source task %q has no source file", request.TaskID)
	}
	if task.TenantID != request.TenantID {
		return nil, fmt.Errorf("pipeline source task tenant does not match production run")
	}
	expectedRef := "resource://ingest-file/" + request.TaskID
	resourceRef := strings.TrimSpace(fmt.Sprint(request.Node.Config["resource_ref"]))
	if resourceRef != expectedRef {
		return nil, fmt.Errorf("pipeline source %q is not bound to task resource %q", resourceRef, expectedRef)
	}
	format := strings.ToLower(strings.TrimSpace(fmt.Sprint(request.Node.Config["format"])))
	if format == "" || format == "auto" {
		format = strings.TrimPrefix(strings.ToLower(filepath.Ext(task.SourcePath)), ".")
	}
	file, err := os.Open(task.SourcePath)
	if err != nil {
		return nil, fmt.Errorf("open pipeline source: %w", err)
	}
	defer file.Close()
	var rows []pipeline.Row
	switch format {
	case "csv":
		rows, err = readCSVSample(file, task.SourcePath, maxRows+1)
	case "jsonl":
		rows, err = readJSONLSample(file, task.SourcePath, maxRows+1)
	default:
		return nil, fmt.Errorf("production parser for %q is not registered; use CSV/JSONL or install a warehouse/file adapter", format)
	}
	if err != nil {
		return nil, err
	}
	if len(rows) > maxRows {
		return nil, fmt.Errorf("pipeline source exceeds embedded row limit %d; use a warehouse-backed adapter", maxRows)
	}
	artifact, err := store.PutRows(ctx, request.RunID, request.Node.ID, "records", "record_batch", rows)
	if err != nil {
		return nil, err
	}
	artifact.Metadata = runtimeArtifactMetadata(request, "records")
	artifact.Metadata["source_path"] = task.SourcePath
	artifact.Metadata["format"] = format
	return map[string][]pipeline.ArtifactRef{"records": {artifact}}, nil
}

func executePipelineQualityGate(ctx context.Context, store PipelineRowArtifactStore, snapshot SnapshotProvider, gateway *ObjectGateway, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
	inputs, err := loadPipelineRowInputs(ctx, store, request.Inputs)
	if err != nil {
		return nil, err
	}
	candidates := flattenPipelineRows(inputs["candidates"])
	accepted := make([]pipeline.Row, 0, len(candidates))
	issues := make([]pipeline.Row, 0)
	for _, candidate := range candidates {
		candidate = clonePipelineRow(candidate)
		target, targetErr := resolvePipelineCandidateTarget(request, candidate)
		if targetErr != nil {
			kind := cleanPipelineRuntimeValue(candidate["_candidate_kind"])
			ref := cleanPipelineRuntimeValue(candidate["_target_ref"])
			candidate["_candidate_id"] = pipelineCandidateID(candidate, kind, ref)
			candidate["_quality_issue"] = targetErr.Error()
			candidate["_quality_issue_count"] = 1
			candidate["_quality_policy_ref"] = strings.TrimSpace(fmt.Sprint(request.Node.Config["policy_ref"]))
			issues = append(issues, candidate)
			continue
		}
		model, targetRef, targetErr := resolvePipelineRuntimeTarget(snapshot, target)
		if targetErr != nil {
			return nil, targetErr
		}
		candidate["_candidate_kind"] = target.Kind
		candidate["_target_ref"] = targetRef
		candidate["_candidate_id"] = pipelineCandidateID(candidate, target.Kind, targetRef)
		normalized, problems := validatePipelineCandidate(candidate, target.Kind, targetRef, model)
		if len(problems) > 0 {
			issue := clonePipelineRow(candidate)
			issue["_quality_issue"] = strings.Join(problems, "; ")
			issue["_quality_issue_count"] = len(problems)
			issue["_quality_policy_ref"] = strings.TrimSpace(fmt.Sprint(request.Node.Config["policy_ref"]))
			issues = append(issues, issue)
			continue
		}
		normalized["_ontology_version"] = model.Version
		normalized["_quality_policy_ref"] = strings.TrimSpace(fmt.Sprint(request.Node.Config["policy_ref"]))
		accepted = append(accepted, normalized)
	}
	accepted, referenceIssues, err := validatePipelineReferenceClosure(ctx, gateway, snapshot, request, accepted)
	if err != nil {
		return nil, err
	}
	issues = append(issues, referenceIssues...)
	return storePipelineRowOutputs(ctx, store, request, map[string][]pipeline.Row{"accepted": accepted, "issues": issues})
}

type pipelineReferenceCandidate struct {
	row       pipeline.Row
	model     *schema.OntologyModel
	targetRef string
	entityID  string
	valid     bool
	problems  []string
}

// validatePipelineReferenceClosure prevents ref:* values from becoming opaque
// strings. Every entity reference must resolve to a schema-valid candidate in
// the same atomic batch or to an existing object of the same type and tenant.
// Repeating the check propagates a rejected dependency through longer chains,
// while valid cycles (for example year edition and methodology) remain valid.
func validatePipelineReferenceClosure(ctx context.Context, gateway *ObjectGateway, snapshot SnapshotProvider, request pipeline.RuntimeNodeRequest, rows []pipeline.Row) ([]pipeline.Row, []pipeline.Row, error) {
	entries := make([]pipelineReferenceCandidate, 0, len(rows))
	passthrough := make([]pipeline.Row, 0)
	for _, row := range rows {
		target, err := resolvePipelineCandidateTarget(request, row)
		if err != nil {
			return nil, nil, fmt.Errorf("reference closure target: %w", err)
		}
		model, targetRef, err := resolvePipelineRuntimeTarget(snapshot, target)
		if err != nil {
			return nil, nil, err
		}
		if target.Kind != schema.TargetKindEntity {
			passthrough = append(passthrough, row)
			continue
		}
		entityDef := model.EntityTypes[targetRef]
		props := pipelineCandidateProperties(row)
		identity := make(map[string]any, len(entityDef.IdentityFields))
		for _, field := range entityDef.IdentityFields {
			identity[field] = props[field]
		}
		entries = append(entries, pipelineReferenceCandidate{
			row: row, model: model, targetRef: targetRef,
			entityID: generateEntityID(targetRef, identity), valid: true,
		})
	}

	type persistedReference struct {
		entity *registry.Entity
		err    error
	}
	persisted := map[string]persistedReference{}
	for {
		active := map[string]map[string]struct{}{}
		for index := range entries {
			entry := &entries[index]
			if !entry.valid {
				continue
			}
			if active[entry.targetRef] == nil {
				active[entry.targetRef] = map[string]struct{}{}
			}
			active[entry.targetRef][entry.entityID] = struct{}{}
		}

		changed := false
		for index := range entries {
			entry := &entries[index]
			if !entry.valid {
				continue
			}
			entityDef := entry.model.EntityTypes[entry.targetRef]
			props := pipelineCandidateProperties(entry.row)
			problems := make([]string, 0)
			for property, definition := range entityDef.Properties {
				targetType, list, isRef := pipelineEntityReferenceType(definition.Type)
				if !isRef {
					continue
				}
				if _, declared := entry.model.EntityTypes[targetType]; !declared {
					continue // logic/policy and other non-entity registries use separate gates
				}
				for _, referenceID := range pipelineReferenceIDs(props[property], list) {
					if _, inBatch := active[targetType][referenceID]; inBatch {
						continue
					}
					cached, ok := persisted[referenceID]
					if !ok {
						entity, loadErr := gateway.Store().GetEntity(ctx, referenceID)
						cached = persistedReference{entity: entity, err: loadErr}
						persisted[referenceID] = cached
					}
					if cached.err != nil {
						return nil, nil, fmt.Errorf("reference closure lookup %s: %w", referenceID, cached.err)
					}
					switch {
					case cached.entity == nil:
						problems = append(problems, fmt.Sprintf("property %s reference %s does not resolve to %s", property, referenceID, targetType))
					case cached.entity.EntityType != targetType:
						problems = append(problems, fmt.Sprintf("property %s reference %s resolves to %s, expected %s", property, referenceID, cached.entity.EntityType, targetType))
					case cached.entity.TenantID != request.TenantID:
						problems = append(problems, fmt.Sprintf("property %s reference %s crosses tenant boundary", property, referenceID))
					}
				}
			}
			if len(problems) > 0 {
				sort.Strings(problems)
				entry.valid = false
				entry.problems = problems
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	accepted := make([]pipeline.Row, 0, len(rows))
	issues := make([]pipeline.Row, 0)
	for index := range entries {
		entry := &entries[index]
		if entry.valid {
			accepted = append(accepted, entry.row)
			continue
		}
		issue := clonePipelineRow(entry.row)
		issue["_quality_issue"] = strings.Join(entry.problems, "; ")
		issue["_quality_issue_count"] = len(entry.problems)
		issue["_quality_policy_ref"] = strings.TrimSpace(fmt.Sprint(request.Node.Config["policy_ref"]))
		issues = append(issues, issue)
	}
	accepted = append(accepted, passthrough...)
	return accepted, issues, nil
}

func pipelineEntityReferenceType(propertyType string) (targetType string, list bool, ok bool) {
	typeName := strings.TrimSpace(propertyType)
	if strings.HasPrefix(typeName, "list:ref:") {
		return strings.TrimPrefix(typeName, "list:ref:"), true, true
	}
	if strings.HasPrefix(typeName, "ref:") {
		return strings.TrimPrefix(typeName, "ref:"), false, true
	}
	return "", false, false
}

func pipelineReferenceIDs(value any, list bool) []string {
	if value == nil {
		return nil
	}
	if !list {
		if id := cleanPipelineRuntimeValue(value); id != "" {
			return []string{id}
		}
		return nil
	}
	var values []any
	switch typed := value.(type) {
	case []any:
		values = typed
	case []string:
		values = make([]any, len(typed))
		for index := range typed {
			values[index] = typed[index]
		}
	default:
		return nil
	}
	ids := make([]string, 0, len(values))
	for _, item := range values {
		if id := cleanPipelineRuntimeValue(item); id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

func executePipelineQuarantine(ctx context.Context, store PipelineRowArtifactStore, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
	inputs, err := loadPipelineRowInputs(ctx, store, request.Inputs)
	if err != nil {
		return nil, err
	}
	issues := flattenPipelineRows(inputs["issues"])
	quarantined, err := store.PutRows(ctx, request.RunID, request.Node.ID, "quarantined", "quality_issue", issues)
	if err != nil {
		return nil, err
	}
	quarantined.Metadata = runtimeArtifactMetadata(request, "quarantined")
	receiptRows := []pipeline.Row{{
		"queue_ref":       strings.TrimSpace(fmt.Sprint(request.Node.Config["queue_ref"])),
		"artifact_uri":    quarantined.URI,
		"artifact_digest": quarantined.Digest,
		"quarantined":     len(issues),
	}}
	return storePipelineRowOutputs(ctx, store, request, map[string][]pipeline.Row{"receipt": receiptRows})
}

func executePipelineGraphUpsert(ctx context.Context, store PipelineRowArtifactStore, snapshot SnapshotProvider, gateway *ObjectGateway, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
	if request.WriteGrant == nil || !request.WriteGrant.Approved || request.WriteGrant.VersionDigest != request.VersionDigest {
		return nil, pipeline.ErrWriteGrantRequired
	}
	if strings.TrimSpace(request.TenantID) == "" {
		return nil, fmt.Errorf("graph upsert requires tenant_id")
	}
	inputs, err := loadPipelineRowInputs(ctx, store, request.Inputs)
	if err != nil {
		return nil, err
	}
	if selectionDigest := strings.TrimSpace(request.WriteGrant.SelectionDigest); selectionDigest != "" {
		acceptedRefs := request.Inputs["accepted"]
		if len(acceptedRefs) != 1 || acceptedRefs[0].Digest != selectionDigest {
			return nil, fmt.Errorf("write grant selection digest does not match reviewed candidate artifact")
		}
	}
	rows := flattenPipelineRows(inputs["accepted"])
	rows, referenceIssues, err := validatePipelineReferenceClosure(ctx, gateway, snapshot, request, rows)
	if err != nil {
		return nil, err
	}
	if len(referenceIssues) > 0 {
		first := cleanPipelineRuntimeValue(referenceIssues[0]["_quality_issue"])
		return nil, fmt.Errorf("reviewed selection is not reference-closed: %d candidate(s); %s", len(referenceIssues), first)
	}
	writeMode := strings.TrimSpace(fmt.Sprint(request.Node.Config["write_mode"]))
	if writeMode == "" {
		writeMode = "upsert"
	}
	if writeMode != "upsert" {
		return nil, fmt.Errorf("graph runtime currently supports only idempotent upsert mode")
	}
	type targetRows struct {
		target pipeline.OntologyTarget
		rows   []pipeline.Row
	}
	groups := map[string]*targetRows{}
	order := []string{}
	for _, row := range rows {
		target, targetErr := resolvePipelineCandidateTarget(request, row)
		if targetErr != nil {
			return nil, fmt.Errorf("accepted candidate target: %w", targetErr)
		}
		key := target.Kind + "://" + strings.TrimPrefix(target.Ref, target.Kind+"://")
		if groups[key] == nil {
			groups[key] = &targetRows{target: target}
			order = append(order, key)
		}
		groups[key].rows = append(groups[key].rows, row)
	}
	receipts := make([]pipeline.Row, 0, len(rows))
	for _, key := range order {
		group := groups[key]
		model, targetRef, targetErr := resolvePipelineRuntimeTarget(snapshot, group.target)
		if targetErr != nil {
			return nil, targetErr
		}
		groupRequest := request
		groupRequest.Target = group.target
		var groupReceipts []pipeline.Row
		switch group.target.Kind {
		case schema.TargetKindEntity:
			groupReceipts, err = upsertPipelineEntities(ctx, gateway, groupRequest, model.EntityTypes[targetRef], targetRef, group.rows)
		case schema.TargetKindRelation:
			var relation *schema.RelationDef
			for index := range model.Relations {
				if model.Relations[index].Type == targetRef {
					relation = &model.Relations[index]
					break
				}
			}
			if relation == nil {
				return nil, fmt.Errorf("ontology relation target %q disappeared", targetRef)
			}
			groupReceipts, err = upsertPipelineRelations(ctx, gateway, groupRequest, relation, group.rows)
		default:
			err = fmt.Errorf("unsupported pipeline target kind %q", group.target.Kind)
		}
		if err != nil {
			return nil, err
		}
		receipts = append(receipts, groupReceipts...)
	}
	return storePipelineRowOutputs(ctx, store, request, map[string][]pipeline.Row{"receipt": receipts})
}

func upsertPipelineEntities(ctx context.Context, gateway *ObjectGateway, request pipeline.RuntimeNodeRequest, entityDef schema.EntityTypeDef, targetRef string, rows []pipeline.Row) ([]pipeline.Row, error) {
	type pendingWrite struct {
		id            string
		candidateID   string
		reviewEventID string
		sourceRef     string
		request       ObjectWriteRequest
	}
	pending := make([]pendingWrite, 0, len(rows))
	seen := map[string]struct{}{}
	for index, row := range rows {
		props := pipelineCandidateProperties(row)
		for property, definition := range entityDef.Properties {
			value, exists := props[property]
			if !exists {
				continue
			}
			coerced, err := coercePipelineProperty(definition.Type, value)
			if err != nil {
				return nil, fmt.Errorf("accepted candidate %d property %s: %w", index, property, err)
			}
			props[property] = coerced
		}
		identity := make(map[string]any, len(entityDef.IdentityFields))
		for _, field := range entityDef.IdentityFields {
			identity[field] = props[field]
		}
		id := generateEntityID(targetRef, identity)
		if _, duplicate := seen[id]; duplicate {
			return nil, fmt.Errorf("accepted candidate %d duplicates entity identity %s", index, id)
		}
		seen[id] = struct{}{}
		candidateID := pipelineCandidateIDValue(row, request.Target.Kind, targetRef)
		write := ObjectWriteRequest{
			ID: id, EntityType: targetRef, TenantID: request.TenantID,
			IdentityFields: identity, Props: props, SourceID: "pipeline:" + candidateID,
			Provenance: pipelineCandidateWriteProvenance(row, request, candidateID),
		}
		if err := gateway.ValidateIdentity(write, entityDef); err != nil {
			return nil, fmt.Errorf("accepted candidate %d: %w", index, err)
		}
		if err := gateway.ValidateProps(targetRef, props, entityDef); err != nil {
			return nil, fmt.Errorf("accepted candidate %d: %w", index, err)
		}
		pending = append(pending, pendingWrite{
			id: id, candidateID: candidateID, reviewEventID: cleanPipelineRuntimeValue(row["_review_event_id"]),
			sourceRef: pipelineCandidateSourceID(row), request: write,
		})
	}
	receipts := make([]pipeline.Row, 0, len(pending))
	for _, item := range pending {
		existing, err := gateway.Store().GetEntity(ctx, item.id)
		if err != nil {
			return nil, fmt.Errorf("graph upsert preflight: %w", err)
		}
		var response *ObjectWriteResponse
		if existing == nil {
			response, err = gateway.CreateObject(ctx, item.request)
		} else {
			response, err = gateway.UpdateObject(ctx, item.request)
		}
		if err != nil {
			return nil, err
		}
		receipts = append(receipts, pipeline.Row{
			"object_id": response.ID, "target_ref": targetRef, "version": response.Version,
			"is_new": response.IsNew, "content_hash": response.ContentHash, "source_id": item.request.SourceID,
			"source_ref": item.sourceRef, "candidate_id": item.candidateID, "review_event_id": item.reviewEventID,
			"run_id": request.RunID, "version_digest": request.VersionDigest,
			"selection_digest": request.WriteGrant.SelectionDigest, "approved_by": request.WriteGrant.ApprovedBy,
		})
	}
	return receipts, nil
}

func upsertPipelineRelations(ctx context.Context, gateway *ObjectGateway, request pipeline.RuntimeNodeRequest, relation *schema.RelationDef, rows []pipeline.Row) ([]pipeline.Row, error) {
	type pendingWrite struct {
		candidateID   string
		reviewEventID string
		sourceRef     string
		request       RelationWriteRequest
	}
	pending := make([]pendingWrite, 0, len(rows))
	seen := map[string]struct{}{}
	for index, row := range rows {
		fromID := strings.TrimSpace(fmt.Sprint(row["_from_entity_id"]))
		toID := strings.TrimSpace(fmt.Sprint(row["_to_entity_id"]))
		if fromID == "" || fromID == "<nil>" || toID == "" || toID == "<nil>" {
			return nil, fmt.Errorf("accepted relation candidate %d has no canonical endpoint ids", index)
		}
		from, err := gateway.Store().GetEntity(ctx, fromID)
		if err != nil || from == nil {
			return nil, fmt.Errorf("accepted relation candidate %d source endpoint %q is unavailable", index, fromID)
		}
		to, err := gateway.Store().GetEntity(ctx, toID)
		if err != nil || to == nil {
			return nil, fmt.Errorf("accepted relation candidate %d target endpoint %q is unavailable", index, toID)
		}
		if from.EntityType != relation.SourceEntity || to.EntityType != relation.TargetEntity {
			return nil, fmt.Errorf("accepted relation candidate %d endpoint types %s -> %s do not match %s -> %s", index, from.EntityType, to.EntityType, relation.SourceEntity, relation.TargetEntity)
		}
		if from.TenantID != request.TenantID || to.TenantID != request.TenantID {
			return nil, fmt.Errorf("accepted relation candidate %d crosses tenant boundary", index)
		}
		id := registry.ComputeRelationID(relation.Type, fromID, toID)
		if _, duplicate := seen[id]; duplicate {
			return nil, fmt.Errorf("accepted relation candidate %d duplicates relation %s", index, id)
		}
		seen[id] = struct{}{}
		confidence := 1.0
		if value, ok := row["_confidence"]; ok {
			if parsed, parseErr := strconv.ParseFloat(fmt.Sprint(value), 64); parseErr == nil {
				confidence = parsed
			}
		}
		candidateID := pipelineCandidateIDValue(row, request.Target.Kind, relation.Type)
		reviewedAt := timeFromPipelineValue(row["_reviewed_at"])
		write := RelationWriteRequest{
			RelationType: relation.Type, TenantID: request.TenantID, FromEntityID: fromID, ToEntityID: toID,
			Properties: pipelineCandidateProperties(row), DiscoveryMode: "explicit", Confidence: confidence,
			SourceID: "pipeline:" + candidateID, RunID: request.RunID, ReviewState: registry.ReviewApproved, ReviewedAt: reviewedAt,
			Provenance: pipelineCandidateWriteProvenance(row, request, candidateID),
		}
		if err := gateway.ValidateRelationProps(relation.Type, write.Properties, relation); err != nil {
			return nil, fmt.Errorf("accepted relation candidate %d: %w", index, err)
		}
		pending = append(pending, pendingWrite{
			candidateID: candidateID, reviewEventID: cleanPipelineRuntimeValue(row["_review_event_id"]),
			sourceRef: pipelineCandidateSourceID(row), request: write,
		})
	}
	receipts := make([]pipeline.Row, 0, len(pending))
	for _, item := range pending {
		response, err := gateway.CreateRelation(ctx, item.request)
		if err != nil {
			return nil, err
		}
		receipts = append(receipts, pipeline.Row{
			"relation_id": response.RelationID, "target_ref": relation.Type,
			"from_entity_id": item.request.FromEntityID, "to_entity_id": item.request.ToEntityID,
			"source_id": item.request.SourceID, "source_ref": item.sourceRef,
			"candidate_id": item.candidateID, "review_event_id": item.reviewEventID,
			"run_id": request.RunID, "version_digest": request.VersionDigest,
			"selection_digest": request.WriteGrant.SelectionDigest, "approved_by": request.WriteGrant.ApprovedBy,
		})
	}
	return receipts, nil
}

func resolvePipelineRuntimeTarget(snapshot SnapshotProvider, target pipeline.OntologyTarget) (*schema.OntologyModel, string, error) {
	model := snapshot.CurrentModel()
	if model == nil {
		return nil, "", fmt.Errorf("pipeline ontology snapshot is unavailable")
	}
	if target.ModelVersion != "" && target.ModelVersion != model.Version {
		return nil, "", fmt.Errorf("pipeline ontology version drift: published=%s current=%s", target.ModelVersion, model.Version)
	}
	if target.Domain != "" && target.Domain != model.Domain {
		return nil, "", fmt.Errorf("pipeline ontology domain drift: published=%s current=%s", target.Domain, model.Domain)
	}
	ref, ok := schema.ResolveTargetRef(model, target.Kind, target.Ref)
	if !ok {
		return nil, "", fmt.Errorf("pipeline ontology target no longer exists: %s://%s", target.Kind, target.Ref)
	}
	return model, ref, nil
}

func resolvePipelineCandidateTarget(request pipeline.RuntimeNodeRequest, row pipeline.Row) (pipeline.OntologyTarget, error) {
	kind := cleanPipelineRuntimeValue(row["_candidate_kind"])
	ref := cleanPipelineRuntimeValue(row["_target_ref"])
	if kind == "" && ref == "" {
		kind, ref = request.Target.Kind, request.Target.Ref
	}
	ref = strings.TrimPrefix(ref, kind+"://")
	if kind != schema.TargetKindEntity && kind != schema.TargetKindRelation {
		return pipeline.OntologyTarget{}, fmt.Errorf("candidate kind %q is invalid", kind)
	}
	if ref == "" {
		return pipeline.OntologyTarget{}, fmt.Errorf("candidate target is empty")
	}
	targets := request.Targets
	if len(targets) == 0 {
		targets = []pipeline.OntologyTarget{request.Target}
	}
	for _, target := range targets {
		targetRef := strings.TrimPrefix(strings.TrimSpace(target.Ref), target.Kind+"://")
		if target.Kind == kind && targetRef == ref {
			target.Ref = targetRef
			return target, nil
		}
	}
	return pipeline.OntologyTarget{}, fmt.Errorf("candidate target %s://%s is outside the published target scope", kind, ref)
}

func validatePipelineCandidate(candidate pipeline.Row, targetKind, targetRef string, model *schema.OntologyModel) (pipeline.Row, []string) {
	row := clonePipelineRow(candidate)
	problems := make([]string, 0)
	if issue := strings.TrimSpace(fmt.Sprint(row["_sample_issue"])); issue != "" && issue != "<nil>" {
		problems = append(problems, issue)
	}
	if strings.TrimSpace(fmt.Sprint(row["_candidate_kind"])) != targetKind {
		problems = append(problems, "candidate kind does not match pipeline target")
	}
	if strings.TrimPrefix(strings.TrimSpace(fmt.Sprint(row["_target_ref"])), targetKind+"://") != targetRef {
		problems = append(problems, "candidate target does not match pipeline target")
	}
	if !pipelineValuePresent(row["_source_path"]) || (!pipelineValuePresent(row["_source_row"]) && !pipelineValuePresent(row["_chunk_id"])) {
		problems = append(problems, "source_path plus source_row or chunk_id provenance are required")
	}
	props := pipelineCandidateProperties(row)
	switch targetKind {
	case schema.TargetKindEntity:
		entityDef, ok := model.EntityTypes[targetRef]
		if !ok {
			problems = append(problems, "entity target is not declared")
			break
		}
		for property := range props {
			if _, declared := entityDef.Properties[property]; !declared {
				problems = append(problems, "property "+property+" is not declared")
			}
		}
		for _, field := range entityDef.IdentityFields {
			if !pipelineValuePresent(props[field]) {
				problems = append(problems, "identity field "+field+" is required")
			}
		}
		for property, definition := range entityDef.Properties {
			if value, exists := props[property]; exists {
				coerced, err := coercePipelineProperty(definition.Type, value)
				if err != nil {
					problems = append(problems, "property "+property+": "+err.Error())
				} else {
					row[property] = coerced
					props[property] = coerced
				}
			}
		}
		validation := ontologyvalidation.ValidateEntity(&entityDef, props)
		for _, issue := range validation.Errors {
			problems = append(problems, issue.Message)
		}
		if len(validation.Anomalies) > 0 {
			anomalies := make([]string, 0, len(validation.Anomalies))
			for _, anomaly := range validation.Anomalies {
				anomalies = append(anomalies, anomaly.Message)
			}
			row["_quality_anomalies"] = anomalies
		}
	case schema.TargetKindRelation:
		var relation *schema.RelationDef
		for index := range model.Relations {
			if model.Relations[index].Type == targetRef {
				relation = &model.Relations[index]
				break
			}
		}
		if relation == nil {
			problems = append(problems, "relation target is not declared")
			break
		}
		declared := map[string]schema.RelationPropDef{}
		for _, property := range relation.Properties {
			declared[property.Name] = property
			if property.Required && !pipelineValuePresent(props[property.Name]) {
				problems = append(problems, "relation property "+property.Name+" is required")
			}
		}
		for property := range props {
			if _, ok := declared[property]; !ok {
				problems = append(problems, "relation property "+property+" is not declared")
			}
		}
		if !pipelineValuePresent(row["_from_entity_id"]) || !pipelineValuePresent(row["_to_entity_id"]) {
			problems = append(problems, "canonical relation endpoint ids are required")
		}
	default:
		problems = append(problems, "unsupported candidate kind")
	}
	sort.Strings(problems)
	return row, problems
}

func coercePipelineProperty(propertyType string, value any) (any, error) {
	typeName := strings.ToLower(strings.TrimSpace(propertyType))
	switch typeName {
	case "int", "int32", "int64", "integer":
		parsed, err := strconv.ParseInt(strings.TrimSpace(fmt.Sprint(value)), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("expected integer")
		}
		return parsed, nil
	case "float", "float32", "float64", "double", "number", "decimal":
		parsed, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(value)), 64)
		if err != nil {
			return nil, fmt.Errorf("expected number")
		}
		return parsed, nil
	case "bool", "boolean":
		parsed, err := strconv.ParseBool(strings.TrimSpace(fmt.Sprint(value)))
		if err != nil {
			return nil, fmt.Errorf("expected boolean")
		}
		return parsed, nil
	case "string", "text", "date", "datetime", "timestamp", "uuid", "id":
		return fmt.Sprint(value), nil
	default:
		return value, nil
	}
}

func loadPipelineRowInputs(ctx context.Context, store PipelineRowArtifactStore, artifacts map[string][]pipeline.ArtifactRef) (map[string][][]pipeline.Row, error) {
	inputs := make(map[string][][]pipeline.Row, len(artifacts))
	for port, refs := range artifacts {
		for _, ref := range refs {
			rows, err := store.GetRows(ctx, ref)
			if err != nil {
				return nil, fmt.Errorf("load input artifact %s: %w", ref.URI, err)
			}
			inputs[port] = append(inputs[port], rows)
		}
	}
	return inputs, nil
}

func storePipelineRowOutputs(ctx context.Context, store PipelineRowArtifactStore, request pipeline.RuntimeNodeRequest, outputs map[string][]pipeline.Row) (map[string][]pipeline.ArtifactRef, error) {
	result := make(map[string][]pipeline.ArtifactRef, len(outputs))
	for port, rows := range outputs {
		artifactType, ok := pipelineOutputPortType(request.Descriptor, port)
		if !ok {
			return nil, fmt.Errorf("operator %s has no output port %s", request.Node.OperatorRef, port)
		}
		artifact, err := store.PutRows(ctx, request.RunID, request.Node.ID, port, artifactType, rows)
		if err != nil {
			return nil, err
		}
		artifact.Metadata = runtimeArtifactMetadata(request, port)
		result[port] = []pipeline.ArtifactRef{artifact}
	}
	return result, nil
}

func pipelineOutputPortType(descriptor pipeline.OperatorDescriptor, port string) (string, bool) {
	for _, output := range descriptor.Outputs {
		if output.Name == port {
			return output.Type, true
		}
	}
	return "", false
}

func runtimeArtifactMetadata(request pipeline.RuntimeNodeRequest, port string) map[string]any {
	metadata := map[string]any{
		"run_id": request.RunID, "task_id": request.TaskID, "tenant_id": request.TenantID,
		"version_id": request.VersionID, "version_digest": request.VersionDigest,
		"node_id": request.Node.ID, "operator_ref": request.Node.OperatorRef, "port": port,
		"target_kind": request.Target.Kind, "target_ref": request.Target.Ref, "ontology_domain": request.Target.Domain, "ontology_version": request.Target.ModelVersion,
	}
	if len(request.Targets) > 1 {
		scope := make([]string, 0, len(request.Targets))
		for _, target := range request.Targets {
			scope = append(scope, target.Kind+"://"+strings.TrimPrefix(target.Ref, target.Kind+"://"))
		}
		metadata["target_scope"] = scope
	}
	return metadata
}

func flattenPipelineRows(batches [][]pipeline.Row) []pipeline.Row {
	rows := make([]pipeline.Row, 0)
	for _, batch := range batches {
		for _, row := range batch {
			rows = append(rows, clonePipelineRow(row))
		}
	}
	return rows
}

func clonePipelineRow(row pipeline.Row) pipeline.Row {
	clone := make(pipeline.Row, len(row))
	for key, value := range row {
		clone[key] = value
	}
	return clone
}

func pipelineCandidateProperties(row pipeline.Row) map[string]any {
	props := map[string]any{}
	for key, value := range row {
		if !strings.HasPrefix(key, "_") {
			props[key] = value
		}
	}
	return props
}

func pipelineCandidateSourceID(row pipeline.Row) string {
	path := strings.TrimSpace(fmt.Sprint(row["_source_path"]))
	if chunk := strings.TrimSpace(fmt.Sprint(row["_chunk_id"])); chunk != "" && chunk != "<nil>" {
		page := strings.TrimSpace(fmt.Sprint(row["_source_page"]))
		return path + "#chunk=" + chunk + "&page=" + page
	}
	line := strings.TrimSpace(fmt.Sprint(row["_source_row"]))
	return path + "#row=" + line
}

func pipelineCandidateID(row pipeline.Row, targetKind, targetRef string) string {
	payload := struct {
		Kind       string         `json:"kind"`
		Target     string         `json:"target"`
		Source     string         `json:"source"`
		Properties map[string]any `json:"properties"`
		FromID     string         `json:"from_id,omitempty"`
		ToID       string         `json:"to_id,omitempty"`
	}{
		Kind: targetKind, Target: targetRef, Source: pipelineCandidateSourceID(row),
		Properties: pipelineCandidateProperties(row),
		FromID:     strings.TrimSpace(fmt.Sprint(row["_from_entity_id"])),
		ToID:       strings.TrimSpace(fmt.Sprint(row["_to_entity_id"])),
	}
	raw, _ := json.Marshal(payload)
	digest := sha256.Sum256(raw)
	return "candidate-" + hex.EncodeToString(digest[:12])
}

func pipelineCandidateIDValue(row pipeline.Row, targetKind, targetRef string) string {
	if value := cleanPipelineRuntimeValue(row["_candidate_id"]); value != "" {
		return value
	}
	return pipelineCandidateID(row, targetKind, targetRef)
}

func pipelineCandidateWriteProvenance(row pipeline.Row, request pipeline.RuntimeNodeRequest, candidateID string) *provenance.Provenance {
	confidence, _ := pipelineConfigFloatValue(row["_confidence"])
	return &provenance.Provenance{
		Origin: provenance.Origin{
			SourceID: request.TaskID, RawItemID: candidateID,
			OSSPath: cleanPipelineRuntimeValue(row["_source_path"]), EvidenceLocator: pipelineCandidateSourceID(row),
		},
		Derivation: provenance.Derivation{
			Pipeline: request.RunID, ExtractorVersion: request.VersionDigest, ModelID: strings.Trim(request.Target.Domain+"@"+request.Target.ModelVersion, "@"),
			Confidence: confidence, TraceID: cleanPipelineRuntimeValue(row["_review_event_id"]),
		},
	}
}

func cleanPipelineRuntimeValue(value any) string {
	text := strings.TrimSpace(fmt.Sprint(value))
	if text == "<nil>" {
		return ""
	}
	return text
}

func timeFromPipelineValue(value any) *time.Time {
	text := cleanPipelineRuntimeValue(value)
	if text == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return nil
	}
	return &parsed
}

func pipelineValuePresent(value any) bool {
	if value == nil {
		return false
	}
	text := strings.TrimSpace(fmt.Sprint(value))
	return text != "" && text != "<nil>"
}

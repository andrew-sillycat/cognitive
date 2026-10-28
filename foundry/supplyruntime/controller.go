package supplyruntime

import (
	"context"
	"fmt"
	"path/filepath"
	"time"
)

type SkillManifestStore interface {
	LoadManifest(ctx context.Context, skillID, skillVersion string) (DataSupplySkillManifest, error)
}

type SidecarRunner interface {
	Run(ctx context.Context, workspace RunWorkspace, req SkillRunRequest) error
}

type RawEvidenceStore interface {
	PersistRawItem(ctx context.Context, workspace RunWorkspace, item RawItem, capturedAt time.Time) (RawEvidenceRef, error)
}

type FactHandoffClient interface {
	Handoff(ctx context.Context, req HandoffRequest) (HandoffAck, error)
}

type CursorStore interface {
	Load(ctx context.Context, stateRef string) (*CursorState, error)
	Advance(ctx context.Context, stateRef string, cursor CursorState) error
}

type RunStore interface {
	SaveRun(ctx context.Context, run SupplyRun) error
}

type ControllerConfig struct {
	WorkspaceRoot string
	Now           func() time.Time
}

type SupplyRuntimeController struct {
	manifests SkillManifestStore
	runner    SidecarRunner
	rawStore  RawEvidenceStore
	handoff   FactHandoffClient
	cursors   CursorStore
	runs      RunStore
	validator ContractValidator
	cfg       ControllerConfig
}

func NewController(manifests SkillManifestStore, runner SidecarRunner, rawStore RawEvidenceStore, handoff FactHandoffClient, cursors CursorStore, runs RunStore, cfg ControllerConfig) *SupplyRuntimeController {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &SupplyRuntimeController{manifests: manifests, runner: runner, rawStore: rawStore, handoff: handoff, cursors: cursors, runs: runs, validator: ContractValidator{}, cfg: cfg}
}

func (c *SupplyRuntimeController) Run(ctx context.Context, task CollectionTask) (SupplyRun, error) {
	if err := c.precheck(task); err != nil {
		return SupplyRun{}, err
	}
	manifest, err := c.manifests.LoadManifest(ctx, task.SkillID, task.SkillVersion)
	if err != nil {
		return SupplyRun{}, fmt.Errorf("load data supply skill manifest: %w", err)
	}
	if err := validateManifest(task, manifest); err != nil {
		return SupplyRun{}, err
	}

	startedAt := c.cfg.Now()
	run := SupplyRun{RunID: newRunID(task, startedAt), TaskID: task.TaskID, Status: SupplyRunRunning, StartedAt: startedAt}
	if err := c.saveRun(ctx, run); err != nil {
		return SupplyRun{}, err
	}

	cursor, err := c.cursors.Load(ctx, task.CursorPolicy.StateRef)
	if err != nil {
		return c.failRun(ctx, run, SupplyRunFailed, fmt.Errorf("load cursor: %w", err))
	}

	req := c.buildRequest(task, manifest, run, cursor)
	workspace := NewRunWorkspace(filepath.Join(c.cfg.WorkspaceRoot, run.RunID))
	if err := workspace.WriteRequest(req); err != nil {
		return c.failRun(ctx, run, SupplyRunFailed, err)
	}
	if err := c.runner.Run(ctx, workspace, req); err != nil {
		return c.failRun(ctx, run, SupplyRunFailed, fmt.Errorf("run dintalclaw sidecar: %w", err))
	}

	result, err := workspace.ReadResult()
	if err != nil {
		return c.failRun(ctx, run, SupplyRunFailed, err)
	}
	if err := c.validator.Validate(req, result); err != nil {
		return c.failRun(ctx, run, SupplyRunContractViolation, err)
	}
	if result.Status == SkillRunFailed {
		return c.failRun(ctx, run, SupplyRunFailed, fmt.Errorf("skill run failed"))
	}

	rawRefs, err := c.persistRawEvidence(ctx, workspace, result.RawItems, startedAt)
	if err != nil {
		return c.failRun(ctx, run, SupplyRunFailed, err)
	}
	handoffReq := c.buildHandoff(task, manifest, run, result, rawRefs)
	ack, err := c.handoff.Handoff(ctx, handoffReq)
	if err != nil {
		return c.failRun(ctx, run, SupplyRunFailed, fmt.Errorf("handoff candidates to fact ingestion: %w", err))
	}
	if !ack.Durable {
		return c.failRun(ctx, run, SupplyRunFailed, fmt.Errorf("handoff was not durable"))
	}
	if result.NextCursor != nil {
		if err := c.cursors.Advance(ctx, task.CursorPolicy.StateRef, *result.NextCursor); err != nil {
			return c.failRun(ctx, run, SupplyRunFailed, fmt.Errorf("advance cursor: %w", err))
		}
	}

	endedAt := c.cfg.Now()
	run.Status = SupplyRunSucceeded
	run.EndedAt = &endedAt
	return run, c.saveRun(ctx, run)
}

func (c *SupplyRuntimeController) precheck(task CollectionTask) error {
	if !task.Enabled {
		return fmt.Errorf("collection task is disabled: %s", task.TaskID)
	}
	if task.TaskID == "" {
		return fmt.Errorf("task_id is required")
	}
	if task.SkillID == "" || task.SkillVersion == "" {
		return fmt.Errorf("skill_id and skill_version are required")
	}
	if task.DatasourceID == "" || task.DatasourceInstanceID == "" {
		return fmt.Errorf("datasource_id and datasource_instance_id are required")
	}
	if task.CursorPolicy.StateRef == "" {
		return fmt.Errorf("cursor_policy.state_ref is required")
	}
	if c.manifests == nil || c.runner == nil || c.rawStore == nil || c.handoff == nil || c.cursors == nil {
		return fmt.Errorf("supply runtime dependencies are not configured")
	}
	if c.cfg.WorkspaceRoot == "" {
		return fmt.Errorf("workspace root is required")
	}
	return nil
}

func validateManifest(task CollectionTask, manifest DataSupplySkillManifest) error {
	if manifest.SkillID != task.SkillID || manifest.SkillVersion != task.SkillVersion {
		return fmt.Errorf("manifest skill mismatch: %s@%s", manifest.SkillID, manifest.SkillVersion)
	}
	if !manifest.OutputContract.MustWriteResultJSON {
		return fmt.Errorf("manifest output contract must require result.json")
	}
	return nil
}

func (c *SupplyRuntimeController) buildRequest(task CollectionTask, manifest DataSupplySkillManifest, run SupplyRun, cursor *CursorState) SkillRunRequest {
	return SkillRunRequest{
		RunID:                 run.RunID,
		TenantID:              task.TenantID,
		SkillID:               task.SkillID,
		SkillVersion:          task.SkillVersion,
		DatasourceID:          task.DatasourceID,
		DatasourceInstanceRef: task.DatasourceInstanceID,
		DatasourceConfigRef:   task.DatasourceConfigRef,
		SecretRefs:            append([]string(nil), task.SecretRefs...),
		Cursor:                cursor,
		OntologyBinding:       manifest.OntologyBinding,
		TraceContext: TraceContext{
			TaskID:    task.TaskID,
			Trigger:   task.Trigger.Type,
			StateRef:  task.CursorPolicy.StateRef,
			StartedAt: run.StartedAt.Format(time.RFC3339Nano),
		},
		OutputContract: manifest.OutputContract,
	}
}

func (c *SupplyRuntimeController) persistRawEvidence(ctx context.Context, workspace RunWorkspace, rawItems []RawItem, capturedAt time.Time) (map[string]RawEvidenceRef, error) {
	refs := map[string]RawEvidenceRef{}
	for _, item := range rawItems {
		ref, err := c.rawStore.PersistRawItem(ctx, workspace, item, capturedAt)
		if err != nil {
			return nil, fmt.Errorf("persist raw item %s: %w", item.RawItemID, err)
		}
		refs[item.RawItemID] = ref
	}
	return refs, nil
}

func (c *SupplyRuntimeController) buildHandoff(task CollectionTask, manifest DataSupplySkillManifest, run SupplyRun, result SkillRunResult, rawRefs map[string]RawEvidenceRef) HandoffRequest {
	now := c.cfg.Now()
	out := HandoffRequest{RunID: run.RunID, TaskID: task.TaskID}
	for i := range result.EntityCandidates {
		cand := result.EntityCandidates[i]
		out.Candidates = append(out.Candidates, HandoffCandidate{EntityCandidate: &cand, ProvenanceContext: buildProvenanceContext(task, manifest, run, result.Trace, cand.RawItemID, cand.Confidence, firstEvidenceLocation(cand.EvidenceRefs), rawRefs[cand.RawItemID], now)})
	}
	for i := range result.RelationCandidates {
		cand := result.RelationCandidates[i]
		out.Candidates = append(out.Candidates, HandoffCandidate{RelationCandidate: &cand, ProvenanceContext: buildProvenanceContext(task, manifest, run, result.Trace, cand.RawItemID, cand.Confidence, firstEvidenceLocation(cand.EvidenceRefs), rawRefs[cand.RawItemID], now)})
	}
	return out
}

func buildProvenanceContext(task CollectionTask, manifest DataSupplySkillManifest, run SupplyRun, trace ResultTrace, rawItemID string, confidence float64, loc EvidenceLocation, raw RawEvidenceRef, derivedAt time.Time) ProvenanceContext {
	return ProvenanceContext{
		Origin:     ProvenanceOrigin{SourceID: task.DatasourceID, RawItemID: rawItemID, OSSPath: raw.ObjectURI, EvidenceLocation: loc, CollectedAt: raw.CapturedAt},
		Derivation: ProvenanceDerivation{Pipeline: "data_supply_skill", ExtractorVersion: task.SkillID + "@" + task.SkillVersion, OntologyVersion: manifest.OntologyBinding.OntologyVersion, ModelID: trace.ModelID, PromptHash: trace.PromptHash, Confidence: confidence, TraceID: run.RunID, InputHash: trace.InputHash, OutputHash: trace.OutputHash, DerivedAt: derivedAt},
	}
}

func firstEvidenceLocation(refs []EvidenceRef) EvidenceLocation {
	if len(refs) == 0 {
		return EvidenceLocation{}
	}
	return refs[0].EvidenceLocation
}

func (c *SupplyRuntimeController) failRun(ctx context.Context, run SupplyRun, status SupplyRunStatus, err error) (SupplyRun, error) {
	endedAt := c.cfg.Now()
	run.Status = status
	run.EndedAt = &endedAt
	run.Error = err.Error()
	_ = c.saveRun(ctx, run)
	return run, err
}

func (c *SupplyRuntimeController) saveRun(ctx context.Context, run SupplyRun) error {
	if c.runs == nil {
		return nil
	}
	return c.runs.SaveRun(ctx, run)
}

func newRunID(task CollectionTask, t time.Time) string {
	return fmt.Sprintf("sr_%s_%d", task.TaskID, t.UnixNano())
}

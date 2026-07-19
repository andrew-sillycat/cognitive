package pipeline

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	ProductionRunPending            = "pending"
	ProductionRunRunning            = "running"
	ProductionRunAwaitingWriteGrant = "awaiting_write_grant"
	ProductionRunSucceeded          = "succeeded"
	ProductionRunFailed             = "failed"
	ProductionRunCancelled          = "cancelled"
)

var ErrWriteGrantRequired = errors.New("approved write grant is required for sink execution")

// ArtifactRef 是生产算子间传递的不可变制品引用。数据本体由对象存储、表或专用
// Artifact Store 承载，核心调度器不把全量数据塞进进程内存。
type ArtifactRef struct {
	URI      string         `json:"uri"`
	Type     string         `json:"type"`
	Digest   string         `json:"digest"`
	Count    int64          `json:"count,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

type WriteGrant struct {
	Approved        bool   `json:"approved"`
	ApprovedBy      string `json:"approved_by"`
	ApprovedAt      string `json:"approved_at"`
	VersionDigest   string `json:"version_digest"`
	SelectionDigest string `json:"selection_digest,omitempty"`
}

type RuntimeNodeRequest struct {
	RunID         string                   `json:"run_id"`
	TaskID        string                   `json:"task_id"`
	TenantID      string                   `json:"tenant_id"`
	VersionID     string                   `json:"version_id"`
	VersionDigest string                   `json:"version_digest"`
	Target        OntologyTarget           `json:"target"`
	Targets       []OntologyTarget         `json:"targets,omitempty"`
	Node          DefinitionNode           `json:"node"`
	Descriptor    OperatorDescriptor       `json:"descriptor"`
	Inputs        map[string][]ArtifactRef `json:"inputs"`
	WriteGrant    *WriteGrant              `json:"write_grant,omitempty"`
}

type RuntimeAdapter interface {
	Execute(ctx context.Context, request RuntimeNodeRequest) (map[string][]ArtifactRef, error)
}

type RuntimeAdapterFunc func(context.Context, RuntimeNodeRequest) (map[string][]ArtifactRef, error)

func (f RuntimeAdapterFunc) Execute(ctx context.Context, request RuntimeNodeRequest) (map[string][]ArtifactRef, error) {
	return f(ctx, request)
}

type RuntimeAdapterRegistry interface {
	ResolveRuntimeAdapter(implementation string) (RuntimeAdapter, bool)
}

type StaticRuntimeAdapterRegistry struct {
	byImplementation map[string]RuntimeAdapter
}

type ChainedRuntimeAdapterRegistry struct {
	registries []RuntimeAdapterRegistry
}

func NewStaticRuntimeAdapterRegistry(adapters map[string]RuntimeAdapter) *StaticRuntimeAdapterRegistry {
	copyOfAdapters := make(map[string]RuntimeAdapter, len(adapters))
	for implementation, adapter := range adapters {
		if strings.TrimSpace(implementation) != "" && adapter != nil {
			copyOfAdapters[implementation] = adapter
		}
	}
	return &StaticRuntimeAdapterRegistry{byImplementation: copyOfAdapters}
}

func (r *StaticRuntimeAdapterRegistry) ResolveRuntimeAdapter(implementation string) (RuntimeAdapter, bool) {
	if r == nil {
		return nil, false
	}
	adapter, ok := r.byImplementation[implementation]
	return adapter, ok
}

// ChainRuntimeAdapterRegistries 按声明顺序组合互不覆盖的运行能力。第一个命中的
// Registry 获得执行权，调用方应把平台内置能力放在扩展能力之前，防止扩展静默替换。
func ChainRuntimeAdapterRegistries(registries ...RuntimeAdapterRegistry) *ChainedRuntimeAdapterRegistry {
	items := make([]RuntimeAdapterRegistry, 0, len(registries))
	for _, registry := range registries {
		if registry != nil {
			items = append(items, registry)
		}
	}
	return &ChainedRuntimeAdapterRegistry{registries: items}
}

func (r *ChainedRuntimeAdapterRegistry) ResolveRuntimeAdapter(implementation string) (RuntimeAdapter, bool) {
	if r == nil {
		return nil, false
	}
	for _, registry := range r.registries {
		if adapter, ok := registry.ResolveRuntimeAdapter(implementation); ok {
			return adapter, true
		}
	}
	return nil, false
}

type RuntimeNodeResult struct {
	NodeID         string                   `json:"node_id"`
	OperatorRef    string                   `json:"operator_ref"`
	Implementation string                   `json:"implementation"`
	Status         string                   `json:"status"`
	StartedAt      string                   `json:"started_at"`
	FinishedAt     string                   `json:"finished_at,omitempty"`
	DurationMS     int64                    `json:"duration_ms"`
	Outputs        map[string][]ArtifactRef `json:"outputs,omitempty"`
	ErrorMessage   string                   `json:"error_message,omitempty"`
}

type RuntimeCheckpoint struct {
	RunID          string                   `json:"run_id"`
	VersionDigest  string                   `json:"version_digest"`
	CompletedNodes []string                 `json:"completed_nodes"`
	Outputs        map[string][]ArtifactRef `json:"outputs"`
	UpdatedAt      string                   `json:"updated_at"`
}

type ProductionRunResult struct {
	Status      string              `json:"status"`
	StartedAt   string              `json:"started_at"`
	FinishedAt  string              `json:"finished_at,omitempty"`
	DurationMS  int64               `json:"duration_ms"`
	CurrentNode string              `json:"current_node,omitempty"`
	Nodes       []RuntimeNodeResult `json:"nodes"`
	Checkpoint  RuntimeCheckpoint   `json:"checkpoint"`
	Issues      []string            `json:"issues"`
}

type ProductionRunRequest struct {
	RunID         string             `json:"run_id"`
	TaskID        string             `json:"task_id"`
	TenantID      string             `json:"tenant_id"`
	VersionID     string             `json:"version_id"`
	VersionDigest string             `json:"version_digest"`
	TriggeredBy   string             `json:"triggered_by,omitempty"`
	Definition    Definition         `json:"definition"`
	Plan          ExecutionPlan      `json:"plan"`
	WriteGrant    *WriteGrant        `json:"write_grant,omitempty"`
	ResumeFrom    *RuntimeCheckpoint `json:"resume_from,omitempty"`
}

// RuntimeObserver 在每个节点成功后持久化 Checkpoint。若持久化失败，运行立即失败，
// 后续副作用节点不会继续，避免“数据已推进但恢复点没推进”。
type RuntimeObserver interface {
	SaveRuntimeCheckpoint(ctx context.Context, checkpoint RuntimeCheckpoint, node RuntimeNodeResult) error
}

// ExecuteProductionRun 按已发布计划执行制品 DAG。所有实现都必须由宿主显式注册；
// Registry 契约本身不授予执行权限。恢复点必须属于同一 run 和 version digest。
func ExecuteProductionRun(ctx context.Context, request ProductionRunRequest, adapters RuntimeAdapterRegistry, observer RuntimeObserver) ProductionRunResult {
	started := time.Now()
	result := ProductionRunResult{
		Status: ProductionRunRunning, StartedAt: started.UTC().Format(time.RFC3339),
		Nodes: []RuntimeNodeResult{}, Issues: []string{},
		Checkpoint: RuntimeCheckpoint{RunID: request.RunID, VersionDigest: request.VersionDigest, CompletedNodes: []string{}, Outputs: map[string][]ArtifactRef{}},
	}
	if issue := validateProductionRunRequest(request); issue != "" {
		return finishProductionRun(result, started, ProductionRunFailed, issue)
	}
	if request.ResumeFrom != nil {
		if request.ResumeFrom.RunID != request.RunID || request.ResumeFrom.VersionDigest != request.VersionDigest {
			return finishProductionRun(result, started, ProductionRunFailed, "resume checkpoint does not belong to this run and version digest")
		}
		result.Checkpoint = cloneRuntimeCheckpoint(*request.ResumeFrom)
	}
	completed := map[string]bool{}
	for _, nodeID := range result.Checkpoint.CompletedNodes {
		completed[nodeID] = true
	}
	incoming := map[string][]DefinitionEdge{}
	for _, edge := range request.Definition.Spec.Edges {
		incoming[edge.To.Node] = append(incoming[edge.To.Node], edge)
	}
	for _, stage := range request.Plan.Stages {
		for _, planned := range stage.Nodes {
			if completed[planned.Node.ID] {
				continue
			}
			if err := ctx.Err(); err != nil {
				return finishProductionRun(result, started, ProductionRunCancelled, err.Error())
			}
			result.CurrentNode = planned.Node.ID
			nodeStarted := time.Now()
			nodeResult := RuntimeNodeResult{
				NodeID: planned.Node.ID, OperatorRef: planned.Node.OperatorRef, Implementation: planned.Descriptor.Implementation,
				Status: ProductionRunRunning, StartedAt: nodeStarted.UTC().Format(time.RFC3339), Outputs: map[string][]ArtifactRef{},
			}
			inputs, err := runtimeInputs(planned.Node.ID, incoming, result.Checkpoint.Outputs)
			nodeTarget := request.Definition.Spec.Target
			if err == nil {
				nodeTarget, err = ResolveDefinitionNodeTarget(request.Definition, planned.Node)
			}
			if err == nil && planned.Descriptor.Kind == "sink" {
				err = validateWriteGrant(request.WriteGrant, request.VersionDigest)
			}
			var outputs map[string][]ArtifactRef
			if err == nil {
				var adapter RuntimeAdapter
				var ok bool
				if adapters != nil {
					adapter, ok = adapters.ResolveRuntimeAdapter(planned.Descriptor.Implementation)
				}
				if !ok {
					err = fmt.Errorf("runtime adapter not registered: %s", planned.Descriptor.Implementation)
				} else {
					outputs, err = adapter.Execute(ctx, RuntimeNodeRequest{
						RunID: request.RunID, TaskID: request.TaskID, TenantID: request.TenantID, VersionID: request.VersionID, VersionDigest: request.VersionDigest,
						Target: nodeTarget, Targets: EffectiveDefinitionTargets(request.Definition), Node: planned.Node, Descriptor: planned.Descriptor, Inputs: inputs, WriteGrant: request.WriteGrant,
					})
				}
			}
			if err == nil {
				err = validateRuntimeOutputs(planned.Descriptor, outputs)
			}
			nodeResult.DurationMS = time.Since(nodeStarted).Milliseconds()
			nodeResult.FinishedAt = time.Now().UTC().Format(time.RFC3339)
			if err != nil {
				terminalStatus := ProductionRunFailed
				if errors.Is(err, ErrWriteGrantRequired) {
					terminalStatus = ProductionRunAwaitingWriteGrant
				}
				nodeResult.Status = terminalStatus
				nodeResult.ErrorMessage = err.Error()
				result.Nodes = append(result.Nodes, nodeResult)
				return finishProductionRun(result, started, terminalStatus, fmt.Sprintf("%s: %v", planned.Node.ID, err))
			}
			nodeResult.Status = ProductionRunSucceeded
			nodeResult.Outputs = cloneRuntimeOutputs(outputs)
			for port, artifacts := range outputs {
				result.Checkpoint.Outputs[runtimeEndpointKey(planned.Node.ID, port)] = cloneArtifacts(artifacts)
			}
			result.Checkpoint.CompletedNodes = append(result.Checkpoint.CompletedNodes, planned.Node.ID)
			result.Checkpoint.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			if observer != nil {
				if err := observer.SaveRuntimeCheckpoint(ctx, cloneRuntimeCheckpoint(result.Checkpoint), nodeResult); err != nil {
					nodeResult.Status = ProductionRunFailed
					nodeResult.ErrorMessage = "persist checkpoint: " + err.Error()
					result.Nodes = append(result.Nodes, nodeResult)
					return finishProductionRun(result, started, ProductionRunFailed, nodeResult.ErrorMessage)
				}
			}
			result.Nodes = append(result.Nodes, nodeResult)
		}
	}
	result.CurrentNode = ""
	return finishProductionRun(result, started, ProductionRunSucceeded, "")
}

func validateProductionRunRequest(request ProductionRunRequest) string {
	if strings.TrimSpace(request.RunID) == "" || strings.TrimSpace(request.TaskID) == "" || strings.TrimSpace(request.VersionID) == "" {
		return "run_id, task_id and version_id are required"
	}
	if !strings.HasPrefix(request.VersionDigest, "sha256:") {
		return "version_digest must be a sha256 digest"
	}
	if request.Plan.DefinitionID != request.Definition.Metadata.ID || request.Plan.Revision != request.Definition.Metadata.Revision {
		return "execution plan does not match definition revision"
	}
	return ""
}

func runtimeInputs(nodeID string, incoming map[string][]DefinitionEdge, outputs map[string][]ArtifactRef) (map[string][]ArtifactRef, error) {
	inputs := map[string][]ArtifactRef{}
	for _, edge := range incoming[nodeID] {
		artifacts, exists := outputs[runtimeEndpointKey(edge.From.Node, edge.From.Port)]
		if !exists {
			return nil, fmt.Errorf("checkpoint is missing upstream artifact %s.%s", edge.From.Node, edge.From.Port)
		}
		inputs[edge.To.Port] = append(inputs[edge.To.Port], cloneArtifacts(artifacts)...)
	}
	return inputs, nil
}

func validateRuntimeOutputs(descriptor OperatorDescriptor, outputs map[string][]ArtifactRef) error {
	allowed := map[string]PortDef{}
	for _, port := range descriptor.Outputs {
		allowed[port.Name] = port
		artifacts, exists := outputs[port.Name]
		if port.Required && (!exists || len(artifacts) == 0) {
			return fmt.Errorf("required output port %s is empty", port.Name)
		}
	}
	for portName, artifacts := range outputs {
		port, ok := allowed[portName]
		if !ok {
			return fmt.Errorf("adapter returned undeclared output port %s", portName)
		}
		for _, artifact := range artifacts {
			if strings.TrimSpace(artifact.URI) == "" || strings.TrimSpace(artifact.Digest) == "" {
				return fmt.Errorf("artifact on port %s requires uri and digest", portName)
			}
			if !portTypesCompatible(artifact.Type, port.Type) {
				return fmt.Errorf("artifact type %s is incompatible with output port %s:%s", artifact.Type, portName, port.Type)
			}
		}
	}
	return nil
}

func validateWriteGrant(grant *WriteGrant, versionDigest string) error {
	if grant == nil || !grant.Approved || strings.TrimSpace(grant.ApprovedBy) == "" || strings.TrimSpace(grant.ApprovedAt) == "" {
		return ErrWriteGrantRequired
	}
	if grant.VersionDigest != versionDigest {
		return fmt.Errorf("write grant version digest does not match published version")
	}
	return nil
}

func finishProductionRun(result ProductionRunResult, started time.Time, status, issue string) ProductionRunResult {
	result.Status = status
	if issue != "" {
		result.Issues = append(result.Issues, issue)
	}
	finished := time.Now()
	result.FinishedAt = finished.UTC().Format(time.RFC3339)
	result.DurationMS = finished.Sub(started).Milliseconds()
	return result
}

func runtimeEndpointKey(node, port string) string { return node + ":" + port }

func cloneArtifacts(items []ArtifactRef) []ArtifactRef {
	out := make([]ArtifactRef, len(items))
	for i, item := range items {
		metadata := make(map[string]any, len(item.Metadata))
		for key, value := range item.Metadata {
			metadata[key] = value
		}
		item.Metadata = metadata
		out[i] = item
	}
	return out
}

func cloneRuntimeOutputs(outputs map[string][]ArtifactRef) map[string][]ArtifactRef {
	out := make(map[string][]ArtifactRef, len(outputs))
	for port, artifacts := range outputs {
		out[port] = cloneArtifacts(artifacts)
	}
	return out
}

func cloneRuntimeCheckpoint(checkpoint RuntimeCheckpoint) RuntimeCheckpoint {
	checkpoint.CompletedNodes = append([]string{}, checkpoint.CompletedNodes...)
	checkpoint.Outputs = cloneRuntimeOutputs(checkpoint.Outputs)
	return checkpoint
}

func SortedCompletedNodes(checkpoint RuntimeCheckpoint) []string {
	items := append([]string{}, checkpoint.CompletedNodes...)
	sort.Strings(items)
	return items
}

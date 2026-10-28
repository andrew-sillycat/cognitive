package pipeline

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

type runtimeObserverStub struct {
	checkpoints []RuntimeCheckpoint
	nodes       []RuntimeNodeResult
}

func (o *runtimeObserverStub) SaveRuntimeCheckpoint(_ context.Context, checkpoint RuntimeCheckpoint, node RuntimeNodeResult) error {
	o.checkpoints = append(o.checkpoints, checkpoint)
	o.nodes = append(o.nodes, node)
	return nil
}

func TestExecuteProductionRun_RequiresWriteGrantAndResumesFromDurableCheckpoint(t *testing.T) {
	definition := validDefinition()
	plan, validation := CompileDefinition(definition, BuiltinOperatorRegistry(), testOntology())
	if !validation.Valid || plan == nil {
		t.Fatalf("compile: %#v", validation.Issues)
	}
	calls := map[string]int{}
	adapters := runtimeAdaptersForDefinition(definition, calls)
	observer := &runtimeObserverStub{}
	request := ProductionRunRequest{
		RunID: "run-1", TaskID: "task-1", VersionID: "pipeline://task-1/versions/1", VersionDigest: "sha256:version-1",
		Definition: definition, Plan: *plan,
	}
	blocked := ExecuteProductionRun(context.Background(), request, adapters, observer)
	if blocked.Status != ProductionRunAwaitingWriteGrant || len(blocked.Checkpoint.CompletedNodes) != 3 || !strings.Contains(blocked.Issues[0], "write grant") {
		t.Fatalf("sink must be blocked after durable upstream work: %#v", blocked)
	}
	if calls["source"] != 1 || calls["map"] != 1 || calls["gate"] != 1 || calls["load"] != 0 {
		t.Fatalf("unexpected calls before grant: %#v", calls)
	}

	request.ResumeFrom = &blocked.Checkpoint
	request.WriteGrant = &WriteGrant{Approved: true, ApprovedBy: "fde", ApprovedAt: time.Now().UTC().Format(time.RFC3339), VersionDigest: request.VersionDigest}
	completed := ExecuteProductionRun(context.Background(), request, adapters, observer)
	if completed.Status != ProductionRunSucceeded || len(completed.Checkpoint.CompletedNodes) != 5 {
		t.Fatalf("resumed run failed: %#v", completed)
	}
	if calls["source"] != 1 || calls["map"] != 1 || calls["gate"] != 1 || calls["load"] != 1 || calls["quarantine"] != 1 {
		t.Fatalf("resume must not repeat completed nodes: %#v", calls)
	}
}

func TestExecuteProductionRun_FailsClosedOnMissingAdapterOrInvalidArtifact(t *testing.T) {
	definition := validDefinition()
	plan, _ := CompileDefinition(definition, BuiltinOperatorRegistry(), testOntology())
	request := ProductionRunRequest{RunID: "run-2", TaskID: "task-2", VersionID: "v2", VersionDigest: "sha256:v2", Definition: definition, Plan: *plan}
	missing := ExecuteProductionRun(context.Background(), request, NewStaticRuntimeAdapterRegistry(nil), nil)
	if missing.Status != ProductionRunFailed || !strings.Contains(missing.Issues[0], "not registered") {
		t.Fatalf("missing adapter must fail closed: %#v", missing)
	}
	invalid := NewStaticRuntimeAdapterRegistry(map[string]RuntimeAdapter{
		"runtime://pipeline/source-table@1": RuntimeAdapterFunc(func(context.Context, RuntimeNodeRequest) (map[string][]ArtifactRef, error) {
			return map[string][]ArtifactRef{"records": {{URI: "artifact://bad", Type: "wrong", Digest: "sha256:bad"}}}, nil
		}),
	})
	badArtifact := ExecuteProductionRun(context.Background(), request, invalid, nil)
	if badArtifact.Status != ProductionRunFailed || !strings.Contains(badArtifact.Issues[0], "incompatible") {
		t.Fatalf("invalid artifact must fail closed: %#v", badArtifact)
	}
}

func runtimeAdaptersForDefinition(definition Definition, calls map[string]int) RuntimeAdapterRegistry {
	byNode := map[string]string{}
	for _, node := range definition.Spec.Nodes {
		byNode[node.OperatorRef] = node.ID
	}
	adapters := map[string]RuntimeAdapter{}
	registry := BuiltinOperatorRegistry()
	for _, node := range definition.Spec.Nodes {
		descriptor, _ := registry.Resolve(node.OperatorRef)
		ports := append([]PortDef{}, descriptor.Outputs...)
		id := byNode[node.OperatorRef]
		adapters[descriptor.Implementation] = RuntimeAdapterFunc(func(_ context.Context, request RuntimeNodeRequest) (map[string][]ArtifactRef, error) {
			calls[id]++
			outputs := map[string][]ArtifactRef{}
			for _, port := range ports {
				outputs[port.Name] = []ArtifactRef{{URI: fmt.Sprintf("artifact://%s/%s/%s", request.RunID, id, port.Name), Type: port.Type, Digest: "sha256:" + id + "-" + port.Name, Count: 1}}
			}
			return outputs, nil
		})
	}
	return NewStaticRuntimeAdapterRegistry(adapters)
}

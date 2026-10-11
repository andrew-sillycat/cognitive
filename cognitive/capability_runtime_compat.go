package cognitive

import (
	capabilityruntime "dintal.io/harvest/aip/capability"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/snapshot"
)

// Compatibility aliases. Capability routing, Action gating and run execution
// belong to AIP; this package remains an adapter for existing callers.
type UndeclaredActionMode = capabilityruntime.UndeclaredActionMode
type UndeclaredActionObserver = capabilityruntime.UndeclaredActionObserver
type CapabilityEngine = capabilityruntime.CapabilityEngine
type CapabilityRunStore = capabilityruntime.CapabilityRunStore
type CapabilityEvent = capabilityruntime.CapabilityEvent
type CapabilityRouteResult = capabilityruntime.CapabilityRouteResult
type CapabilityContextView = capabilityruntime.CapabilityContextView
type ActionRequest = capabilityruntime.ActionRequest
type ActionVerdict = capabilityruntime.ActionVerdict
type AvailableAction = capabilityruntime.AvailableAction
type CapabilityRuntime = capabilityruntime.CapabilityRuntime
type CapabilityExecuteRequest = capabilityruntime.CapabilityExecuteRequest
type CapabilityExecution = capabilityruntime.CapabilityExecution
type ActionExecutor = capabilityruntime.ActionExecutor
type ActionExecuteInput = capabilityruntime.ActionExecuteInput
type ActionExecuteResult = capabilityruntime.ActionExecuteResult
type MemCapabilityRunStore = capabilityruntime.MemCapabilityRunStore
type CapabilityDryRunService = capabilityruntime.CapabilityDryRunService
type CapabilityDryRunRequest = capabilityruntime.CapabilityDryRunRequest
type CapabilityTrace = capabilityruntime.CapabilityTrace
type ProjectedFact = capabilityruntime.ProjectedFact
type RuleEvalEntry = capabilityruntime.RuleEvalEntry
type ConflictEntry = capabilityruntime.ConflictEntry
type RoutingResult = capabilityruntime.RoutingResult

const (
	UndeclaredObserve = capabilityruntime.UndeclaredObserve
	UndeclaredEnforce = capabilityruntime.UndeclaredEnforce
)

func NewCapabilityEngine(s snapshot.Provider, oagClient foundryoag.Client, runs CapabilityRunStore) *CapabilityEngine {
	return capabilityruntime.NewCapabilityEngine(s, oagClient, runs)
}
func NewCapabilityDryRunService(s snapshot.Provider, l *LogicDryRunService, oagClient foundryoag.Client) *CapabilityDryRunService {
	return capabilityruntime.NewCapabilityDryRunService(s, l, oagClient)
}
func NewMemCapabilityRunStore() *MemCapabilityRunStore {
	return capabilityruntime.NewMemCapabilityRunStore()
}
func NewActionExecutor(s snapshot.Provider, gate *CapabilityEngine, logs ActionLogStore) *ActionExecutor {
	return capabilityruntime.NewActionExecutor(s, gate, logs)
}
func NewCapabilityRuntime(router *CapabilityEngine, logic *LogicEngine, executor *ActionExecutor, runs CapabilityRunStore, traces RuleTraceStore, logs ActionLogStore) *CapabilityRuntime {
	return capabilityruntime.NewCapabilityRuntime(router, logic, executor, runs, traces, logs)
}

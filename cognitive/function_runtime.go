package cognitive

import "dintal.io/harvest/aip/function"

// These aliases keep the old service package source-compatible while Function
// execution lives in the AIP domain.
type FunctionRuntime = function.Runtime
type FunctionRunRequest = function.RunRequest
type FunctionRunResponse = function.RunResponse

func NewFunctionRuntime(snapshot SnapshotProvider) *FunctionRuntime {
	return function.NewRuntime(snapshot)
}

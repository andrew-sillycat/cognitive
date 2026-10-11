package cognitive

import "dintal.io/harvest/aip/trace"

// Compatibility aliases. Action execution records are owned by AIP trace.
type ActionLog = trace.ActionLog
type ActionEffect = trace.ActionEffect
type ActionLogStore = trace.ActionLogStore
type MemActionLogStore = trace.MemActionLogStore

const (
	ActionIntentRecorded = trace.ActionIntentRecorded
	ActionGated          = trace.ActionGated
	ActionSkipped        = trace.ActionSkipped
)

func NewMemActionLogStore() *MemActionLogStore { return trace.NewMemActionLogStore() }

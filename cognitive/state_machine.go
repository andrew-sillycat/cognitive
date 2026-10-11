package cognitive

import "dintal.io/harvest/aip/statemachine"

// Compatibility aliases. Lifecycle state interpretation belongs to AIP and is
// reused by Journey runtimes; the legacy names remain for existing services.
type StateMachineDef = statemachine.Definition
type TransitionDef = statemachine.Transition
type StateMachineEngine = statemachine.Engine
type EffectFunc = statemachine.EffectFunc
type TransitionResult = statemachine.TransitionResult

const EventAuto = statemachine.EventAuto

func NewStateMachineEngine() *StateMachineEngine { return statemachine.NewEngine() }

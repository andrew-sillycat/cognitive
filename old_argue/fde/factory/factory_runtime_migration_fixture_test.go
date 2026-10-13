	fderuntime "dintal.io/harvest/fde/runtime"
type factoryTestBindingExecutor struct{ calls int }

func (e *factoryTestBindingExecutor) Execute(_ context.Context, _ fderuntime.FactoryRuntimeRunRecord, proposal fderuntime.FactoryRuntimeActionProposal) (fderuntime.FactoryRuntimeExecutionReceipt, error) {
	e.calls++
	return fderuntime.FactoryRuntimeExecutionReceipt{ActionID: proposal.ActionID, Status: "execution_succeeded", ExternalRef: "bpm:task-001"}, nil
}

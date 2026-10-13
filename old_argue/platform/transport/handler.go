	fderuntime "dintal.io/harvest/fde/runtime"
	FactoryRuntimeRun  FactoryRuntimeControl
// FactoryRuntimeControl is the compatibility seam for the optional local
// runtime adapter. Production deployments may leave it unset and connect an
// external Harness instead; the design-time Factory does not require a local
// runner.
type FactoryRuntimeControl interface {
	ListShadowRuns(context.Context, string) ([]fderuntime.FactoryShadowRunRecord, error)
	RunShadow(context.Context, string, fderuntime.FactoryShadowRunRequest) (*fderuntime.FactoryShadowRunRecord, error)
	ListShadowBatches(context.Context, string) ([]fderuntime.FactoryShadowBatchRecord, error)
	RunShadowBatch(context.Context, string, fderuntime.FactoryShadowRunBatchRequest) (*fderuntime.FactoryShadowBatchRecord, error)
	AssessShadowBatch(context.Context, string, string, fderuntime.FactoryShadowBatchAssessmentRequest) (*fderuntime.FactoryShadowBatchAssessment, error)
	FactoryRuntimeReportHTML(context.Context, string, string) (string, error)
	List(context.Context, string) ([]fderuntime.FactoryRuntimeRunRecord, error)
	Run(context.Context, string, fderuntime.FactoryRuntimeRunRequest) (*fderuntime.FactoryRuntimeRunRecord, error)
	Get(context.Context, string, string) (*fderuntime.FactoryRuntimeRunRecord, error)
	DecideAction(context.Context, string, string, string, fderuntime.FactoryRuntimeActionDecisionRequest) (*fderuntime.FactoryRuntimeRunRecord, error)
	ExecuteApprovedAction(context.Context, string, string, string) (*fderuntime.FactoryRuntimeRunRecord, error)
}

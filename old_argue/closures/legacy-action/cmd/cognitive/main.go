	"dintal.io/harvest/aip/action"
	// 能力编排：3 类 executor（det/validate 零 LLM；llm 走框架 chatClient，不 import LLM SDK）。
	orchExecutors := map[string]action.BlockExecutor{
		schema.ActionEvalDeterministic: action.NewDeterministicExecutor(),
		schema.ActionEvalValidate:      action.NewValidateExecutor(),
	}
	if chatClient != nil {
		orchExecutors[schema.ActionEvalLLM] = action.NewLLMExecutor(chatClient, snap)
	}
	orchEngine := action.NewOrchestrationEngine(snap, orchExecutors)
	var orchProposals action.ProposalStore
	if proposalStore != nil {
		orchProposals = orchestrationProposalAdapter{store: proposalStore}
	}
	orchestrationService := action.NewOrchestrationService(
		snap, orchEngine,
		action.NewMemOrchestrationDraftStore(),
		action.NewMemOrchestrationRunStore(),
		orchProposals,
	)
		Orchestration:      orchestrationService,

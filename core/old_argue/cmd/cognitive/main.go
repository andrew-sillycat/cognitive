	fderuntime "dintal.io/harvest/fde/runtime"
	factoryRuntimeRunService := fderuntime.NewFactoryRuntimeRunService(workspaceService).
		WithFeedbackService(factoryFeedbackService).
		WithLogicGuard(aiplogic.NewLogicGuard(snap, aiplogic.NewLogicDryRunService(snap, chatClient))).
		WithActionAuthorizer(transport.NewFactoryPrincipalActionAuthorizer())
		FactoryRuntimeRun:  factoryRuntimeRunService,

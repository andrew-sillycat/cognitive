package cognitive

import modelcatalog "dintal.io/harvest/platform/modelcatalog"

// AI model registration and health probing are platform concerns. Keep these
// aliases while transport and command wiring migrate away from cognitive.
type AIModelRecord = modelcatalog.AIModelRecord
type AICapabilityBinding = modelcatalog.AICapabilityBinding
type AIFoundationSummaryResponse = modelcatalog.AIFoundationSummaryResponse
type AIModelStats = modelcatalog.AIModelStats
type AIModelView = modelcatalog.AIModelView
type AIModelDetailView = modelcatalog.AIModelDetailView
type AIBoundCapability = modelcatalog.AIBoundCapability
type AIFoundationModelsResponse = modelcatalog.AIFoundationModelsResponse
type AIBindingView = modelcatalog.AIBindingView
type AIFoundationBindingsResponse = modelcatalog.AIFoundationBindingsResponse
type AIFoundationTracesResponse = modelcatalog.AIFoundationTracesResponse
type AIHealthProbeResult = modelcatalog.AIHealthProbeResult
type AIFoundationService = modelcatalog.AIFoundationService

var NewAIFoundationService = modelcatalog.NewAIFoundationService

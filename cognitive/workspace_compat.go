package cognitive

import fdeworkspace "dintal.io/harvest/fde/workspace"

// WorkspaceService and its Journey types now belong to the FDE project-space
// boundary. These aliases keep existing transport and factory wiring
// source-compatible while callers migrate to fde/workspace.
type WorkspaceService = fdeworkspace.WorkspaceService
type WorkspaceJourney = fdeworkspace.WorkspaceJourney
type WorkspaceJourneyEvent = fdeworkspace.WorkspaceJourneyEvent
type WorkspaceJourneyEventRequest = fdeworkspace.WorkspaceJourneyEventRequest

var NewWorkspaceService = fdeworkspace.NewWorkspaceService

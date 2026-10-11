package cognitive

import instances "dintal.io/harvest/foundry/instances"

// Instance timeline is an ABox/event projection owned by Foundry. These
// aliases preserve the transport contract while instance handlers migrate.
type InstanceTimelineRequest = instances.InstanceTimelineRequest
type InstanceTimelineResponse = instances.InstanceTimelineResponse
type InstanceTimelineEvent = instances.InstanceTimelineEvent
type TimelineEvidenceRef = instances.TimelineEvidenceRef
type TimelineEventQuery = instances.TimelineEventQuery
type TimelineEventRecord = instances.TimelineEventRecord
type TimelineEventStore = instances.TimelineEventStore
type InstanceTimelineService = instances.InstanceTimelineService

var NewInstanceTimelineService = instances.NewInstanceTimelineService

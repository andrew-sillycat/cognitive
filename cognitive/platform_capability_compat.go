package cognitive

import platformcapability "dintal.io/harvest/platform/capability"

// Compatibility aliases. Platform capability discovery belongs to Platform.
type PlatformCapabilityService = platformcapability.PlatformCapabilityService
type PlatformCapabilityCategory = platformcapability.PlatformCapabilityCategory
type GetPlatformCapabilitiesRequest = platformcapability.GetPlatformCapabilitiesRequest
type PlatformCapabilityView = platformcapability.PlatformCapabilityView
type PlatformCapabilityListView = platformcapability.PlatformCapabilityListView

const (
	PlatformCapabilityCategoryObject   = platformcapability.PlatformCapabilityCategoryObject
	PlatformCapabilityCategoryRelation = platformcapability.PlatformCapabilityCategoryRelation
	PlatformCapabilityCategoryReview   = platformcapability.PlatformCapabilityCategoryReview
	PlatformCapabilityCategoryEvidence = platformcapability.PlatformCapabilityCategoryEvidence
	PlatformCapabilityCategoryExplain  = platformcapability.PlatformCapabilityCategoryExplain
	PlatformCapabilityCategoryAnalysis = platformcapability.PlatformCapabilityCategoryAnalysis

	PlatformCapabilityUnprobed    = platformcapability.PlatformCapabilityUnprobed
	PlatformCapabilityAvailable   = platformcapability.PlatformCapabilityAvailable
	PlatformCapabilityUnsupported = platformcapability.PlatformCapabilityUnsupported
	PlatformCapabilityError       = platformcapability.PlatformCapabilityError
)

func NewPlatformCapabilityService(snapshot SnapshotProvider, oagClient OAGClient) *PlatformCapabilityService {
	return platformcapability.NewPlatformCapabilityService(snapshot, oagClient)
}

// oagCapabilitySpecs is kept only for package-local compatibility tests; the
// actual declarations live in platform/capability.
var oagCapabilitySpecs = make([]struct{}, 7)

package factingestion

import "dintal.io/harvest/foundry/supplyruntime"

func EvidenceScore(refs []supplyruntime.EvidenceRef, rawItemID string) float64 {
	if len(refs) == 0 || rawItemID == "" {
		return 0
	}
	anchored := 0
	for _, ref := range refs {
		if ref.RawItemID != rawItemID {
			return 0
		}
		if hasEvidenceAnchor(ref.EvidenceLocation) {
			anchored++
		}
	}
	if anchored == len(refs) {
		return 1
	}
	if anchored > 0 {
		return 0.5
	}
	return 0
}

func hasEvidenceAnchor(loc supplyruntime.EvidenceLocation) bool {
	return loc.CSSSelector != "" || loc.JSONPath != "" || loc.PageBBox != "" || loc.TimestampRange != "" || loc.CellRef != "" || len(loc.TextSpan) > 0
}

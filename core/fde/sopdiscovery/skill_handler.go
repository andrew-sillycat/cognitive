package sopdiscovery

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"dintal.io/harvest/aip/skill"
)

const NativeHandlerName = "sop-discovery"

// SkillHandler exposes the discovery service through SkillEngine without
// moving multi-source orchestration into a prompt-only SkillPack.
type SkillHandler struct {
	Service *Service
}

func (h SkillHandler) Execute(ctx context.Context, request skill.NativeHandlerRequest) (*skill.NativeHandlerResult, error) {
	if h.Service == nil {
		return nil, fmt.Errorf("sop discovery skill handler: service is required")
	}
	data, err := json.Marshal(request.Payload)
	if err != nil {
		return nil, fmt.Errorf("encode payload: %w", err)
	}
	var discoverRequest DiscoverRequest
	if err := json.Unmarshal(data, &discoverRequest); err != nil {
		return nil, fmt.Errorf("decode payload: %w", err)
	}
	candidate, err := h.Service.Discover(ctx, discoverRequest)
	if err != nil {
		return nil, err
	}
	outputBytes, err := json.Marshal(candidate)
	if err != nil {
		return nil, fmt.Errorf("encode candidate: %w", err)
	}
	var output map[string]any
	if err := json.Unmarshal(outputBytes, &output); err != nil {
		return nil, fmt.Errorf("build skill output: %w", err)
	}

	evidenceByID := make(map[string]EvidenceRef, len(candidate.Evidence))
	for _, evidence := range candidate.Evidence {
		evidenceByID[evidence.ID] = evidence
	}
	evidenceItems := make([]skill.EvidenceItem, 0)
	for _, step := range candidate.Steps {
		for _, evidenceID := range step.EvidenceRefs {
			evidence, exists := evidenceByID[evidenceID]
			if !exists {
				continue
			}
			value := evidence.Quote
			if value == "" {
				value = evidence.Locator
			}
			evidenceItems = append(evidenceItems, skill.EvidenceItem{
				StepRef: step.ID,
				Field:   "source_evidence",
				Value:   value,
				Source:  strings.TrimSuffix(evidence.SourceID+"#"+evidence.Locator, "#"),
			})
		}
	}
	return &skill.NativeHandlerResult{Output: output, Evidence: evidenceItems}, nil
}

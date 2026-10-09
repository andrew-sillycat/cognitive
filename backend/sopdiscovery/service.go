package sopdiscovery

import (
	"context"
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"
)

const defaultMinPatternSources = 2

type Service struct {
	extractor   EvidenceExtractor
	synthesizer ProcedureSynthesizer
	now         func() time.Time
}

func NewService(extractor EvidenceExtractor, synthesizer ProcedureSynthesizer) *Service {
	return &Service{
		extractor:   extractor,
		synthesizer: synthesizer,
		now:         time.Now,
	}
}

// WithClock is intended for deterministic tests and controlled runtime clocks.
func (s *Service) WithClock(now func() time.Time) *Service {
	if now != nil {
		s.now = now
	}
	return s
}

func (s *Service) Discover(ctx context.Context, req DiscoverRequest) (*ProcedureCandidate, error) {
	if s == nil || s.extractor == nil || s.synthesizer == nil {
		return nil, fmt.Errorf("sop discovery: extractor and synthesizer are required")
	}
	minPattern, err := validateRequest(req)
	if err != nil {
		return nil, err
	}

	diagnostics := make([]Diagnostic, 0)
	groupsByKey := make(map[string]*EvidenceGroup)
	evidenceByID := make(map[string]EvidenceRef)
	assertionByEvidence := make(map[string]AssertionType)
	confidenceByEvidence := make(map[string]float64)
	humanGateByEvidence := make(map[string]bool)

	extractionContext := ExtractionContext{
		ProcedureName: req.Name,
		DomainRef:     req.DomainRef,
		Context:       cloneStringMap(req.Context),
	}
	for _, source := range req.Sources {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		extraction, extractErr := s.extractor.Extract(ctx, source, extractionContext)
		if extractErr != nil {
			diagnostics = append(diagnostics, Diagnostic{
				Severity: SeverityError,
				Code:     "source_extraction_failed",
				Message:  extractErr.Error(),
				SourceID: source.ID,
			})
			continue
		}
		if extraction.SourceID == "" {
			extraction.SourceID = source.ID
		}
		if extraction.SourceID != source.ID {
			diagnostics = append(diagnostics, Diagnostic{
				Severity: SeverityError,
				Code:     "source_identity_mismatch",
				Message:  fmt.Sprintf("extractor returned source %q for %q", extraction.SourceID, source.ID),
				SourceID: source.ID,
			})
		}
		for _, diagnostic := range extraction.Diagnostics {
			if diagnostic.SourceID == "" {
				diagnostic.SourceID = source.ID
			}
			diagnostics = append(diagnostics, diagnostic)
		}

		for index, rawStep := range extraction.Steps {
			step, stepDiagnostics, ok := normalizeExtractedStep(source, rawStep, index+1)
			diagnostics = append(diagnostics, stepDiagnostics...)
			if !ok {
				continue
			}
			key := step.Key
			group := groupsByKey[key]
			if group == nil {
				group = &EvidenceGroup{Key: key, Name: step.Name, Goal: step.Goal}
				groupsByKey[key] = group
			}
			group.Examples = append(group.Examples, step)
			group.SourceIDs = appendUnique(group.SourceIDs, source.ID)
			for _, evidence := range step.Evidence {
				if existing, exists := evidenceByID[evidence.ID]; exists && existing != evidence {
					diagnostics = append(diagnostics, Diagnostic{
						Severity: SeverityError,
						Code:     "evidence_id_conflict",
						Message:  fmt.Sprintf("evidence id %q refers to multiple spans", evidence.ID),
						SourceID: source.ID,
					})
					continue
				}
				evidenceByID[evidence.ID] = evidence
				assertionByEvidence[evidence.ID] = strongerAssertion(assertionByEvidence[evidence.ID], step.Assertion)
				if step.Confidence > confidenceByEvidence[evidence.ID] {
					confidenceByEvidence[evidence.ID] = step.Confidence
				}
				humanGateByEvidence[evidence.ID] = humanGateByEvidence[evidence.ID] || step.HumanGate
				group.Evidence = appendEvidenceUnique(group.Evidence, evidence)
			}
		}
	}

	groups := make([]EvidenceGroup, 0, len(groupsByKey))
	for _, group := range groupsByKey {
		sort.Strings(group.SourceIDs)
		sort.Slice(group.Evidence, func(i, j int) bool { return group.Evidence[i].ID < group.Evidence[j].ID })
		sort.SliceStable(group.Examples, func(i, j int) bool {
			return group.Examples[i].OrderHint < group.Examples[j].OrderHint
		})
		group.Support = len(group.SourceIDs)
		groups = append(groups, *group)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].Key < groups[j].Key })
	if len(groups) == 0 {
		return nil, fmt.Errorf("sop discovery: no usable step evidence extracted")
	}

	synthesis, err := s.synthesizer.Synthesize(ctx, SynthesisInput{
		ProcedureID:       req.ProcedureID,
		DomainRef:         req.DomainRef,
		Name:              req.Name,
		Context:           cloneStringMap(req.Context),
		EvidenceGroups:    groups,
		MinPatternSources: minPattern,
	})
	if err != nil {
		return nil, fmt.Errorf("sop discovery: synthesize: %w", err)
	}

	version := strings.TrimSpace(req.Version)
	if version == "" {
		version = "0.1.0"
	}
	candidate := &ProcedureCandidate{
		ID:          strings.TrimSpace(req.ProcedureID),
		DomainRef:   strings.TrimSpace(req.DomainRef),
		Name:        strings.TrimSpace(req.Name),
		Version:     version,
		Inputs:      cleanStrings(synthesis.Inputs),
		Outputs:     cleanStrings(synthesis.Outputs),
		Exceptions:  cleanStrings(synthesis.Exceptions),
		SourceCount: len(req.Sources),
		Governance:  GovernanceState{Mode: GovernanceProposeOnly, Status: StatusAwaitingReview},
		CreatedAt:   s.now().UTC(),
		Diagnostics: diagnostics,
	}

	evidenceIDs := make([]string, 0, len(evidenceByID))
	for id := range evidenceByID {
		evidenceIDs = append(evidenceIDs, id)
	}
	sort.Strings(evidenceIDs)
	for _, id := range evidenceIDs {
		candidate.Evidence = append(candidate.Evidence, evidenceByID[id])
	}

	s.normalizeAndValidateCandidate(candidate, synthesis.Steps, evidenceByID, assertionByEvidence, confidenceByEvidence, humanGateByEvidence, minPattern)
	return candidate, nil
}

func (s *Service) normalizeAndValidateCandidate(
	candidate *ProcedureCandidate,
	rawSteps []SynthesizedStep,
	evidenceByID map[string]EvidenceRef,
	assertionByEvidence map[string]AssertionType,
	confidenceByEvidence map[string]float64,
	humanGateByEvidence map[string]bool,
	minPattern int,
) {
	steps := append([]SynthesizedStep(nil), rawSteps...)
	sort.SliceStable(steps, func(i, j int) bool {
		if steps[i].Order == steps[j].Order {
			return steps[i].Name < steps[j].Name
		}
		return steps[i].Order < steps[j].Order
	})

	stepByID := make(map[string]int)
	covered := 0
	for index := range steps {
		step := &steps[index]
		step.Name = strings.TrimSpace(step.Name)
		step.Goal = strings.TrimSpace(step.Goal)
		step.Inputs = cleanStrings(step.Inputs)
		step.Outputs = cleanStrings(step.Outputs)
		step.Preconditions = cleanStrings(step.Preconditions)
		step.Decisions = cleanStrings(step.Decisions)
		step.DependsOn = cleanStrings(step.DependsOn)
		step.EvidenceRefs = cleanStrings(step.EvidenceRefs)
		if step.Order <= 0 {
			step.Order = index + 1
		}
		if step.ID == "" {
			step.ID = stableStepID(step.Name, step.Order)
		}
		step.ID = strings.TrimSpace(step.ID)

		if step.Name == "" {
			candidate.Diagnostics = append(candidate.Diagnostics, Diagnostic{
				Severity: SeverityError, Code: "step_name_missing",
				Message: "synthesized step has no name", StepID: step.ID,
			})
		}
		if !validStepKind(step.Kind) {
			candidate.Diagnostics = append(candidate.Diagnostics, Diagnostic{
				Severity: SeverityError, Code: "step_kind_invalid",
				Message: fmt.Sprintf("step kind %q is not supported", step.Kind), StepID: step.ID,
			})
		}
		if _, exists := stepByID[step.ID]; exists {
			candidate.Diagnostics = append(candidate.Diagnostics, Diagnostic{
				Severity: SeverityError, Code: "step_id_duplicate",
				Message: fmt.Sprintf("step id %q is duplicated", step.ID), StepID: step.ID,
			})
		} else {
			stepByID[step.ID] = index
		}

		validEvidence := make([]string, 0, len(step.EvidenceRefs))
		sourceIDs := make(map[string]struct{})
		hasExplicit := false
		hasHumanGate := false
		confidenceTotal := 0.0
		for _, evidenceID := range step.EvidenceRefs {
			evidence, exists := evidenceByID[evidenceID]
			if !exists {
				candidate.Diagnostics = append(candidate.Diagnostics, Diagnostic{
					Severity: SeverityError, Code: "evidence_ref_unknown",
					Message: fmt.Sprintf("step references unknown evidence %q", evidenceID), StepID: step.ID,
				})
				continue
			}
			validEvidence = append(validEvidence, evidenceID)
			sourceIDs[evidence.SourceID] = struct{}{}
			if assertionByEvidence[evidenceID] == AssertionExplicit {
				hasExplicit = true
			}
			if humanGateByEvidence[evidenceID] {
				hasHumanGate = true
			}
			confidenceTotal += confidenceByEvidence[evidenceID]
		}
		step.EvidenceRefs = validEvidence
		if len(validEvidence) == 0 {
			candidate.Diagnostics = append(candidate.Diagnostics, Diagnostic{
				Severity: SeverityError, Code: "step_evidence_missing",
				Message: "every procedure step must cite source evidence", StepID: step.ID,
			})
		} else {
			covered++
			step.Confidence = clamp01(confidenceTotal / float64(len(validEvidence)))
		}

		switch {
		case hasExplicit:
			step.Assertion = AssertionExplicit
		case len(sourceIDs) >= minPattern:
			step.Assertion = AssertionObservedPattern
		default:
			step.Assertion = AssertionInferred
		}
		step.ReviewRequired = step.Assertion == AssertionInferred || step.Confidence < 0.8
		if hasHumanGate && step.Kind != StepHumanReview {
			candidate.Diagnostics = append(candidate.Diagnostics, Diagnostic{
				Severity: SeverityError, Code: "human_gate_lost",
				Message: "source evidence marks this step as a human gate", StepID: step.ID,
			})
		}
	}

	for _, step := range steps {
		for _, dependency := range step.DependsOn {
			if _, exists := stepByID[dependency]; !exists {
				candidate.Diagnostics = append(candidate.Diagnostics, Diagnostic{
					Severity: SeverityError, Code: "step_dependency_unknown",
					Message: fmt.Sprintf("step depends on unknown step %q", dependency), StepID: step.ID,
				})
			}
		}
	}
	if cycle := dependencyCycle(steps); len(cycle) > 0 {
		candidate.Diagnostics = append(candidate.Diagnostics, Diagnostic{
			Severity: SeverityError,
			Code:     "step_dependency_cycle",
			Message:  "procedure step dependency cycle: " + strings.Join(cycle, " -> "),
		})
	}

	candidate.Steps = steps
	if len(steps) > 0 {
		candidate.EvidenceCoverage = float64(covered) / float64(len(steps))
	}
	candidate.ReadyForReview = len(steps) > 0 && !hasError(candidate.Diagnostics)
}

// Confirm applies the mandatory human gate. It returns a draft definition,
// never a published or active procedure.
func (s *Service) Confirm(candidate *ProcedureCandidate, review ReviewDecision) (*ProcedureDefinition, error) {
	if candidate == nil {
		return nil, fmt.Errorf("sop discovery: candidate is required")
	}
	if !candidate.ReadyForReview {
		return nil, fmt.Errorf("sop discovery: candidate has blocking diagnostics")
	}
	if review.Decision != DecisionApprove {
		return nil, fmt.Errorf("sop discovery: review decision must be %q", DecisionApprove)
	}
	if strings.TrimSpace(review.Reviewer) == "" {
		return nil, fmt.Errorf("sop discovery: reviewer is required")
	}

	approved := make(map[string]struct{})
	for _, id := range cleanStrings(review.ApprovedStepIDs) {
		approved[id] = struct{}{}
	}
	if len(approved) == 0 {
		for _, step := range candidate.Steps {
			approved[step.ID] = struct{}{}
		}
	}
	candidateStepIDs := make(map[string]struct{}, len(candidate.Steps))
	for _, step := range candidate.Steps {
		candidateStepIDs[step.ID] = struct{}{}
	}
	for id := range approved {
		if _, exists := candidateStepIDs[id]; !exists {
			return nil, fmt.Errorf("sop discovery: approved step %q does not exist", id)
		}
	}

	steps := make([]SynthesizedStep, 0, len(approved))
	evidenceUsed := make(map[string]struct{})
	for _, step := range candidate.Steps {
		if _, ok := approved[step.ID]; !ok {
			continue
		}
		for _, dependency := range step.DependsOn {
			if _, ok := approved[dependency]; !ok {
				return nil, fmt.Errorf("sop discovery: approved step %q depends on rejected step %q", step.ID, dependency)
			}
		}
		step.ReviewRequired = false
		steps = append(steps, step)
		for _, evidenceID := range step.EvidenceRefs {
			evidenceUsed[evidenceID] = struct{}{}
		}
	}
	if len(steps) == 0 {
		return nil, fmt.Errorf("sop discovery: at least one step must be approved")
	}

	evidence := make([]EvidenceRef, 0, len(evidenceUsed))
	for _, ref := range candidate.Evidence {
		if _, ok := evidenceUsed[ref.ID]; ok {
			evidence = append(evidence, ref)
		}
	}
	return &ProcedureDefinition{
		ID:         candidate.ID,
		DomainRef:  candidate.DomainRef,
		Name:       candidate.Name,
		Version:    candidate.Version,
		Status:     StatusDraft,
		Inputs:     append([]string(nil), candidate.Inputs...),
		Outputs:    append([]string(nil), candidate.Outputs...),
		Exceptions: append([]string(nil), candidate.Exceptions...),
		Steps:      steps,
		Evidence:   evidence,
		ReviewedBy: strings.TrimSpace(review.Reviewer),
		ReviewedAt: s.now().UTC(),
		ReviewNote: strings.TrimSpace(review.Comment),
	}, nil
}

func validateRequest(req DiscoverRequest) (int, error) {
	if strings.TrimSpace(req.ProcedureID) == "" {
		return 0, fmt.Errorf("sop discovery: procedure_id is required")
	}
	if strings.TrimSpace(req.DomainRef) == "" {
		return 0, fmt.Errorf("sop discovery: domain_ref is required")
	}
	if strings.TrimSpace(req.Name) == "" {
		return 0, fmt.Errorf("sop discovery: name is required")
	}
	if len(req.Sources) == 0 {
		return 0, fmt.Errorf("sop discovery: at least one source is required")
	}
	seen := make(map[string]struct{}, len(req.Sources))
	for _, source := range req.Sources {
		if strings.TrimSpace(source.ID) == "" {
			return 0, fmt.Errorf("sop discovery: source id is required")
		}
		if _, exists := seen[source.ID]; exists {
			return 0, fmt.Errorf("sop discovery: duplicate source id %q", source.ID)
		}
		seen[source.ID] = struct{}{}
		if strings.TrimSpace(source.Content) == "" {
			return 0, fmt.Errorf("sop discovery: source %q has no normalized content", source.ID)
		}
	}
	minPattern := req.MinPatternSources
	if minPattern <= 0 {
		minPattern = defaultMinPatternSources
	}
	return minPattern, nil
}

func normalizeExtractedStep(source SourceMaterial, step ExtractedStep, index int) (ExtractedStep, []Diagnostic, bool) {
	diagnostics := make([]Diagnostic, 0)
	step.Name = strings.TrimSpace(step.Name)
	step.Goal = strings.TrimSpace(step.Goal)
	step.Key = canonicalKey(step.Key)
	if step.Key == "" {
		step.Key = canonicalKey(step.Name)
	}
	if step.Name == "" || step.Key == "" {
		return step, []Diagnostic{{
			Severity: SeverityError,
			Code:     "extracted_step_name_missing",
			Message:  "extracted step has no usable name",
			SourceID: source.ID,
		}}, false
	}
	if !validAssertion(step.Assertion) {
		step.Assertion = AssertionInferred
		diagnostics = append(diagnostics, Diagnostic{
			Severity: SeverityWarning,
			Code:     "assertion_type_normalized",
			Message:  "unknown assertion type normalized to inferred",
			SourceID: source.ID,
		})
	}
	step.Confidence = clamp01(step.Confidence)
	step.Inputs = cleanStrings(step.Inputs)
	step.Outputs = cleanStrings(step.Outputs)
	step.Preconditions = cleanStrings(step.Preconditions)
	step.Decisions = cleanStrings(step.Decisions)

	if len(step.Evidence) == 0 {
		diagnostics = append(diagnostics, Diagnostic{
			Severity: SeverityError,
			Code:     "extracted_step_evidence_missing",
			Message:  fmt.Sprintf("step %q has no evidence span", step.Name),
			SourceID: source.ID,
		})
		return step, diagnostics, true
	}
	normalizedEvidence := make([]EvidenceRef, 0, len(step.Evidence))
	for evidenceIndex, evidence := range step.Evidence {
		if evidence.SourceID != "" && evidence.SourceID != source.ID {
			diagnostics = append(diagnostics, Diagnostic{
				Severity: SeverityError,
				Code:     "evidence_source_mismatch",
				Message:  fmt.Sprintf("evidence for %q points to another source", step.Name),
				SourceID: source.ID,
			})
		}
		evidence.SourceID = source.ID
		evidence.Locator = strings.TrimSpace(evidence.Locator)
		evidence.Quote = strings.TrimSpace(evidence.Quote)
		if evidence.Locator == "" {
			evidence.Locator = fmt.Sprintf("candidate-step-%d-evidence-%d", index, evidenceIndex+1)
			diagnostics = append(diagnostics, Diagnostic{
				Severity: SeverityError,
				Code:     "evidence_locator_missing",
				Message:  fmt.Sprintf("step %q evidence has no source locator", step.Name),
				SourceID: source.ID,
			})
		}
		evidence.ID = strings.TrimSpace(evidence.ID)
		if evidence.ID == "" {
			evidence.ID = source.ID + "#" + evidence.Locator
		}
		normalizedEvidence = appendEvidenceUnique(normalizedEvidence, evidence)
	}
	step.Evidence = normalizedEvidence
	return step, diagnostics, true
}

func dependencyCycle(steps []SynthesizedStep) []string {
	edges := make(map[string][]string, len(steps))
	for _, step := range steps {
		edges[step.ID] = append([]string(nil), step.DependsOn...)
	}
	state := make(map[string]int, len(steps))
	stack := make([]string, 0, len(steps))
	var cycle []string
	var visit func(string) bool
	visit = func(id string) bool {
		if state[id] == 1 {
			start := 0
			for start < len(stack) && stack[start] != id {
				start++
			}
			cycle = append(append([]string(nil), stack[start:]...), id)
			return true
		}
		if state[id] == 2 {
			return false
		}
		state[id] = 1
		stack = append(stack, id)
		for _, dependency := range edges[id] {
			if _, exists := edges[dependency]; exists && visit(dependency) {
				return true
			}
		}
		stack = stack[:len(stack)-1]
		state[id] = 2
		return false
	}
	for _, step := range steps {
		if visit(step.ID) {
			return cycle
		}
	}
	return nil
}

func canonicalKey(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

func stableStepID(name string, order int) string {
	key := canonicalKey(name)
	ascii := true
	for _, r := range key {
		if r > unicode.MaxASCII {
			ascii = false
			break
		}
	}
	if ascii && key != "" {
		return fmt.Sprintf("step-%02d-%s", order, key)
	}
	sum := sha256.Sum256([]byte(name))
	return fmt.Sprintf("step-%02d-%x", order, sum[:4])
}

func validStepKind(kind StepKind) bool {
	switch kind {
	case StepQuery, StepLogic, StepLLM, StepHumanReview, StepAction, StepComposition:
		return true
	default:
		return false
	}
}

func validAssertion(assertion AssertionType) bool {
	switch assertion {
	case AssertionExplicit, AssertionObservedPattern, AssertionInferred:
		return true
	default:
		return false
	}
}

func strongerAssertion(current, candidate AssertionType) AssertionType {
	priority := func(value AssertionType) int {
		switch value {
		case AssertionExplicit:
			return 3
		case AssertionObservedPattern:
			return 2
		case AssertionInferred:
			return 1
		default:
			return 0
		}
	}
	if priority(candidate) > priority(current) {
		return candidate
	}
	return current
}

func hasError(diagnostics []Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == SeverityError {
			return true
		}
	}
	return false
}

func cleanStrings(values []string) []string {
	out := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func appendUnique(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func appendEvidenceUnique(values []EvidenceRef, value EvidenceRef) []EvidenceRef {
	for _, existing := range values {
		if existing.ID == value.ID {
			return values
		}
	}
	return append(values, value)
}

func cloneStringMap(input map[string]string) map[string]string {
	if input == nil {
		return nil
	}
	out := make(map[string]string, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func clamp01(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

package factory

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// These envelopes mirror the persisted project draft/release JSON. Versioning
// owns its read model locally so FDE does not depend on the release service's
// private implementation types.
type factoryReleaseDraft struct {
	Goal                string            `json:"goal"`
	Owner               string            `json:"owner"`
	AcceptanceCriteria  []string          `json:"acceptance_criteria"`
	BuilderInvocationID string            `json:"builder_invocation_id"`
	Request             string            `json:"request"`
	Status              string            `json:"status"`
	Candidates          []json.RawMessage `json:"candidates"`
	Changes             []json.RawMessage `json:"changes"`
	Revision            string            `json:"revision"`
}

type factoryReleaseCandidate struct {
	ID         string         `json:"id"`
	Title      string         `json:"title"`
	Kind       string         `json:"kind"`
	State      string         `json:"state"`
	Source     string         `json:"source"`
	Origin     string         `json:"origin"`
	Confidence int            `json:"confidence"`
	Payload    map[string]any `json:"payload"`
}

type factoryReleaseManifest struct {
	Revision   string                    `json:"revision"`
	Candidates []factoryReleaseCandidate `json:"candidates"`
}

var factoryPrimitiveKinds = map[string]struct{}{
	"object": {}, "property": {}, "relation": {}, "event": {}, "function": {},
	"logic": {}, "policy": {}, "action": {}, "evidence": {}, "journey": {},
	"metric": {}, "analysis_spec": {},
}

func factoryDraftDigest(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// DraftDigest returns the stable digest used to bind validation and review
// records to the exact project draft that produced them.
func DraftDigest(raw string) string { return factoryDraftDigest(raw) }

// firstNonEmpty 返回首个 TrimSpace 后非空的值。
// 注意与同包 ai_workbench.go 的 firstNonEmptyRaw（不 TrimSpace）语义不同，选用时留意。
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

// normalizeFactoryChanges converts the native PrimitiveDraft envelope into
// the candidate envelope used by semantic commit/diff/merge. Native changes
// must already be approved; imported or AI candidates keep their own state.
func normalizeFactoryChanges(draft factoryReleaseDraft) ([]json.RawMessage, error) {
	if len(draft.Candidates) > 0 || len(draft.Changes) == 0 {
		return draft.Candidates, nil
	}
	if strings.ToLower(strings.TrimSpace(draft.Status)) != "approved" {
		return nil, fmt.Errorf("native primitive draft must be approved before release")
	}
	changes := make([]json.RawMessage, 0, len(draft.Changes))
	for index, raw := range draft.Changes {
		var change map[string]any
		if err := json.Unmarshal(raw, &change); err != nil {
			return nil, fmt.Errorf("change %d is invalid: %w", index, err)
		}
		kind := strings.TrimSpace(fmt.Sprint(change["kind"]))
		id := strings.TrimSpace(fmt.Sprint(change["id"]))
		payload, _ := change["payload"].(map[string]any)
		if payload == nil {
			payload = map[string]any{}
		}
		title := strings.TrimSpace(fmt.Sprint(payload["label"]))
		if title == "" || title == "<nil>" {
			title = strings.TrimSpace(fmt.Sprint(payload["name"]))
		}
		if title == "" || title == "<nil>" {
			title = id
		}
		source := ""
		if refs, ok := change["source_refs"].([]any); ok && len(refs) > 0 {
			source = strings.TrimSpace(fmt.Sprint(refs[0]))
		}
		confidence := 0
		if value, ok := change["confidence"].(float64); ok {
			confidence = int(value * 100)
		}
		candidate := map[string]any{
			"id": id, "title": title, "kind": kind, "state": "accepted",
			"source": source, "origin": change["origin"], "confidence": confidence,
			"payload": payload,
		}
		encoded, err := json.Marshal(candidate)
		if err != nil {
			return nil, fmt.Errorf("change %d cannot be normalized: %w", index, err)
		}
		changes = append(changes, encoded)
	}
	return changes, nil
}

// Package derivation describes observed dependencies. It has no storage or execution privileges.
package derivation

import (
	"errors"
	"slices"
	"strconv"
	"time"
)

const (
	Evaluated      = "evaluated"
	ShortCircuited = "short_circuited"
	MissingInput   = "missing_input"
	Unevaluated    = "unevaluated"
)

var ErrInvalid = errors.New("invalid derivation record")

// AlignmentKey identifies a business calculation across runs. The run-local
// step ID distinguishes repeated invocations of the same business operation.
type AlignmentKey struct {
	OperatorID  string   `json:"operator_id"`
	TargetID    string   `json:"target_id"`
	RelationIDs []string `json:"relation_ids,omitempty"`
	ContractIDs []string `json:"contract_ids,omitempty"`
	Site        string   `json:"site"`
	Item        string   `json:"item,omitempty"`
}

func (k AlignmentKey) Equal(b AlignmentKey) bool {
	return k.OperatorID == b.OperatorID && k.TargetID == b.TargetID && k.Site == b.Site && k.Item == b.Item && slices.Equal(k.RelationIDs, b.RelationIDs) && slices.Equal(k.ContractIDs, b.ContractIDs)
}

// Values are canonical text so JSON clients never round an integer amount.
type Value struct {
	Type string `json:"type"`
	Text string `json:"value"`
}
type OutputRef struct {
	StepID string `json:"step_id"`
	Port   string `json:"port"`
}
type Input struct {
	Value
	Source string     `json:"source"`
	From   *OutputRef `json:"from,omitempty"`
}
type DerivationStep struct {
	ID          string           `json:"id"`
	Key         AlignmentKey     `json:"key"`
	Version     string           `json:"version"`
	Status      string           `json:"status"`
	Reason      string           `json:"reason,omitempty"`
	Inputs      map[string]Input `json:"inputs,omitempty"`
	Outputs     map[string]Value `json:"outputs,omitempty"`
	EvidenceIDs []string         `json:"evidence_ids,omitempty"`
}
type DerivationRecord struct {
	Schema       int              `json:"schema"`
	RunID        string           `json:"run_id"`
	Host         string           `json:"host"`
	Tenant       string           `json:"tenant"`
	DataTenant   string           `json:"data_tenant"`
	Org          string           `json:"org"`
	Actor        string           `json:"actor"`
	CaseID       string           `json:"case_id,omitempty"`
	Stage        string           `json:"stage"`
	AsOf         time.Time        `json:"as_of"`
	ExecutedAt   time.Time        `json:"executed_at"`
	ScopeDigest  string           `json:"scope_digest"`
	ModelVersion string           `json:"model_version"`
	SnapshotID   string           `json:"snapshot_id,omitempty"`
	ChangeDigest string           `json:"change_digest,omitempty"`
	Steps        []DerivationStep `json:"steps"`
}

func (v Value) valid() bool {
	switch v.Type {
	case "rate_bps", "money_fen", "integer":
		n, err := strconv.ParseInt(v.Text, 10, 64)
		return err == nil && strconv.FormatInt(n, 10) == v.Text
	case "boolean":
		return v.Text == "true" || v.Text == "false"
	default:
		return v.Type != ""
	}
}
func unique(ids []string) bool {
	for i, id := range ids {
		if id == "" || i > 0 && ids[i-1] >= id {
			return false
		}
	}
	return true
}

// SameScope is a precondition for comparing two authorized records, not an
// authorization grant. The host must still authorize each read separately.
func (r DerivationRecord) SameScope(other DerivationRecord) bool {
	return r.Tenant != "" && r.Tenant == other.Tenant && r.DataTenant == other.DataTenant && r.Org == other.Org &&
		r.CaseID == other.CaseID && r.Host == other.Host && r.ScopeDigest != "" && r.ScopeDigest == other.ScopeDigest
}

// Validate checks typed values and backward-only references within a record.
func (r DerivationRecord) Validate() error {
	if r.Schema != 1 || r.RunID == "" || r.Host == "" || r.Tenant == "" || r.DataTenant == "" || r.Actor == "" || r.Org == "" || r.ScopeDigest == "" || r.ModelVersion == "" || r.AsOf.IsZero() || r.ExecutedAt.IsZero() || len(r.Steps) == 0 {
		return ErrInvalid
	}
	switch r.Stage {
	case "formal":
		if r.ChangeDigest != "" {
			return ErrInvalid
		}
	case "baseline", "shocked", "remediated":
		if r.ChangeDigest == "" {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	seen := map[string]map[string]Value{}
	for _, s := range r.Steps {
		_, dup := seen[s.ID]
		if s.ID == "" || dup || s.Key.OperatorID == "" || s.Key.TargetID == "" || s.Key.Site == "" || !unique(s.Key.RelationIDs) || !unique(s.Key.ContractIDs) {
			return ErrInvalid
		}
		switch s.Status {
		case Evaluated:
			if s.Version == "" || len(s.Outputs) == 0 || len(s.Inputs) == 0 {
				return ErrInvalid
			}
		case ShortCircuited, MissingInput, Unevaluated:
			if s.Reason == "" || len(s.Outputs) != 0 {
				return ErrInvalid
			}
		default:
			return ErrInvalid
		}
		for port, in := range s.Inputs {
			if port == "" || !in.Value.valid() {
				return ErrInvalid
			}
			if from := in.From; from != nil {
				v, ok := seen[from.StepID][from.Port]
				if !ok || v != in.Value || in.Source != "" {
					return ErrInvalid
				}
			} else if in.Source == "" || r.Stage == "formal" && in.Source == "assumption" {
				return ErrInvalid
			}
		}
		for port, out := range s.Outputs {
			if port == "" || !out.valid() {
				return ErrInvalid
			}
		}
		seen[s.ID] = s.Outputs
	}
	return nil
}

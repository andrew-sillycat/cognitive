package logicassets

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"dintal.io/harvest/foundry/functions"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type Origin struct {
	ModelVersion string          `json:"model_version,omitempty"`
	Kind         string          `json:"kind"`
	Namespace    string          `json:"namespace"`
	ID           string          `json:"id"`
	Version      string          `json:"version"`
	Revision     int64           `json:"revision,omitempty"`
	Digest       string          `json:"digest"`
	Payload      json.RawMessage `json:"payload"`
}
type MigrationResult struct {
	Draft   *Draft   `json:"draft"`
	Version *Version `json:"version"`
	Created bool     `json:"created"`
}

func origin(kind, namespace, id, version string, revision int64, source any) (string, *Origin, error) {
	raw, err := json.Marshal(source)
	if err != nil {
		return "", nil, err
	}
	digest := sha256.Sum256(raw)
	identity := sha256.Sum256([]byte(kind + "\x00" + namespace + "\x00" + id))
	return "legacy_" + kind + "_" + hex.EncodeToString(identity[:12]), &Origin{Kind: kind, Namespace: namespace, ID: id, Version: version, Revision: revision, Digest: hex.EncodeToString(digest[:]), Payload: raw}, nil
}

// ConvertFunction preserves the original typed definition. Unsupported query,
// registered implementations and richer types remain drafts, not fake executables.
func ConvertFunction(namespace, project string, source functions.Definition) (Definition, error) {
	id, o, err := origin("function", namespace, source.Spec.ID, source.Spec.Version, source.Revision, source)
	if err != nil {
		return Definition{}, err
	}
	inputs := []schema.LogicPortDef{}
	for _, port := range source.Spec.Inputs {
		kind := port.Type
		if port.Kind != "" && port.Kind != "value" {
			kind = port.Kind + "<" + port.ObjectTypeRef + ">"
		}
		inputs = append(inputs, schema.LogicPortDef{Name: port.Name, Type: kind, Required: port.Required})
	}
	var output *schema.LogicPortDef
	if len(source.Spec.Outputs) == 1 {
		port := source.Spec.Outputs[0]
		output = &schema.LogicPortDef{Name: port.Name, Type: port.Type, Required: port.Required}
	}
	contract, _ := json.Marshal(map[string]any{"inputs": inputs, "output": output})
	kind := "code"
	editor := map[string]any{"codeLanguage": "python", "codeEntry": source.Implementation.EntryPoint, "codeSource": source.Implementation.Body, "codeRuntime": "", "legacyRef": source.Spec.ID}
	if (source.Spec.Mode == "" || source.Spec.Mode == "calculation") && source.Implementation.Kind == "expression" {
		kind = "rule"
		expression := source.Implementation.Source
		if expression == "" {
			expression = strings.TrimPrefix(source.Spec.ImplementationRef, "expr://")
		}
		editor = map[string]any{"ruleMode": "expression", "expression": expression}
	} else if source.Spec.Mode == "ontology_query" {
		editor["codeLanguage"] = "legacy-ontology-query"
	}
	issues := []string{}
	for _, ports := range [][]schema.FunctionPort{source.Spec.Inputs, source.Spec.Outputs} {
		for _, port := range ports {
			if port.ValueTypeRef != "" {
				issues = append(issues, "Value Type binding requires migration: "+port.ValueTypeRef+"@"+port.ValueTypeVersion)
			}
		}
	}
	if len(issues) > 0 {
		editor["migrationIssues"] = issues
	}
	config, _ := json.Marshal(map[string]any{"editor": editor})
	return Definition{ID: id, Name: source.Spec.Name, Purpose: source.Spec.Description, SourceProject: project, Origin: o, Contract: contract, Implementation: Implementation{Kind: kind, Config: config}}, nil
}

func ConvertLogic(namespace string, source schema.LogicDef) (Definition, error) {
	id, o, err := origin("logic", namespace, source.ID, source.Version, 0, source)
	if err != nil {
		return Definition{}, err
	}
	contract, _ := json.Marshal(map[string]any{"inputs": source.Inputs, "output": source.Output})
	editor := map[string]any{"reads": source.Reads, "prohibitions": source.Prohibitions, "boundaries": source.Boundaries, "reviewWhen": source.ReviewWhen, "evidence": []string{}, "legacyRef": source.ID}
	if source.Evidence != nil && (source.Evidence.Required || source.Evidence.SourceSpanRequired) {
		editor["evidence"] = append([]string{"legacy evidence required"}, source.Evidence.Fields...)
	}
	kind := "orchestration"
	if source.Expression != "" && (source.Resolution.Kind == "" || source.Resolution.Kind == schema.ResolutionDeterministic) {
		kind = "rule"
		editor["ruleMode"] = "expression"
		editor["expression"] = source.Expression
	} else if source.Condition != nil && (source.Resolution.Kind == "" || source.Resolution.Kind == schema.ResolutionDeterministic) {
		kind = "rule"
		rows := []map[string]any{}
		for _, predicate := range source.Condition.All {
			op := predicate.Operator
			if op == "equals" {
				op = "eq"
			}
			rows = append(rows, map[string]any{"fact": predicate.Fact, "operator": op, "value": predicate.Value})
		}
		editor["rules"] = rows
		editor["ruleMode"] = "conditions"
		editor["complexCondition"] = len(source.Condition.Any) > 0 || len(source.Condition.Not) > 0
	}
	if source.Scope != nil || len(source.Governs) > 0 || source.EffectiveFrom != "" || source.EffectiveUntil != "" {
		editor["migrationIssues"] = []string{"legacy applicability/governance boundaries require runtime binding"}
	}
	config, _ := json.Marshal(map[string]any{"editor": editor})
	return Definition{ID: id, Name: source.Name, Purpose: source.Intent, Origin: o, Contract: contract, Implementation: Implementation{Kind: kind, Config: config}}, nil
}

// ImportLegacy adds a snapshot atomically and never replaces a current draft.
// Imported snapshots use revision zero: they were not created from that draft.
func (s *Store) ImportLegacy(ctx context.Context, space, actor string, definition Definition) (*MigrationResult, error) {
	o := definition.Origin
	if o == nil || o.ID == "" || o.Namespace == "" || len(o.Digest) != 64 || len(o.Payload) > 2<<20 || !json.Valid(o.Payload) {
		return nil, fmt.Errorf("%w: missing migration source", ErrInvalid)
	}
	digest := sha256.Sum256(o.Payload)
	if hex.EncodeToString(digest[:]) != o.Digest {
		return nil, fmt.Errorf("%w: invalid source digest", ErrInvalid)
	}
	if err := validate(space, Draft{Definition: definition}); err != nil {
		return nil, err
	}
	version := o.Version
	if !versionPattern.MatchString(version) || len(version) > 80 {
		version = "0.0.0-legacy." + o.Digest[:12]
	}
	tx, err := s.pool.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var raw string
	var current Draft
	created := false
	err = tx.QueryRowContext(ctx, `SELECT payload FROM ontology_logic_draft WHERE space_id=? AND id=?`, space, definition.ID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		current = Draft{Definition: definition, Revision: 1, UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano), UpdatedBy: actor}
		payload, e := json.Marshal(current)
		if e != nil {
			return nil, e
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO ontology_logic_draft(space_id,id,revision,payload) VALUES(?,?,?,?)`, space, current.ID, current.Revision, string(payload)); err != nil {
			return nil, err
		}
		created = true
	} else if err != nil {
		return nil, err
	} else {
		if err = json.Unmarshal([]byte(raw), &current); err != nil {
			return nil, err
		}
		if current.Origin == nil || current.Origin.Kind != o.Kind || current.Origin.Namespace != o.Namespace || current.Origin.ID != o.ID {
			return nil, ErrConflict
		}
	}
	v := Version{Version: version, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano), CreatedBy: actor, Draft: Draft{Definition: definition, UpdatedBy: actor}}
	err = tx.QueryRowContext(ctx, `SELECT payload,created_at,created_by FROM ontology_logic_version WHERE space_id=? AND id=? AND version=?`, space, definition.ID, version).Scan(&raw, &v.CreatedAt, &v.CreatedBy)
	if err == nil {
		var previous Draft
		if err = json.Unmarshal([]byte(raw), &previous); err != nil {
			return nil, err
		}
		if previous.Origin == nil || previous.Origin.Digest != o.Digest {
			return nil, ErrConflict
		}
		v.Draft = previous
	} else if errors.Is(err, sql.ErrNoRows) {
		payload, e := json.Marshal(v.Draft)
		if e != nil {
			return nil, e
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO ontology_logic_version(space_id,id,version,payload,created_at,created_by) VALUES(?,?,?,?,?,?)`, space, definition.ID, version, string(payload), v.CreatedAt, v.CreatedBy); err != nil {
			return nil, err
		}
	} else {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &MigrationResult{Draft: &current, Version: &v, Created: created}, nil
}

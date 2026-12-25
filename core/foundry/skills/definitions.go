// Package skills stores versioned Ontology Skill playbooks that pin Function contracts without duplicating formulas.
package skills

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/groups"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

var ErrInvalid = errors.New("invalid skill playbook")
var ErrConflict = errors.New("skill revision changed or version already exists")

var (
	skillIDPattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*$`)
	semverPattern  = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(?:-[a-zA-Z0-9.-]+)?$`)
)

// ParamBinding maps session context or user prompt extraction onto a declared Function input port.
type ParamBinding struct {
	FunctionParam   string `json:"function_param"`
	EntityTypeHint  string `json:"entity_type_hint,omitempty"`
	DefaultValue    string `json:"default_value,omitempty"`
	PromptIfMissing string `json:"prompt_if_missing,omitempty"`
}

// ClarificationPolicy governs pre-run disambiguation and refusal of unauthorized override prompts.
type ClarificationPolicy struct {
	AmbiguousKeywords      []string `json:"ambiguous_keywords,omitempty"`
	DisambiguationQuestion string   `json:"disambiguation_question,omitempty"`
	CandidateScopes        []string `json:"candidate_scopes,omitempty"`
	RefuseOverrideKeywords []string `json:"refuse_override_keywords,omitempty"`
	RefusalTemplate        string   `json:"refusal_template,omitempty"`
}

// FunctionPin locks a Skill playbook to an exact Function ID and semantic version (zero formula copy).
type FunctionPin struct {
	FunctionID      string         `json:"function_id"`
	FunctionVersion string         `json:"function_version"`
	ParamBindings   []ParamBinding `json:"param_bindings,omitempty"`
}

// ActionProposalRule optionally emits a read-only Action draft card when a Function output matches.
type ActionProposalRule struct {
	ActionID       string `json:"action_id,omitempty"`
	TriggerField   string `json:"trigger_field,omitempty"`
	TriggerEquals  string `json:"trigger_equals,omitempty"`
	ProposalReason string `json:"proposal_reason,omitempty"`
}

// Definition is the persistent, versioned Ontology Skill playbook contract.
type Definition struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	Version         string              `json:"version"`
	Category        string              `json:"category,omitempty"`
	Owner           string              `json:"owner,omitempty"`
	Status          string              `json:"status,omitempty"`
	Description     string              `json:"description,omitempty"`
	Triggers        []string            `json:"triggers,omitempty"`
	MountedSurfaces []string            `json:"mounted_surfaces,omitempty"`
	Clarification   ClarificationPolicy `json:"clarification"`
	FunctionPin     FunctionPin         `json:"function_pin"`
	ResponseGuide   string              `json:"response_guide,omitempty"`
	ActionProposal  ActionProposalRule  `json:"action_proposal,omitempty"`
	Revision        int64               `json:"revision"`
	UpdatedAt       string              `json:"updated_at"`
}

// SkillRunRecord persists a real server-side Skill invocation receipt.
type SkillRunRecord struct {
	RunID           string         `json:"run_id"`
	SkillID         string         `json:"skill_id"`
	SkillVersion    string         `json:"skill_version"`
	PinnedFunction  string         `json:"pinned_function"`
	UserPrompt      string         `json:"user_prompt"`
	Status          string         `json:"status"`
	ResolvedInputs  map[string]any `json:"resolved_inputs,omitempty"`
	FunctionOutputs map[string]any `json:"function_outputs,omitempty"`
	Headline        string         `json:"headline"`
	Explanation     string         `json:"explanation"`
	RefusalNotice   string         `json:"refusal_notice,omitempty"`
	ProposedAction  map[string]any `json:"proposed_action,omitempty"`
	DurationMS      float64        `json:"duration_ms"`
	CreatedAt       string         `json:"created_at"`
}

type Service struct {
	db        *sqlutil.DB
	model     snapshot.Provider
	functions *functions.Service
}

func NewService(ctx context.Context, db *sql.DB, model snapshot.Provider, fnSvc *functions.Service) (*Service, error) {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ontology_skill_revision(namespace VARCHAR(64) NOT NULL,id VARCHAR(192) NOT NULL,version VARCHAR(80) NOT NULL,revision BIGINT NOT NULL,payload TEXT NOT NULL,PRIMARY KEY(namespace,id,version,revision))`)
	if err != nil {
		return nil, err
	}
	_, err = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ontology_skill_run(namespace VARCHAR(64) NOT NULL,run_id VARCHAR(80) NOT NULL,skill_id VARCHAR(192) NOT NULL,skill_version VARCHAR(80) NOT NULL,pinned_function VARCHAR(256) NOT NULL,user_prompt TEXT NOT NULL,status VARCHAR(48) NOT NULL,resolved_inputs TEXT NOT NULL,function_outputs TEXT NOT NULL,headline TEXT NOT NULL,explanation TEXT NOT NULL,refusal_notice TEXT NOT NULL,proposed_action TEXT NOT NULL,duration_ms DOUBLE PRECISION NOT NULL,created_at VARCHAR(48) NOT NULL,PRIMARY KEY(namespace,run_id))`)
	if err != nil {
		return nil, err
	}
	return &Service{db: sqlutil.Wrap(db), model: model, functions: fnSvc}, nil
}

func (s *Service) currentModel() *schema.OntologyModel {
	if s != nil && s.model != nil && s.model.CurrentModel() != nil {
		return s.model.CurrentModel()
	}
	if s != nil && s.functions != nil {
		return s.functions.CurrentModel()
	}
	return nil
}

func (s *Service) Functions() *functions.Service {
	if s == nil {
		return nil
	}
	return s.functions
}

func (s *Service) Catalog() map[string]any {
	type actionItem struct {
		ID           string `json:"id"`
		Name         string `json:"name"`
		TargetEntity string `json:"target_entity"`
	}
	type objectItem struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	actions := []actionItem{}
	objects := []objectItem{}
	if m := s.currentModel(); m != nil {
		for _, a := range m.Actions {
			label := strings.TrimSpace(a.Alias)
			if label == "" {
				label = strings.TrimSpace(a.Name)
			}
			if label == "" {
				label = a.ID
			}
			actions = append(actions, actionItem{ID: a.ID, Name: label, TargetEntity: a.TargetEntity})
		}
		for id, e := range m.EntityTypes {
			label := strings.TrimSpace(e.Alias)
			if label == "" {
				label = id
			}
			objects = append(objects, objectItem{ID: id, Name: label})
		}
	}
	return map[string]any{
		"actions":      actions,
		"entity_types": objects,
	}
}

func (s *Service) Get(ctx context.Context, ns, id, version string) (*Definition, error) {
	var raw string
	err := s.db.QueryRowContext(
		ctx,
		`SELECT payload FROM ontology_skill_revision WHERE namespace=? AND id=? AND version=? ORDER BY revision DESC LIMIT 1`,
		ns,
		id,
		version,
	).Scan(&raw)
	if err != nil {
		return nil, err
	}
	var d Definition
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		return nil, err
	}
	return &d, nil
}

// GetLatest resolves the highest published version of a Skill, falling back to its highest draft version.
func (s *Service) GetLatest(ctx context.Context, ns, id string) (*Definition, error) {
	items, err := s.List(ctx, ns)
	if err != nil {
		return nil, err
	}
	var bestPublished *Definition
	var bestDraft *Definition
	for i := range items {
		d := items[i]
		if d.ID != id {
			continue
		}
		copyDef := d
		if d.Status == "published" {
			if bestPublished == nil || copyDef.Version >= bestPublished.Version {
				bestPublished = &copyDef
			}
		} else {
			if bestDraft == nil || copyDef.Version >= bestDraft.Version {
				bestDraft = &copyDef
			}
		}
	}
	if bestPublished != nil {
		return bestPublished, nil
	}
	if bestDraft != nil {
		return bestDraft, nil
	}
	return nil, sql.ErrNoRows
}

func (s *Service) List(ctx context.Context, ns string) ([]Definition, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT a.payload FROM ontology_skill_revision a WHERE a.namespace=? AND a.revision=(SELECT MAX(b.revision) FROM ontology_skill_revision b WHERE b.namespace=a.namespace AND b.id=a.id AND b.version=a.version) ORDER BY a.id,a.version`,
		ns,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Definition{}
	for rows.Next() {
		var raw string
		var d Definition
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &d); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Service) Validate(ctx context.Context, ns string, d *Definition) (*functions.Definition, error) {
	bad := func(msg string) error { return fmt.Errorf("%w: %s", ErrInvalid, msg) }
	d.ID = strings.TrimSpace(d.ID)
	d.Name = strings.TrimSpace(d.Name)
	d.Version = strings.TrimSpace(d.Version)
	if d.ID == "" || d.ID == "invoke" || !skillIDPattern.MatchString(d.ID) || len(d.ID) > 192 {
		return nil, bad("技能标识无效")
	}
	if d.Name == "" || len(d.Name) > 256 || !semverPattern.MatchString(d.Version) || len(d.Version) > 80 {
		return nil, bad("技能名称或语义版本号无效")
	}
	if d.Status != "" && d.Status != "draft" {
		return nil, bad("保存入口仅接受草稿状态")
	}
	d.Category = strings.TrimSpace(d.Category)
	if len(d.Category) > 128 || len(d.Description) > 4000 || len(d.ResponseGuide) > 8000 {
		return nil, bad("技能分类、说明或解读模板过长")
	}
	if len(d.Triggers) > 32 || len(d.MountedSurfaces) > 16 {
		return nil, bad("触发词或挂载页面数量超出上限")
	}

	d.FunctionPin.FunctionID = strings.TrimSpace(d.FunctionPin.FunctionID)
	d.FunctionPin.FunctionVersion = strings.TrimSpace(d.FunctionPin.FunctionVersion)
	if d.FunctionPin.FunctionID == "" || d.FunctionPin.FunctionVersion == "" {
		return nil, bad("技能必须显式绑定具体 Function 标识与版本号（禁止内嵌独立公式）")
	}
	if s.functions == nil {
		return nil, bad("函数契约服务未就绪，无法校验函数绑定")
	}
	boundFn, err := s.functions.Get(ctx, ns, d.FunctionPin.FunctionID, d.FunctionPin.FunctionVersion)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, bad(fmt.Sprintf("绑定的函数 %s@%s 不存在", d.FunctionPin.FunctionID, d.FunctionPin.FunctionVersion))
		}
		return nil, err
	}
	if boundFn.BindingStatus != "ready" {
		return nil, bad(fmt.Sprintf("绑定的函数 %s@%s 执行器尚未就绪", d.FunctionPin.FunctionID, d.FunctionPin.FunctionVersion))
	}

	knownInputs := map[string]bool{}
	for _, p := range boundFn.Spec.Inputs {
		knownInputs[p.Name] = true
	}
	seenParam := map[string]bool{}
	for i := range d.FunctionPin.ParamBindings {
		pb := &d.FunctionPin.ParamBindings[i]
		pb.FunctionParam = strings.TrimSpace(pb.FunctionParam)
		if pb.FunctionParam == "" || !knownInputs[pb.FunctionParam] || seenParam[pb.FunctionParam] {
			return nil, bad(fmt.Sprintf("参数映射 %q 不属于绑定函数 %s@%s 的入参签名", pb.FunctionParam, boundFn.Spec.ID, boundFn.Spec.Version))
		}
		seenParam[pb.FunctionParam] = true
		pb.EntityTypeHint = strings.TrimSpace(pb.EntityTypeHint)
		if pb.EntityTypeHint != "" {
			if m := s.currentModel(); m != nil {
				if _, ok := m.EntityTypes[pb.EntityTypeHint]; !ok {
					return nil, bad("参数映射关联的对象类型不存在: " + pb.EntityTypeHint)
				}
			}
		}
	}

	d.ActionProposal.ActionID = strings.TrimSpace(d.ActionProposal.ActionID)
	if d.ActionProposal.ActionID != "" {
		if m := s.currentModel(); m != nil {
			if !slices.ContainsFunc(m.Actions, func(a schema.ActionDef) bool { return a.ID == d.ActionProposal.ActionID }) {
				return nil, bad("候选提案绑定的行动类型不存在: " + d.ActionProposal.ActionID)
			}
		}
	}

	if d.Triggers == nil {
		d.Triggers = []string{}
	}
	if d.MountedSurfaces == nil {
		d.MountedSurfaces = []string{}
	}
	if d.FunctionPin.ParamBindings == nil {
		d.FunctionPin.ParamBindings = []ParamBinding{}
	}
	d.Status = "draft"
	return boundFn, nil
}

func (s *Service) Save(ctx context.Context, ns string, actor groups.Actor, d Definition, create bool) (*Definition, error) {
	if actor.ID == "" {
		return nil, groups.ErrForbidden
	}
	if _, err := s.Validate(ctx, ns, &d); err != nil {
		return nil, err
	}
	current, err := s.Get(ctx, ns, d.ID, d.Version)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if create {
		if err == nil || d.Revision != 0 {
			return nil, ErrConflict
		}
		d.Revision = 1
		d.Owner = actor.ID
	} else {
		if err != nil {
			return nil, err
		}
		if !actor.Admin && current.Owner != actor.ID {
			return nil, groups.ErrForbidden
		}
		if current.Status != "draft" || current.Revision != d.Revision {
			return nil, ErrConflict
		}
		d.Owner = current.Owner
		d.Revision++
	}
	d.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	payload, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	_, err = s.db.ExecContext(
		ctx,
		`INSERT INTO ontology_skill_revision(namespace,id,version,revision,payload) VALUES(?,?,?,?,?)`,
		ns,
		d.ID,
		d.Version,
		d.Revision,
		string(payload),
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") || strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return nil, ErrConflict
		}
		return nil, err
	}
	return &d, nil
}

// Publish freezes a Skill version after verifying its pinned Function version is immutable ("published").
func (s *Service) Publish(ctx context.Context, ns string, actor groups.Actor, id, version string) (*Definition, error) {
	id = strings.TrimSpace(id)
	version = strings.TrimSpace(version)
	if id == "" || version == "" {
		return nil, fmt.Errorf("%w: 发布技能需要指定标识与版本号", ErrInvalid)
	}
	if actor.ID == "" {
		return nil, groups.ErrForbidden
	}
	current, err := s.Get(ctx, ns, id, version)
	if err != nil {
		return nil, err
	}
	if !actor.Admin && current.Owner != actor.ID {
		return nil, groups.ErrForbidden
	}
	if s.functions == nil {
		return nil, fmt.Errorf("%w: 函数契约服务未就绪", ErrInvalid)
	}
	boundFn, err := s.functions.Get(ctx, ns, current.FunctionPin.FunctionID, current.FunctionPin.FunctionVersion)
	if err != nil {
		return nil, fmt.Errorf("%w: 绑定的函数 %s@%s 不存在", ErrInvalid, current.FunctionPin.FunctionID, current.FunctionPin.FunctionVersion)
	}
	if boundFn.Spec.Status != "published" {
		return nil, fmt.Errorf("%w: 技能发布要求所绑定函数 %s@%s 必须处于已发布冻结状态 (published)，当前为 %s", ErrInvalid, boundFn.Spec.ID, boundFn.Spec.Version, boundFn.Spec.Status)
	}
	if current.Status == "published" {
		return current, nil
	}
	next := *current
	next.Status = "published"
	next.Revision = current.Revision + 1
	next.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	payload, err := json.Marshal(next)
	if err != nil {
		return nil, err
	}
	_, err = s.db.ExecContext(
		ctx,
		`INSERT INTO ontology_skill_revision(namespace,id,version,revision,payload) VALUES(?,?,?,?,?)`,
		ns,
		next.ID,
		next.Version,
		next.Revision,
		string(payload),
	)
	if err != nil {
		return nil, err
	}
	return &next, nil
}

// Delete removes a draft Skill version owned by the actor while protecting immutable published versions.
func (s *Service) Delete(ctx context.Context, ns string, actor groups.Actor, id, version string) error {
	id = strings.TrimSpace(id)
	version = strings.TrimSpace(version)
	if id == "" || version == "" {
		return fmt.Errorf("%w: 删除技能草稿需要指定标识与版本号", ErrInvalid)
	}
	if actor.ID == "" {
		return groups.ErrForbidden
	}
	current, err := s.Get(ctx, ns, id, version)
	if err != nil {
		return err
	}
	if !actor.Admin && current.Owner != actor.ID {
		return groups.ErrForbidden
	}
	if current.Status == "published" {
		return fmt.Errorf("%w: 已发布的技能版本不可删除", ErrConflict)
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM ontology_skill_revision WHERE namespace=? AND id=? AND version=?`, ns, id, version)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Service) RecordRun(ctx context.Context, ns string, rec SkillRunRecord) (*SkillRunRecord, error) {
	rec.SkillID = strings.TrimSpace(rec.SkillID)
	if rec.SkillID == "" {
		return nil, fmt.Errorf("%w: 缺少技能标识", ErrInvalid)
	}
	now := time.Now().UTC()
	if strings.TrimSpace(rec.RunID) == "" {
		rec.RunID = fmt.Sprintf("SRUN-%d", now.UnixNano())
	}
	if strings.TrimSpace(rec.CreatedAt) == "" {
		rec.CreatedAt = now.Format(time.RFC3339Nano)
	}
	if rec.ResolvedInputs == nil {
		rec.ResolvedInputs = map[string]any{}
	}
	if rec.FunctionOutputs == nil {
		rec.FunctionOutputs = map[string]any{}
	}
	inRaw, _ := json.Marshal(rec.ResolvedInputs)
	outRaw, _ := json.Marshal(rec.FunctionOutputs)
	propRaw, _ := json.Marshal(rec.ProposedAction)
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO ontology_skill_run(namespace,run_id,skill_id,skill_version,pinned_function,user_prompt,status,resolved_inputs,function_outputs,headline,explanation,refusal_notice,proposed_action,duration_ms,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		ns,
		rec.RunID,
		rec.SkillID,
		rec.SkillVersion,
		rec.PinnedFunction,
		rec.UserPrompt,
		rec.Status,
		string(inRaw),
		string(outRaw),
		rec.Headline,
		rec.Explanation,
		rec.RefusalNotice,
		string(propRaw),
		rec.DurationMS,
		rec.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (s *Service) ListRuns(ctx context.Context, ns, skillID string) ([]SkillRunRecord, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT run_id,skill_id,skill_version,pinned_function,user_prompt,status,resolved_inputs,function_outputs,headline,explanation,refusal_notice,proposed_action,duration_ms,created_at FROM ontology_skill_run WHERE namespace=? AND skill_id=? ORDER BY created_at DESC,run_id DESC LIMIT 50`,
		ns,
		strings.TrimSpace(skillID),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SkillRunRecord{}
	for rows.Next() {
		var rec SkillRunRecord
		var inRaw, outRaw, propRaw string
		if err := rows.Scan(
			&rec.RunID,
			&rec.SkillID,
			&rec.SkillVersion,
			&rec.PinnedFunction,
			&rec.UserPrompt,
			&rec.Status,
			&inRaw,
			&outRaw,
			&rec.Headline,
			&rec.Explanation,
			&rec.RefusalNotice,
			&propRaw,
			&rec.DurationMS,
			&rec.CreatedAt,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(inRaw), &rec.ResolvedInputs)
		_ = json.Unmarshal([]byte(outRaw), &rec.FunctionOutputs)
		if propRaw != "" && propRaw != "null" {
			_ = json.Unmarshal([]byte(propRaw), &rec.ProposedAction)
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (s *Service) DeleteRun(ctx context.Context, ns string, actor groups.Actor, skillID, runID string) error {
	if actor.ID == "" {
		return groups.ErrForbidden
	}
	res, err := s.db.ExecContext(
		ctx,
		`DELETE FROM ontology_skill_run WHERE namespace=? AND skill_id=? AND run_id=?`,
		ns,
		strings.TrimSpace(skillID),
		strings.TrimSpace(runID),
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

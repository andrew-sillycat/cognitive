package governance

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"dintal.io/harvest/foundry/cluster"
	"dintal.io/ontology/schema"
	"dintal.io/ontology/store/sqlutil"
)

// GovernanceClassificationStore persists classification runs and human
// decisions. A run is an immutable snapshot; decisions are stored separately
// so a report can be reproduced after a process restart.
type GovernanceClassificationStore interface {
	SaveRun(ctx context.Context, run *GovernanceClassificationRun) error
	LatestRun(ctx context.Context) (*GovernanceClassificationRun, error)
	SaveDecision(ctx context.Context, decision *GovernanceClassificationDecision) error
	ListDecisions(ctx context.Context, runID string) ([]GovernanceClassificationDecision, error)
}

// GovernanceClassificationRun is the durable output of one deterministic
// classification pass.
type GovernanceClassificationRun struct {
	ID               string                   `json:"id"`
	Algorithm        string                   `json:"algorithm"`
	AlgorithmVersion string                   `json:"algorithm_version"`
	SourceScope      []string                 `json:"source_scope"`
	Status           string                   `json:"status"`
	StartedAt        time.Time                `json:"started_at"`
	CompletedAt      time.Time                `json:"completed_at"`
	Cards            []GovernanceClassifyCard `json:"cards"`
}

// GovernanceClassificationDecision is an explicit human action on a card.
type GovernanceClassificationDecision struct {
	ID                   string    `json:"id"`
	RunID                string    `json:"run_id"`
	CardID               string    `json:"card_id"`
	Decision             string    `json:"decision"` // confirm | reject
	TargetClassification string    `json:"target_classification,omitempty"`
	Reason               string    `json:"reason,omitempty"`
	Actor                string    `json:"actor,omitempty"`
	CreatedAt            time.Time `json:"created_at"`
}

type GovernanceClassificationRunRequest struct {
	SourceIDs []string `json:"source_ids,omitempty"`
}

type GovernanceClassificationDecisionRequest struct {
	RunID                string `json:"run_id"`
	CardID               string `json:"card_id"`
	Decision             string `json:"decision"`
	TargetClassification string `json:"target_classification,omitempty"`
	Reason               string `json:"reason,omitempty"`
	Actor                string `json:"actor,omitempty"`
}

const (
	GovernanceClassificationAlgorithm        = "ontology-rule-classification"
	GovernanceClassificationAlgorithmVersion = "1"
	GovernanceClassificationRunCompleted     = "completed"
	GovernanceClassificationRunFailed        = "failed"
)

// MemGovernanceClassificationStore is used by tests and by a deliberately
// degraded local process when a SQL store cannot be opened.
type MemGovernanceClassificationStore struct {
	mu        sync.RWMutex
	runs      map[string]*GovernanceClassificationRun
	decisions map[string]GovernanceClassificationDecision
}

func NewMemGovernanceClassificationStore() *MemGovernanceClassificationStore {
	return &MemGovernanceClassificationStore{
		runs:      map[string]*GovernanceClassificationRun{},
		decisions: map[string]GovernanceClassificationDecision{},
	}
}

func (s *MemGovernanceClassificationStore) SaveRun(_ context.Context, run *GovernanceClassificationRun) error {
	if run == nil || strings.TrimSpace(run.ID) == "" {
		return fmt.Errorf("governance classification: run id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runs[run.ID] = cloneClassificationRun(run)
	return nil
}

func (s *MemGovernanceClassificationStore) LatestRun(_ context.Context) (*GovernanceClassificationRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var latest *GovernanceClassificationRun
	for _, run := range s.runs {
		if latest == nil || run.CompletedAt.After(latest.CompletedAt) {
			latest = run
		}
	}
	if latest == nil {
		return nil, nil
	}
	return cloneClassificationRun(latest), nil
}

func (s *MemGovernanceClassificationStore) SaveDecision(_ context.Context, decision *GovernanceClassificationDecision) error {
	if decision == nil || strings.TrimSpace(decision.ID) == "" {
		return fmt.Errorf("governance classification: decision id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.decisions[decision.ID] = *decision
	return nil
}

func (s *MemGovernanceClassificationStore) ListDecisions(_ context.Context, runID string) ([]GovernanceClassificationDecision, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]GovernanceClassificationDecision, 0)
	for _, decision := range s.decisions {
		if decision.RunID == runID {
			out = append(out, decision)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

// SQLGovernanceClassificationStore stores the run payload as JSON. Keeping
// the payload together makes the contract forward compatible while the
// indexed identity/status fields remain available for operational queries.
type SQLGovernanceClassificationStore struct {
	db      *sqlutil.DB
	dialect string
}

func NewSQLGovernanceClassificationStore(ctx context.Context, db *sql.DB, dialect string) (*SQLGovernanceClassificationStore, error) {
	if db == nil {
		return nil, fmt.Errorf("governance classification: nil database")
	}
	s := &SQLGovernanceClassificationStore{db: sqlutil.WrapWithDialect(db, dialect), dialect: dialect}
	if err := s.ensureSchema(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *SQLGovernanceClassificationStore) ensureSchema(ctx context.Context) error {
	// VARCHAR/TEXT are standard across PostgreSQL and SQLite. Avoid
	// dialect-specific timestamp functions; the application writes RFC3339.
	statements := []string{
		`CREATE TABLE IF NOT EXISTS governance_classification_run (
			id VARCHAR(128) NOT NULL PRIMARY KEY,
			status VARCHAR(32) NOT NULL,
			algorithm VARCHAR(128) NOT NULL,
			algorithm_version VARCHAR(32) NOT NULL,
			source_scope TEXT NOT NULL,
			run_json TEXT NOT NULL,
			started_at VARCHAR(64) NOT NULL,
			completed_at VARCHAR(64) NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS governance_classification_decision (
			id VARCHAR(128) NOT NULL PRIMARY KEY,
			run_id VARCHAR(128) NOT NULL,
			card_id VARCHAR(256) NOT NULL,
			decision VARCHAR(32) NOT NULL,
			decision_json TEXT NOT NULL,
			created_at VARCHAR(64) NOT NULL
		)`,
	}
	for _, statement := range statements {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("governance classification schema: %w", err)
		}
	}
	return nil
}

func (s *SQLGovernanceClassificationStore) SaveRun(ctx context.Context, run *GovernanceClassificationRun) error {
	if run == nil || strings.TrimSpace(run.ID) == "" {
		return fmt.Errorf("governance classification: run id is required")
	}
	raw, err := json.Marshal(run)
	if err != nil {
		return fmt.Errorf("marshal classification run: %w", err)
	}
	scope, err := json.Marshal(run.SourceScope)
	if err != nil {
		return fmt.Errorf("marshal classification source scope: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM governance_classification_run WHERE id = ?`, run.ID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO governance_classification_run
		(id,status,algorithm,algorithm_version,source_scope,run_json,started_at,completed_at)
		VALUES (?,?,?,?,?,?,?,?)`, run.ID, run.Status, run.Algorithm, run.AlgorithmVersion,
		string(scope), string(raw), run.StartedAt.UTC().Format(time.RFC3339Nano), run.CompletedAt.UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLGovernanceClassificationStore) LatestRun(ctx context.Context) (*GovernanceClassificationRun, error) {
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT run_json FROM governance_classification_run ORDER BY completed_at DESC LIMIT 1`).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var run GovernanceClassificationRun
	if err := json.Unmarshal([]byte(raw), &run); err != nil {
		return nil, fmt.Errorf("decode classification run: %w", err)
	}
	return &run, nil
}

func (s *SQLGovernanceClassificationStore) SaveDecision(ctx context.Context, decision *GovernanceClassificationDecision) error {
	if decision == nil || strings.TrimSpace(decision.ID) == "" {
		return fmt.Errorf("governance classification: decision id is required")
	}
	raw, err := json.Marshal(decision)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM governance_classification_decision WHERE id = ?`, decision.ID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO governance_classification_decision
		(id,run_id,card_id,decision,decision_json,created_at) VALUES (?,?,?,?,?,?)`,
		decision.ID, decision.RunID, decision.CardID, decision.Decision, string(raw), decision.CreatedAt.UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLGovernanceClassificationStore) ListDecisions(ctx context.Context, runID string) ([]GovernanceClassificationDecision, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT decision_json FROM governance_classification_decision WHERE run_id = ? ORDER BY created_at ASC`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]GovernanceClassificationDecision, 0)
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var decision GovernanceClassificationDecision
		if err := json.Unmarshal([]byte(raw), &decision); err != nil {
			return nil, err
		}
		out = append(out, decision)
	}
	return out, rows.Err()
}

// WithClassificationStore injects the durable run store.
func (s *GovernanceProjectionService) WithClassificationStore(store GovernanceClassificationStore) *GovernanceProjectionService {
	if store != nil {
		s.classificationStore = store
	}
	return s
}

// WithDataSupply injects the real source registry used by classification.
func (s *GovernanceProjectionService) WithDataSupply(store DataSupplyStore) *GovernanceProjectionService {
	s.dataSupply = store
	return s
}

// RunClassification executes the deterministic ontology rule classifier over
// currently registered source objects. It never invents sample rows or file
// content: files without a profile are explicitly marked content_required.
func (s *GovernanceProjectionService) RunClassification(ctx context.Context, req GovernanceClassificationRunRequest) (*GovernanceClassificationRun, error) {
	if s == nil || s.dataSupply == nil {
		return nil, fmt.Errorf("governance classification: data source registry is unavailable")
	}
	if s.classificationStore == nil {
		s.classificationStore = NewMemGovernanceClassificationStore()
	}
	started := time.Now().UTC()
	records, err := s.dataSupply.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("governance classification: list data sources: %w", err)
	}
	allowed := make(map[string]bool, len(req.SourceIDs))
	for _, id := range req.SourceIDs {
		if strings.TrimSpace(id) != "" {
			allowed[id] = true
		}
	}
	model := s.snapshotModel()
	rules := classificationRules(model)
	cards := make([]GovernanceClassifyCard, 0)
	scope := make([]string, 0, len(records))
	sort.Slice(records, func(i, j int) bool {
		if records[i] == nil || records[j] == nil {
			return records[i] != nil
		}
		return records[i].ID < records[j].ID
	})
	for _, record := range records {
		if record == nil || (len(allowed) > 0 && !allowed[record.ID]) {
			continue
		}
		scope = append(scope, record.ID)
		if len(record.Objects) == 0 && (record.Category == "file" || record.Category == "upload") {
			card := classifySourceObject(model, rules, record, DataSourceObject{Name: record.Name})
			card.ID = record.ID + ":__source__"
			card.Reason = "文件源尚未发现文件对象或正文画像，分类被暂停"
			cards = append(cards, card)
			continue
		}
		for _, object := range record.Objects {
			cards = append(cards, classifySourceObject(model, rules, record, object))
		}
	}
	completed := time.Now().UTC()
	run := &GovernanceClassificationRun{
		ID:        "classify-" + completed.Format("20060102T150405.000000000Z"),
		Algorithm: GovernanceClassificationAlgorithm, AlgorithmVersion: GovernanceClassificationAlgorithmVersion,
		SourceScope: scope, Status: GovernanceClassificationRunCompleted, StartedAt: started, CompletedAt: completed, Cards: cards,
	}
	if err := s.classificationStore.SaveRun(ctx, run); err != nil {
		return nil, fmt.Errorf("governance classification: save run: %w", err)
	}
	return cloneClassificationRun(run), nil
}

// DecideClassification persists a human decision and is intentionally
// separate from ontology bindings and deterministic rule results.
func (s *GovernanceProjectionService) DecideClassification(ctx context.Context, req GovernanceClassificationDecisionRequest) (*GovernanceClassificationDecision, error) {
	if strings.TrimSpace(req.RunID) == "" || strings.TrimSpace(req.CardID) == "" {
		return nil, fmt.Errorf("governance classification: run_id and card_id are required")
	}
	if req.Decision != "confirm" && req.Decision != "reject" {
		return nil, fmt.Errorf("governance classification: invalid decision %q (want confirm|reject)", req.Decision)
	}
	if s.classificationStore == nil {
		s.classificationStore = NewMemGovernanceClassificationStore()
	}
	run, err := s.classificationStore.LatestRun(ctx)
	if err != nil {
		return nil, err
	}
	if run == nil || run.ID != req.RunID {
		return nil, fmt.Errorf("governance classification run %q not found", req.RunID)
	}
	found := false
	for _, card := range run.Cards {
		if card.ID == req.CardID {
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("governance classification card %q not found", req.CardID)
	}
	now := time.Now().UTC()
	decision := &GovernanceClassificationDecision{
		ID: fmt.Sprintf("decision-%d", now.UnixNano()), RunID: req.RunID, CardID: req.CardID,
		Decision: req.Decision, TargetClassification: strings.TrimSpace(req.TargetClassification), Reason: strings.TrimSpace(req.Reason),
		Actor: strings.TrimSpace(req.Actor), CreatedAt: now,
	}
	if err := s.classificationStore.SaveDecision(ctx, decision); err != nil {
		return nil, err
	}
	return decision, nil
}

func (s *GovernanceProjectionService) latestClassificationReport(ctx context.Context) (*GovernanceClassifyReportResponse, error) {
	if s.classificationStore == nil {
		s.classificationStore = NewMemGovernanceClassificationStore()
	}
	run, err := s.classificationStore.LatestRun(ctx)
	if err != nil {
		return nil, err
	}
	if run == nil {
		return &GovernanceClassifyReportResponse{
			Stats:      GovernanceClassifyStats{},
			TableCards: []GovernanceClassifyCard{}, FileCards: []GovernanceClassifyCard{},
			Gap: &GovernanceGap{Ready: false, Reason: "尚未生成分类运行；请先读取真实数据源并生成分类画像"},
		}, nil
	}
	decisions, err := s.classificationStore.ListDecisions(ctx, run.ID)
	if err != nil {
		return nil, err
	}
	byCard := map[string]GovernanceClassificationDecision{}
	for _, decision := range decisions {
		byCard[decision.CardID] = decision
	}
	tables := make([]GovernanceClassifyCard, 0)
	files := make([]GovernanceClassifyCard, 0)
	stats := GovernanceClassifyStats{}
	for _, original := range run.Cards {
		card := original
		if decision, ok := byCard[card.ID]; ok {
			if decision.Decision == "confirm" {
				card.Status = "confirmed"
				if decision.TargetClassification != "" {
					card.Classification = decision.TargetClassification
				}
			} else if decision.Decision == "reject" {
				card.Status = "rejected"
			}
		}
		switch card.Status {
		case "auto":
			stats.AutoClassified++
		case "pending":
			stats.Pending++
		case "confirmed":
			stats.Confirmed++
		case "rejected":
			stats.Rejected++
		}
		stats.Total++
		if card.SrcType == "file" || card.SrcType == "upload" {
			files = append(files, card)
		} else {
			tables = append(tables, card)
		}
	}
	response := &GovernanceClassifyReportResponse{
		RunID: run.ID, Algorithm: run.Algorithm, AlgorithmVersion: run.AlgorithmVersion,
		CompletedAt: &run.CompletedAt, Stats: stats, TableCards: tables, FileCards: files,
	}
	if len(run.Cards) == 0 {
		response.Gap = &GovernanceGap{Ready: false, Reason: "本次运行的真实数据源没有可分类对象"}
	} else {
		response.Gap = &GovernanceGap{Ready: true, Reason: ""}
	}
	return response, nil
}

func (s *GovernanceProjectionService) snapshotModel() *schema.OntologyModel {
	if s == nil || s.snapshot == nil {
		return nil
	}
	return s.snapshot.CurrentModel()
}

func classificationRules(model *schema.OntologyModel) []cluster.ClassifyRule {
	if model == nil {
		return nil
	}
	byCategory := map[string][]string{}
	for entityID, entity := range model.EntityTypes {
		category := model.DomainLabel(entity.CognitiveDomain)
		if category == "" || category == "未分类" {
			category = entity.Alias
		}
		if category == "" {
			category = entityID
		}
		keywords := []string{entityID, entity.Alias, entity.CognitiveDomain, category}
		for _, mapping := range entity.BoundMappings {
			keywords = append(keywords, mapping.Key, mapping.BindsEntity)
			for key, value := range mapping.Descriptor {
				if isClassificationDescriptor(key) {
					keywords = append(keywords, value)
				}
			}
		}
		byCategory[category] = append(byCategory[category], uniqueNonEmpty(keywords)...)
	}
	categories := make([]string, 0, len(byCategory))
	for category := range byCategory {
		categories = append(categories, category)
	}
	sort.Strings(categories)
	rules := make([]cluster.ClassifyRule, 0, len(categories))
	for _, category := range categories {
		rules = append(rules, cluster.ClassifyRule{Category: category, Keywords: uniqueNonEmpty(byCategory[category]), Weight: 1})
	}
	return rules
}

func isClassificationDescriptor(key string) bool {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "source_object", "object", "object_name", "table", "table_name", "source_name", "source_ref", "topic":
		return true
	default:
		return false
	}
}

func classifySourceObject(model *schema.OntologyModel, rules []cluster.ClassifyRule, record *DataSourceRecord, object DataSourceObject) GovernanceClassifyCard {
	card := GovernanceClassifyCard{
		ID: record.ID + ":" + object.Name, SourceID: record.ID, Src: record.Name, SrcType: record.Category,
		Name: object.Name, Status: "unknown", Method: "rule_match", Evidence: []string{}, Reason: "没有命中当前 Ontology 分类规则",
	}
	if record.Category == "file" || record.Category == "upload" {
		card.Status = "content_required"
		card.Method = "content_profile"
		card.Reason = "文件注册记录没有正文或画像，分类被暂停"
		return card
	}
	if bindingCategory, evidence := bindingCategoryForObject(model, record, object); bindingCategory != "" {
		card.Classification, card.Confidence, card.Status = bindingCategory, 1, "bound"
		card.Method, card.Evidence, card.Reason = "ontology_binding", evidence, "Ontology 已声明来源绑定；不计入 AI 自动分类"
		return card
	}
	text := object.Name
	if object.Label != nil {
		text += " " + *object.Label
	}
	result := cluster.ByRule([]cluster.ClassifyItem{{ID: card.ID, Text: text}}, rules)
	if len(result) == 0 {
		return card
	}
	classified := result[0]
	if classified.Category == "" {
		return card
	}
	card.Classification, card.Confidence = classified.Category, classified.Score
	card.Evidence = append([]string{}, classified.Evidence...)
	card.Reason = "规则命中来源对象名称或标签"
	switch {
	case classified.Score >= 0.9:
		card.Status = "auto"
	case classified.Score >= 0.5:
		card.Status = "pending"
	default:
		card.Status = "unknown"
	}
	return card
}

func bindingCategoryForObject(model *schema.OntologyModel, record *DataSourceRecord, object DataSourceObject) (string, []string) {
	if model == nil {
		return "", nil
	}
	for entityID, entity := range model.EntityTypes {
		category := model.DomainLabel(entity.CognitiveDomain)
		if category == "" || category == "未分类" {
			category = entity.Alias
		}
		if category == "" {
			category = entityID
		}
		for _, mapping := range entity.BoundMappings {
			for key, value := range mapping.Descriptor {
				if !isClassificationDescriptor(key) {
					continue
				}
				if sameResourceName(value, object.Name) || sameResourceName(value, record.ID) || sameResourceName(value, record.Name) {
					return category, []string{"binding:" + mapping.Key, key + "=" + value}
				}
			}
			if sameResourceName(mapping.Key, object.Name) || sameResourceName(mapping.Key, record.ID) {
				return category, []string{"binding:" + mapping.Key}
			}
		}
	}
	return "", nil
}

func sameResourceName(a, b string) bool {
	normalize := func(value string) string {
		value = strings.ToLower(strings.TrimSpace(value))
		value = strings.TrimPrefix(value, "table:")
		value = strings.TrimPrefix(value, "object:")
		return strings.Trim(value, "/")
	}
	return normalize(a) != "" && normalize(a) == normalize(b)
}

func uniqueNonEmpty(values []string) []string {
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func cloneClassificationRun(run *GovernanceClassificationRun) *GovernanceClassificationRun {
	if run == nil {
		return nil
	}
	raw, err := json.Marshal(run)
	if err != nil {
		return run
	}
	var copy GovernanceClassificationRun
	if json.Unmarshal(raw, &copy) != nil {
		return run
	}
	return &copy
}

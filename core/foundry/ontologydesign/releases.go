package ontologydesign

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

type ReleaseSummary struct {
	Seq            int    `json:"seq"`
	SnapshotDigest string `json:"snapshot_digest"`
	Domain         string `json:"domain"`
	Semver         string `json:"semver"`
	ParentDigest   string `json:"parent_digest,omitempty"`
	ReleaseKind    string `json:"release_kind"` // "bootstrap" | "publish" | "rollback"
	RollbackTarget string `json:"rollback_target,omitempty"`
	Summary        string `json:"summary,omitempty"`
	EntityCount    int    `json:"entity_count"`
	RelationCount  int    `json:"relation_count"`
	ActionCount    int    `json:"action_count"`
	LogCount       int    `json:"log_count"`
	PublishedBy    string `json:"published_by"`
	PublishedAt    string `json:"published_at"`
	Active         bool   `json:"active"`
}

type ReleaseListResponse struct {
	Domain         string           `json:"domain"`
	CurrentBase    string           `json:"current_base"`
	CurrentVersion string           `json:"current_version"`
	DraftDirty     bool             `json:"draft_dirty"`
	DraftRevision  int              `json:"draft_revision"`
	Items          []ReleaseSummary `json:"items"`
}

type ReleaseDiffReport struct {
	Domain        string          `json:"domain"`
	FromRef       string          `json:"from_ref"`
	FromLabel     string          `json:"from_label"`
	ToRef         string          `json:"to_ref"`
	ToLabel       string          `json:"to_label"`
	AddedCount    int             `json:"added_count"`
	ModifiedCount int             `json:"modified_count"`
	DeletedCount  int             `json:"deleted_count"`
	Diffs         []DraftDiffItem `json:"diffs"`
}

type RollbackRequest struct {
	CurrentBase  string `json:"current_base"`
	TargetDigest string `json:"target_digest"`
	NewVersion   string `json:"new_version,omitempty"`
	Summary      string `json:"summary,omitempty"`
	DryRun       bool   `json:"dry_run,omitempty"`
}

type RollbackPreview struct {
	TargetRelease     ReleaseSummary  `json:"target_release"`
	PreservedLogTypes []string        `json:"preserved_log_types,omitempty"`
	Precheck          *PrecheckReport `json:"precheck"`
}

type RollbackOutcome struct {
	*PublishOutcome
	Release           ReleaseSummary `json:"release"`
	PreservedLogTypes []string       `json:"preserved_log_types,omitempty"`
}

func (s *Service) initReleaseTables(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ontology_release_snapshots (
		tenant_id TEXT NOT NULL,
		seq BIGINT NOT NULL,
		snapshot_digest TEXT NOT NULL,
		domain TEXT NOT NULL,
		semver TEXT NOT NULL,
		parent_digest TEXT NOT NULL DEFAULT '',
		release_kind TEXT NOT NULL DEFAULT 'publish',
		rollback_target TEXT NOT NULL DEFAULT '',
		summary TEXT NOT NULL DEFAULT '',
		model_yaml TEXT NOT NULL,
		entity_count INT NOT NULL DEFAULT 0,
		relation_count INT NOT NULL DEFAULT 0,
		action_count INT NOT NULL DEFAULT 0,
		log_count INT NOT NULL DEFAULT 0,
		published_by TEXT NOT NULL,
		published_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (tenant_id, seq)
	)`); err != nil {
		return fmt.Errorf("create ontology_release_snapshots: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_onto_rel_snap_lookup ON ontology_release_snapshots (tenant_id, domain, snapshot_digest)`); err != nil {
		return fmt.Errorf("index ontology_release_snapshots: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ontology_active_head (
		domain TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL,
		boot_digest TEXT NOT NULL DEFAULT '',
		active_digest TEXT NOT NULL,
		semver TEXT NOT NULL,
		generation BIGINT NOT NULL,
		model_yaml TEXT NOT NULL,
		updated_by TEXT NOT NULL,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		return fmt.Errorf("create ontology_active_head: %w", err)
	}
	return s.restoreActiveHeadOnBoot(ctx)
}

func (s *Service) restoreActiveHeadOnBoot(ctx context.Context) error {
	cur := s.snap.CurrentModel()
	pub, ok := s.snap.(Publisher)
	if cur == nil || !ok || strings.TrimSpace(cur.Domain) == "" {
		return nil
	}
	rawCur, err := yaml.Marshal(cur)
	if err != nil {
		return nil
	}
	curDigest := fmt.Sprintf("%x", sha256.Sum256(rawCur))

	var bootDigest, headDigest, headYAML string
	err = s.db.QueryRowContext(ctx,
		`SELECT boot_digest, active_digest, model_yaml FROM ontology_active_head WHERE domain = ?`,
		cur.Domain,
	).Scan(&bootDigest, &headDigest, &headYAML)
	if errors.Is(err, sql.ErrNoRows) || err != nil || headDigest == "" || headDigest == curDigest {
		return nil
	}
	// Only auto-restore online releases that evolved from this exact disk boot baseline.
	if bootDigest != curDigest {
		return nil
	}
	restored, parseErr := loader.Parse([]byte(headYAML))
	if parseErr != nil {
		return nil
	}
	_ = pub.Activate(ctx, restored)
	return nil
}

func modelDigestAndYAML(m *schema.OntologyModel) (string, string, error) {
	raw, err := yaml.Marshal(m)
	if err != nil {
		return "", "", fmt.Errorf("encode ontology snapshot: %w", err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw)), string(raw), nil
}

func (s *Service) ensureBootstrapSnapshot(ctx context.Context, tenant string, m *schema.OntologyModel, digest string) error {
	if m == nil || strings.TrimSpace(tenant) == "" {
		return nil
	}
	var existing int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM ontology_release_snapshots WHERE tenant_id = ? AND domain = ? AND snapshot_digest = ?`,
		tenant, m.Domain, digest,
	).Scan(&existing)
	if err != nil {
		return err
	}
	if existing > 0 {
		return nil
	}
	rawYAML, err := yaml.Marshal(m)
	if err != nil {
		return err
	}
	semver := strings.TrimSpace(m.Version)
	if semver == "" {
		semver = "0.1.0"
	}
	var nextSeq int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(seq), 0) + 1 FROM ontology_release_snapshots WHERE tenant_id = ?`,
		tenant,
	).Scan(&nextSeq); err != nil {
		return err
	}
	summary := fmt.Sprintf("初始生效基线（%d 对象 · %d 关系）", len(m.EntityTypes), len(m.Relations))
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO ontology_release_snapshots (
			tenant_id, seq, snapshot_digest, domain, semver, parent_digest, release_kind, rollback_target,
			summary, model_yaml, entity_count, relation_count, action_count, log_count, published_by, published_at
		) VALUES (?, ?, ?, ?, ?, '', 'bootstrap', '', ?, ?, ?, ?, ?, ?, 'system', CURRENT_TIMESTAMP)`,
		tenant, nextSeq, digest, m.Domain, semver, summary, string(rawYAML),
		len(m.EntityTypes), len(m.Relations), len(m.Actions), len(m.LogObjectTypes),
	)
	return err
}

func (s *Service) semverExists(ctx context.Context, tenant, domain, semver string) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM ontology_release_snapshots WHERE tenant_id = ? AND domain = ? AND semver = ?`,
		tenant, domain, semver,
	).Scan(&count)
	return count > 0, err
}

func (s *Service) nextAvailableSemver(ctx context.Context, tenant, domain, baseVer string) string {
	candidate := bumpPatchVersion(baseVer)
	for range 50 {
		used, err := s.semverExists(ctx, tenant, domain, candidate)
		if err != nil || !used {
			return candidate
		}
		candidate = bumpPatchVersion(candidate)
	}
	return candidate
}

func (s *Service) recordReleaseSnapshot(
	ctx context.Context,
	tenant, actor, prevDigest, releaseKind, rollbackTarget, summary string,
	candidate *schema.OntologyModel,
) (ReleaseSummary, error) {
	digest, rawYAML, err := modelDigestAndYAML(candidate)
	if err != nil {
		return ReleaseSummary{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ReleaseSummary{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var nextSeq int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(seq), 0) + 1 FROM ontology_release_snapshots WHERE tenant_id = ?`,
		tenant,
	).Scan(&nextSeq); err != nil {
		return ReleaseSummary{}, err
	}
	now := time.Now().UTC()
	if strings.TrimSpace(summary) == "" {
		if releaseKind == "rollback" && rollbackTarget != "" {
			summary = fmt.Sprintf("向前安全回滚至历史版本 v%s", rollbackTarget)
		} else {
			summary = fmt.Sprintf("在线发布本体快照 v%s", candidate.Version)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO ontology_release_snapshots (
			tenant_id, seq, snapshot_digest, domain, semver, parent_digest, release_kind, rollback_target,
			summary, model_yaml, entity_count, relation_count, action_count, log_count, published_by, published_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		tenant, nextSeq, digest, candidate.Domain, candidate.Version, prevDigest, releaseKind, rollbackTarget,
		summary, rawYAML, len(candidate.EntityTypes), len(candidate.Relations), len(candidate.Actions), len(candidate.LogObjectTypes),
		actor, now,
	); err != nil {
		return ReleaseSummary{}, err
	}

	var curGen int64
	err = tx.QueryRowContext(ctx, `SELECT generation FROM ontology_active_head WHERE domain = ?`, candidate.Domain).Scan(&curGen)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO ontology_active_head (domain, tenant_id, boot_digest, active_digest, semver, generation, model_yaml, updated_by, updated_at)
			 VALUES (?, ?, ?, ?, ?, 1, ?, ?, ?)`,
			candidate.Domain, tenant, prevDigest, digest, candidate.Version, rawYAML, actor, now,
		); err != nil {
			return ReleaseSummary{}, err
		}
	} else if err != nil {
		return ReleaseSummary{}, err
	} else {
		// If prevDigest is not the current active_digest (e.g. caller switched disk pack), reset boot_digest to prevDigest.
		var prevActive string
		_ = tx.QueryRowContext(ctx, `SELECT active_digest FROM ontology_active_head WHERE domain = ?`, candidate.Domain).Scan(&prevActive)
		if prevActive == prevDigest {
			if _, err := tx.ExecContext(ctx,
				`UPDATE ontology_active_head
				 SET tenant_id = ?, active_digest = ?, semver = ?, generation = ?, model_yaml = ?, updated_by = ?, updated_at = ?
				 WHERE domain = ? AND generation = ?`,
				tenant, digest, candidate.Version, curGen+1, rawYAML, actor, now, candidate.Domain, curGen,
			); err != nil {
				return ReleaseSummary{}, err
			}
		} else {
			if _, err := tx.ExecContext(ctx,
				`UPDATE ontology_active_head
				 SET tenant_id = ?, boot_digest = ?, active_digest = ?, semver = ?, generation = ?, model_yaml = ?, updated_by = ?, updated_at = ?
				 WHERE domain = ? AND generation = ?`,
				tenant, prevDigest, digest, candidate.Version, curGen+1, rawYAML, actor, now, candidate.Domain, curGen,
			); err != nil {
				return ReleaseSummary{}, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return ReleaseSummary{}, err
	}
	return ReleaseSummary{
		Seq:            nextSeq,
		SnapshotDigest: digest,
		Domain:         candidate.Domain,
		Semver:         candidate.Version,
		ParentDigest:   prevDigest,
		ReleaseKind:    releaseKind,
		RollbackTarget: rollbackTarget,
		Summary:        summary,
		EntityCount:    len(candidate.EntityTypes),
		RelationCount:  len(candidate.Relations),
		ActionCount:    len(candidate.Actions),
		LogCount:       len(candidate.LogObjectTypes),
		PublishedBy:    actor,
		PublishedAt:    now.Format(time.RFC3339),
		Active:         true,
	}, nil
}

func formatReleaseTimestamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func scanReleaseTime(raw any) string {
	switch v := raw.(type) {
	case time.Time:
		return formatReleaseTimestamp(v)
	case string:
		return v
	case []byte:
		return string(v)
	default:
		return ""
	}
}

func (s *Service) ListReleases(ctx context.Context, tenant string) (*ReleaseListResponse, error) {
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if err := s.ensureBootstrapSnapshot(ctx, tenant, d.published, d.base); err != nil {
		return nil, err
	}
	doc := d.document()

	rows, err := s.db.QueryContext(ctx,
		`SELECT seq, snapshot_digest, domain, semver, parent_digest, release_kind, rollback_target,
		        summary, entity_count, relation_count, action_count, log_count, published_by, published_at
		 FROM ontology_release_snapshots
		 WHERE tenant_id = ? AND domain = ?
		 ORDER BY seq DESC`,
		tenant, d.published.Domain,
	)
	if err != nil {
		return nil, fmt.Errorf("list ontology release snapshots: %w", err)
	}
	defer rows.Close()

	items := []ReleaseSummary{}
	activeMarked := false
	for rows.Next() {
		var r ReleaseSummary
		var rawTime any
		if err := rows.Scan(
			&r.Seq, &r.SnapshotDigest, &r.Domain, &r.Semver, &r.ParentDigest, &r.ReleaseKind, &r.RollbackTarget,
			&r.Summary, &r.EntityCount, &r.RelationCount, &r.ActionCount, &r.LogCount, &r.PublishedBy, &rawTime,
		); err != nil {
			return nil, err
		}
		r.PublishedAt = scanReleaseTime(rawTime)
		if !activeMarked && r.SnapshotDigest == d.base {
			r.Active = true
			activeMarked = true
		}
		items = append(items, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &ReleaseListResponse{
		Domain:         d.published.Domain,
		CurrentBase:    d.base,
		CurrentVersion: d.published.Version,
		DraftDirty:     doc.Dirty,
		DraftRevision:  d.revision,
		Items:          items,
	}, nil
}

func (s *Service) loadHistoricalSnapshot(ctx context.Context, tenant, domain, digest string) (*schema.OntologyModel, ReleaseSummary, error) {
	var r ReleaseSummary
	var rawYAML string
	var rawTime any
	err := s.db.QueryRowContext(ctx,
		`SELECT seq, snapshot_digest, domain, semver, parent_digest, release_kind, rollback_target,
		        summary, model_yaml, entity_count, relation_count, action_count, log_count, published_by, published_at
		 FROM ontology_release_snapshots
		 WHERE tenant_id = ? AND domain = ? AND snapshot_digest = ?
		 ORDER BY seq DESC LIMIT 1`,
		tenant, domain, strings.TrimSpace(digest),
	).Scan(
		&r.Seq, &r.SnapshotDigest, &r.Domain, &r.Semver, &r.ParentDigest, &r.ReleaseKind, &r.RollbackTarget,
		&r.Summary, &rawYAML, &r.EntityCount, &r.RelationCount, &r.ActionCount, &r.LogCount, &r.PublishedBy, &rawTime,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ReleaseSummary{}, fmt.Errorf("%w: 未找到该历史发布快照", ErrNotFound)
	}
	if err != nil {
		return nil, ReleaseSummary{}, err
	}
	r.PublishedAt = scanReleaseTime(rawTime)
	parsed, err := loader.Parse([]byte(rawYAML))
	if err != nil {
		return nil, ReleaseSummary{}, fmt.Errorf("decode historical ontology snapshot %s: %w", digest, err)
	}
	return parsed, r, nil
}

// ReadRelease returns a read-only Document projected from an immutable
// historical release snapshot belonging to the caller's tenant.
func (s *Service) ReadRelease(ctx context.Context, tenant, org, releaseDigest string) (*Document, error) {
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if err := s.ensureBootstrapSnapshot(ctx, tenant, d.published, d.base); err != nil {
		return nil, err
	}
	histModel, summary, err := s.loadHistoricalSnapshot(ctx, tenant, d.published.Domain, releaseDigest)
	if err != nil {
		return nil, err
	}
	summary.Active = summary.SnapshotDigest == d.base
	snapDraft := &draft{
		published: histModel,
		model:     schema.CloneOntologyModel(histModel),
		base:      summary.SnapshotDigest,
		revision:  0,
	}
	doc := s.designDocumentForScope(ctx, snapDraft, tenant, org)
	doc.Dirty = false
	doc.ViewingRelease = &summary
	doc.ActiveBase = d.base
	doc.ActiveVersion = d.published.Version
	return doc, nil
}

// DiffReleases computes the structural AST diff between any two persisted
// release snapshots (or between a release snapshot and "draft" / "active").
func (s *Service) DiffReleases(ctx context.Context, tenant, fromRef, toRef string) (*ReleaseDiffReport, error) {
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if err := s.ensureBootstrapSnapshot(ctx, tenant, d.published, d.base); err != nil {
		return nil, err
	}

	resolveRef := func(ref string) (*schema.OntologyModel, string, string, error) {
		trimmed := strings.TrimSpace(ref)
		switch trimmed {
		case "", "active", "main":
			return d.published, d.base, fmt.Sprintf("生效主线 v%s (%s)", d.published.Version, shortDigest(d.base)), nil
		case "draft":
			return d.model, "draft", fmt.Sprintf("当前工作草稿 r%d", d.revision), nil
		default:
			m, sum, loadErr := s.loadHistoricalSnapshot(ctx, tenant, d.published.Domain, trimmed)
			if loadErr != nil {
				return nil, "", "", loadErr
			}
			return m, sum.SnapshotDigest, fmt.Sprintf("历史快照 #%d · v%s (%s)", sum.Seq, sum.Semver, shortDigest(sum.SnapshotDigest)), nil
		}
	}

	fromModel, resolvedFrom, fromLabel, err := resolveRef(fromRef)
	if err != nil {
		return nil, err
	}
	toModel, resolvedTo, toLabel, err := resolveRef(toRef)
	if err != nil {
		return nil, err
	}

	diffs := diffModels(fromModel, toModel)
	added, modified, deleted := 0, 0, 0
	for _, item := range diffs {
		switch item.Action {
		case "added":
			added++
		case "deleted":
			deleted++
		default:
			modified++
		}
	}
	return &ReleaseDiffReport{
		Domain:        d.published.Domain,
		FromRef:       resolvedFrom,
		FromLabel:     fromLabel,
		ToRef:         resolvedTo,
		ToLabel:       toLabel,
		AddedCount:    added,
		ModifiedCount: modified,
		DeletedCount:  deleted,
		Diffs:         diffs,
	}, nil
}

func shortDigest(d string) string {
	if len(d) <= 8 {
		return d
	}
	return d[:8]
}

func (s *Service) buildRollbackCandidate(
	current *schema.OntologyModel,
	target *schema.OntologyModel,
) (*schema.OntologyModel, []string) {
	candidate := schema.CloneOntologyModel(target)
	var preserved []string
	// Preserve already-published audit log contracts (OT.21) whose source entity
	// and enum property remain valid in the target model, preventing audit-chain gaps.
	for _, pubLog := range current.LogObjectTypes {
		already := slices.ContainsFunc(candidate.LogObjectTypes, func(l schema.LogObjectTypeDef) bool {
			return l.ID == pubLog.ID
		})
		if already {
			continue
		}
		if pubLog.Source.Namespace == "domain" {
			ent, ok := candidate.EntityTypes[pubLog.Source.ObjectType]
			if !ok {
				continue
			}
			prop, hasProp := ent.Properties[pubLog.Source.Property]
			if !hasProp || prop.Validation == nil || len(prop.Validation.Enum) == 0 {
				continue
			}
		}
		candidate.LogObjectTypes = append(candidate.LogObjectTypes, pubLog)
		preserved = append(preserved, pubLog.ID)
	}
	return candidate, preserved
}

// PreviewRollback evaluates all 4 precheck gates and downstream SceneView
// impacts for rolling forward to a historical release snapshot.
func (s *Service) PreviewRollback(ctx context.Context, tenant, org, currentBase, targetDigest string) (*RollbackPreview, error) {
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if err := s.ensureBootstrapSnapshot(ctx, tenant, d.published, d.base); err != nil {
		return nil, err
	}
	if currentBase != "" && currentBase != d.base {
		return nil, ErrConflict
	}
	if strings.TrimSpace(targetDigest) == "" {
		return nil, invalid("请选择要回滚的目标历史快照")
	}
	if strings.TrimSpace(targetDigest) == d.base {
		return nil, invalid("目标快照已是当前在线生效版本，无需回滚")
	}
	histModel, summary, err := s.loadHistoricalSnapshot(ctx, tenant, d.published.Domain, targetDigest)
	if err != nil {
		return nil, err
	}
	candidate, preserved := s.buildRollbackCandidate(d.published, histModel)
	simDraft := &draft{
		published: d.published,
		model:     candidate,
		base:      d.base,
		revision:  d.revision,
	}
	report, err := s.precheckDraft(ctx, tenant, org, simDraft)
	if err != nil {
		return nil, err
	}
	report.SuggestedVersion = s.nextAvailableSemver(ctx, tenant, d.published.Domain, d.published.Version)
	// Even if structural fields happen to match after preserving logs, allow version rollback only when dirty.
	report.Ready = report.Dirty && report.BlockingCount == 0 && s.CanPublish()
	return &RollbackPreview{
		TargetRelease:     summary,
		PreservedLogTypes: preserved,
		Precheck:          report,
	}, nil
}

// Rollback executes a safe forward-rollback: validates all 4 precheck gates,
// carries forward compatible SceneViews, activates the historical schema under
// a new monotonic release version, and appends an immutable rollback record.
func (s *Service) Rollback(ctx context.Context, tenant, org, actor string, req RollbackRequest) (*RollbackOutcome, error) {
	if strings.TrimSpace(actor) == "" {
		return nil, fmt.Errorf("%w: 缺少操作人", ErrInvalid)
	}
	pub, ok := s.snap.(Publisher)
	if !ok {
		return nil, invalid("当前运行环境为只读静态快照，不支持在线回滚模型")
	}
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if err := s.ensureBootstrapSnapshot(ctx, tenant, d.published, d.base); err != nil {
		return nil, err
	}
	if req.CurrentBase == "" || req.CurrentBase != d.base {
		return nil, ErrConflict
	}
	if strings.TrimSpace(req.TargetDigest) == "" {
		return nil, invalid("请选择要回滚的目标历史快照")
	}
	if strings.TrimSpace(req.TargetDigest) == d.base {
		return nil, invalid("目标快照已是当前在线生效版本，无需回滚")
	}

	histModel, targetSum, err := s.loadHistoricalSnapshot(ctx, tenant, d.published.Domain, req.TargetDigest)
	if err != nil {
		return nil, err
	}
	candidate, preserved := s.buildRollbackCandidate(d.published, histModel)
	simDraft := &draft{
		published: d.published,
		model:     candidate,
		base:      d.base,
		revision:  d.revision,
	}
	report, err := s.precheckDraft(ctx, tenant, org, simDraft)
	if err != nil {
		return nil, err
	}
	if !report.Dirty {
		return nil, invalid("目标历史快照与当前生效本体结构完全一致，无需回滚")
	}
	if report.BlockingCount > 0 {
		for _, g := range report.Gates {
			if g.Status == "blocked" {
				return nil, invalid("回滚门禁未通过（%s）：%s", g.Label, g.Detail)
			}
		}
		return nil, invalid("回滚预检存在阻断项")
	}

	nextVersion := strings.TrimSpace(req.NewVersion)
	if nextVersion == "" {
		nextVersion = s.nextAvailableSemver(ctx, tenant, d.published.Domain, d.published.Version)
	} else if !validVersionPattern.MatchString(nextVersion) {
		return nil, invalid("版本号格式无效，请使用字母、数字、点或连字符（不超过 64 个字符）")
	}
	if used, err := s.semverExists(ctx, tenant, d.published.Domain, nextVersion); err != nil {
		return nil, err
	} else if used {
		return nil, invalid("版本号 %s 已存在于历史发布记录中，请指定新的递增版本号", nextVersion)
	}

	candidate.Version = nextVersion
	if candidate.Source != nil {
		candidate.Source.ContentHash = ""
	}
	rawYAML, err := yaml.Marshal(candidate)
	if err != nil {
		return nil, fmt.Errorf("encode rollback candidate: %w", err)
	}
	if _, err := loader.Parse(rawYAML); err != nil {
		return nil, invalid("回滚前模型自检未通过：%v", err)
	}
	if s.snap.CurrentModel() != d.published {
		return nil, ErrConflict
	}

	migrated := 0
	var provisioned []string
	var receipts []SolutionViewReceipt
	compensateViews := func() {
		if comp, ok := s.views.(DetailedSolutionViewProvisioner); ok && strings.TrimSpace(org) != "" {
			_ = comp.PurgeModelViews(ctx, tenant, org, candidate)
		}
	}
	if s.views != nil && strings.TrimSpace(org) != "" {
		var carryErr error
		migrated, carryErr = s.views.CarryForwardViews(ctx, tenant, org, d.published, candidate)
		if carryErr != nil {
			compensateViews()
			return nil, fmt.Errorf("回滚迁移场景视图失败，已中止回滚并保留原生效本体：%w", carryErr)
		}
	}
	if s.snap.CurrentModel() != d.published {
		compensateViews()
		return nil, ErrConflict
	}

	prevBase, prevVersion := d.base, d.published.Version
	if err := pub.Activate(ctx, candidate); err != nil {
		compensateViews()
		return nil, invalid("激活回滚模型失败，已保留原生效本体：%v", err)
	}

	relSummary, recErr := s.recordReleaseSnapshot(
		ctx, tenant, actor, prevBase, "rollback", targetSum.Semver, strings.TrimSpace(req.Summary), candidate,
	)
	if recErr != nil {
		return nil, recErr
	}

	nextDoc, err := s.ReadForScope(ctx, tenant, org)
	if err != nil {
		return nil, err
	}
	return &RollbackOutcome{
		PublishOutcome: &PublishOutcome{
			Document:         nextDoc,
			PreviousBase:     prevBase,
			PreviousVersion:  prevVersion,
			MigratedViews:    migrated,
			ProvisionedViews: provisioned,
			ViewReceipts:     receipts,
		},
		Release:           relSummary,
		PreservedLogTypes: preserved,
	}, nil
}

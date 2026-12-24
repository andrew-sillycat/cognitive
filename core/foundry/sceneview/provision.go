package sceneview

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

type ProvisionStatus string

const (
	ProvisionStatusProvisioned       ProvisionStatus = "provisioned"
	ProvisionStatusSkippedTombstone  ProvisionStatus = "skipped_tombstone"
	ProvisionStatusSkippedIncomplete ProvisionStatus = "skipped_incomplete"
	ProvisionStatusFailed            ProvisionStatus = "failed"
)

// ProvisionReceipt reports the exact per-blueprint compile and publish outcome
// when a Solution Designer model is published.
type ProvisionReceipt struct {
	BlueprintID   string          `json:"blueprint_id"`
	BlueprintName string          `json:"blueprint_name,omitempty"`
	ViewID        string          `json:"view_id"`
	AnchorEntity  string          `json:"anchor_entity,omitempty"`
	Revision      int             `json:"revision,omitempty"`
	Status        ProvisionStatus `json:"status"`
	ActionsBound  int             `json:"actions_bound,omitempty"`
	ChecksBound   int             `json:"checks_bound,omitempty"`
	Reason        string          `json:"reason,omitempty"`
}

// PurgeModelViews removes any scene_view rows written for model's base_digest
// so a failed publish compensates cleanly without leaving orphan candidate views.
func (s *Service) PurgeModelViews(ctx context.Context, scope Scope, model *schema.OntologyModel) error {
	if s == nil || s.db == nil || strings.TrimSpace(scope.Tenant) == "" || strings.TrimSpace(scope.Org) == "" || model == nil {
		return nil
	}
	base, err := modelDigest(model)
	if err != nil || base == "" {
		return err
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM scene_view WHERE tenant_id=? AND org_id=? AND base_digest=?`, scope.Tenant, scope.Org, base)
	return err
}

var nonIDChars = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// SolutionViewID returns the deterministic executable SceneView ID compiled for
// a Solution Designer blueprint.
func SolutionViewID(blueprintID string) string {
	cleaned := strings.Trim(nonIDChars.ReplaceAllString(strings.TrimSpace(blueprintID), "_"), "_-")
	if cleaned == "" {
		cleaned = "main"
	}
	id := "sv_sol_" + cleaned
	if len(id) > 64 {
		id = strings.TrimRight(id[:64], "_-")
	}
	return id
}

func sanitizeSceneToken(raw, fallback string) string {
	cleaned := strings.Trim(nonIDChars.ReplaceAllString(strings.TrimSpace(raw), "_"), "_-")
	if cleaned == "" {
		cleaned = fallback
	}
	if len(cleaned) > 48 {
		cleaned = strings.TrimRight(cleaned[:48], "_-")
	}
	return cleaned
}

func truncateViewName(name string) string {
	name = strings.TrimSpace(strings.NewReplacer("\x00", "", "\n", " ", "\r", " ").Replace(name))
	if name == "" {
		return "方案场景工作台"
	}
	if utf8.RuneCountInString(name) <= 80 {
		return name
	}
	runes := []rune(name)
	return string(runes[:79]) + "…"
}

// ProvisionSolutionViews compiles and publishes an executable multi-stage
// SceneView workbench for every Solution Designer blueprint in model.
func (s *Service) ProvisionSolutionViews(ctx context.Context, scope Scope, model *schema.OntologyModel) ([]string, error) {
	receipts, err := s.ProvisionSolutionViewsDetailed(ctx, scope, model)
	provisioned := make([]string, 0, len(receipts))
	for _, r := range receipts {
		if r.Status == ProvisionStatusProvisioned {
			provisioned = append(provisioned, r.ViewID)
		}
	}
	return provisioned, err
}

// ProvisionSolutionViewsDetailed compiles all blueprints in model, returns a
// structured receipt per blueprint, and commits all scene_view writes inside a
// single database transaction so partial failures roll back atomically.
func (s *Service) ProvisionSolutionViewsDetailed(ctx context.Context, scope Scope, model *schema.OntologyModel) ([]ProvisionReceipt, error) {
	if strings.TrimSpace(scope.Tenant) == "" || strings.TrimSpace(scope.Org) == "" || model == nil || len(model.Blueprints) == 0 {
		return nil, nil
	}
	c, stored, err := s.load(ctx, scope, model)
	if err != nil {
		return nil, err
	}
	if err := s.addChecks(ctx, scope, c); err != nil {
		return nil, err
	}

	type pendingWrite struct {
		receiptIndex int
		view         View
		existedInDB  bool
		raw          string
	}
	receipts := make([]ProvisionReceipt, 0, len(model.Blueprints))
	writes := make([]pendingWrite, 0, len(model.Blueprints))

	for _, bp := range model.Blueprints {
		bpID := strings.TrimSpace(bp.ID)
		if bpID == "" {
			continue
		}
		viewID := SolutionViewID(bpID)
		rec := ProvisionReceipt{
			BlueprintID:   bpID,
			BlueprintName: strings.TrimSpace(bp.Name),
			ViewID:        viewID,
		}
		anchor := strings.TrimSpace(bp.TrackedEntity)
		if anchor == "" {
			anchor = strings.TrimSpace(bp.SubjectEntity)
		}
		rec.AnchorEntity = anchor
		if anchor == "" {
			rec.Status = ProvisionStatusSkippedIncomplete
			rec.Reason = "方案未声明跟踪对象或主体对象"
			receipts = append(receipts, rec)
			continue
		}
		entity := c.entity(anchor)
		if entity.Key == "" || len(entity.Fields) == 0 {
			rec.Status = ProvisionStatusSkippedIncomplete
			rec.Reason = fmt.Sprintf("跟踪对象 %s 不存在或无可展示属性", anchor)
			receipts = append(receipts, rec)
			continue
		}

		existing, exists := c.find(viewID)
		if !exists && stored[viewID] {
			// Respect explicit user deletion tombstones on this digest.
			rec.Status = ProvisionStatusSkippedTombstone
			rec.Reason = "用户已显式删除该场景视图墓碑记录"
			receipts = append(receipts, rec)
			continue
		}

		availByEntity := map[string]map[string]bool{}
		orderedByEntity := map[string][]string{}
		for _, ent := range c.Entities {
			set := make(map[string]bool, len(ent.Fields))
			list := make([]string, 0, len(ent.Fields))
			for _, f := range ent.Fields {
				set[f.Path] = true
				list = append(list, f.Path)
			}
			availByEntity[ent.Key] = set
			orderedByEntity[ent.Key] = list
		}
		anchorFields := availByEntity[anchor]

		// Determine primary display / key / business_status baseline columns for the queue
		baseCols := []string{}
		addBaseCol := func(p string) {
			if p != "" && anchorFields[p] && !slices.Contains(baseCols, p) {
				baseCols = append(baseCols, p)
			}
		}
		if et, ok := model.EntityTypes[anchor]; ok {
			for _, pk := range et.IdentityFields {
				addBaseCol(pk)
			}
			addBaseCol(et.PrimaryDisplay)
		}
		addBaseCol("business_status")
		for _, p := range orderedByEntity[anchor] {
			if len(baseCols) >= 4 {
				break
			}
			addBaseCol(p)
		}

		perspectives := []Perspective{}
		usedPerspIDs := map[string]bool{}
		usedLinkIDs := map[string]bool{}

		stages := bp.Stages
		if len(stages) > 6 {
			stages = stages[:6]
		}
		for si, st := range stages {
			pid := sanitizeSceneToken(st.ID, fmt.Sprintf("stage_%02d", si+1))
			if usedPerspIDs[pid] {
				pid = fmt.Sprintf("%s_%d", pid, si+1)
			}
			usedPerspIDs[pid] = true

			pFields := slices.Clone(baseCols)
			linkedFields := map[string][]string{}
			recordRef := func(entKey, prop string) {
				if prop == "" {
					return
				}
				if entKey == "" || entKey == anchor {
					if anchorFields[prop] && !slices.Contains(pFields, prop) {
						pFields = append(pFields, prop)
					}
					return
				}
				if availByEntity[entKey][prop] && !slices.Contains(linkedFields[entKey], prop) && len(linkedFields[entKey]) < 16 {
					linkedFields[entKey] = append(linkedFields[entKey], prop)
				}
			}

			for _, act := range st.Activities {
				for _, item := range act.CheckItems {
					if item.Kind != "deliverable" && item.Kind != "material" {
						recordRef(item.Entity, item.Property)
					}
				}
				for _, out := range act.Outputs {
					if out.Kind != "deliverable" && out.Kind != "material" {
						recordRef(out.Entity, out.Property)
					}
				}
			}
			for _, sb := range bp.SupplyBindings {
				if sb.StageID == st.ID && sb.TargetKind == "property" {
					recordRef(sb.Entity, sb.Property)
				}
			}
			if len(pFields) == 0 {
				for _, p := range orderedByEntity[anchor] {
					pFields = append(pFields, p)
					if len(pFields) >= 6 {
						break
					}
				}
			}

			links := []LinkSection{}
			targetKeys := make([]string, 0, len(linkedFields))
			for k := range linkedFields {
				targetKeys = append(targetKeys, k)
			}
			slices.Sort(targetKeys)
			for _, targetKey := range targetKeys {
				if len(links) >= 4 || len(linkedFields[targetKey]) == 0 {
					break
				}
				var matched *EntityRelationOption
				for i := range entity.Relations {
					if entity.Relations[i].TargetEntity == targetKey {
						matched = &entity.Relations[i]
						break
					}
				}
				if matched == nil {
					continue
				}
				linkID := sanitizeSceneToken(fmt.Sprintf("%s_%s", pid, targetKey), fmt.Sprintf("lnk_%d", si+1))
				if usedLinkIDs[linkID] {
					linkID = fmt.Sprintf("%s_%d", linkID, len(usedLinkIDs)+1)
				}
				usedLinkIDs[linkID] = true
				targetLabel := targetKey
				if tet, ok := model.EntityTypes[targetKey]; ok && strings.TrimSpace(tet.Alias) != "" {
					targetLabel = tet.Alias
				}
				links = append(links, LinkSection{
					ID:           linkID,
					Label:        fmt.Sprintf("%s · %s", matched.Label, targetLabel),
					Relation:     matched.Relation,
					Direction:    matched.Direction,
					TargetEntity: targetKey,
					Fields:       linkedFields[targetKey],
					Aggregate:    "none",
				})
			}

			pName := strings.TrimSpace(st.Name)
			if pName == "" {
				pName = fmt.Sprintf("阶段 %02d", si+1)
			}
			perspectives = append(perspectives, Perspective{
				ID:       pid,
				Name:     pName,
				FactLens: "current",
				Fields:   pFields,
				Links:    links,
			})
		}

		if len(perspectives) == 0 {
			pFields := slices.Clone(baseCols)
			if len(pFields) == 0 {
				pFields = orderedByEntity[anchor]
				if len(pFields) > 8 {
					pFields = pFields[:8]
				}
			}
			perspectives = append(perspectives, Perspective{
				ID:       "overview",
				Name:     "办理概览",
				FactLens: "current",
				Fields:   pFields,
				Links:    []LinkSection{},
			})
		}

		controls := []string{}
		if slices.Contains(baseCols, "business_status") {
			controls = append(controls, "business_status")
		}
		sortField := ""
		if len(baseCols) > 0 {
			sortField = baseCols[0]
		}

		v := View{
			ID:           viewID,
			Name:         truncateViewName(bp.Name + " · 场景工作台"),
			Entity:       anchor,
			Source:       "instances",
			Queue:        &QueueSpec{Columns: baseCols, Controls: controls, SortField: sortField, SortDir: "asc"},
			Perspectives: perspectives,
			Checks:       []CheckSpec{},
			Actions:      []string{},
		}
		if exists {
			v.Revision = existing.Revision + 1
		} else {
			v.Revision = 1
		}
		if err := c.normalize(&v); err != nil {
			rec.Status = ProvisionStatusFailed
			rec.Reason = fmt.Sprintf("场景规格归一化失败：%v", err)
			receipts = append(receipts, rec)
			return receipts, fmt.Errorf("compile solution view %s (%s): %w", viewID, bpID, err)
		}

		// Bind all candidate blueprint actions on the anchor entity whose Effects,
		// StateTransitions and active rule gates satisfy sceneview compilation.
		candidateActions := []string{}
		for _, st := range bp.Stages {
			for _, act := range st.Activities {
				if act.Lane == schema.BlueprintLaneHuman && strings.TrimSpace(act.ActionID) != "" {
					if !slices.Contains(candidateActions, act.ActionID) {
						candidateActions = append(candidateActions, act.ActionID)
					}
				}
			}
		}
		for _, act := range model.Actions {
			if act.TargetEntity == anchor && strings.HasPrefix(act.ID, "bp_") && !slices.Contains(candidateActions, act.ID) {
				candidateActions = append(candidateActions, act.ID)
			}
		}
		for _, actID := range candidateActions {
			probe := v
			probe.Actions = append(slices.Clone(v.Actions), actID)
			if _, aerr := entity.action(model, probe, actID); aerr == nil {
				v.Actions = probe.Actions
			}
		}

		if err := c.compile(v, model); err != nil {
			// Fallback without actions if an external asset changed unexpectedly.
			v.Actions = []string{}
			if err := c.compile(v, model); err != nil {
				rec.Status = ProvisionStatusFailed
				rec.Reason = fmt.Sprintf("场景编译失败：%v", err)
				receipts = append(receipts, rec)
				return receipts, fmt.Errorf("compile solution view %s (%s): %w", viewID, bpID, err)
			}
		}
		v.publish()

		raw, err := json.Marshal(v)
		if err != nil {
			rec.Status = ProvisionStatusFailed
			rec.Reason = err.Error()
			receipts = append(receipts, rec)
			return receipts, err
		}
		rec.Revision = v.Revision
		rec.ActionsBound = len(v.PublishedActions)
		rec.ChecksBound = len(v.PublishedChecks)
		rec.Status = ProvisionStatusProvisioned
		idx := len(receipts)
		receipts = append(receipts, rec)
		writes = append(writes, pendingWrite{
			receiptIndex: idx,
			view:         v,
			existedInDB:  stored[v.ID],
			raw:          string(raw),
		})
		stored[v.ID] = true
	}

	if len(writes) == 0 {
		return receipts, nil
	}

	execWrite := func(ex sqlutil.Executor, w pendingWrite) error {
		if !w.existedInDB {
			_, err := ex.ExecContext(ctx, `INSERT INTO scene_view (tenant_id,org_id,base_digest,view_id,revision,definition)
				VALUES(?,?,?,?,?,?) ON CONFLICT(tenant_id,org_id,base_digest,view_id) DO UPDATE SET revision=excluded.revision, definition=excluded.definition`,
				scope.Tenant, scope.Org, c.Base, w.view.ID, w.view.Revision, w.raw)
			return err
		}
		_, err := ex.ExecContext(ctx, `UPDATE scene_view SET revision=?, definition=? WHERE tenant_id=? AND org_id=? AND base_digest=? AND view_id=?`,
			w.view.Revision, w.raw, scope.Tenant, scope.Org, c.Base, w.view.ID)
		return err
	}

	markRolledBack := func(failedIdx int, cause error) {
		for _, w := range writes {
			if w.receiptIndex == failedIdx {
				receipts[w.receiptIndex].Status = ProvisionStatusFailed
				receipts[w.receiptIndex].Reason = fmt.Sprintf("场景持久化失败：%v", cause)
			} else {
				receipts[w.receiptIndex].Status = ProvisionStatusFailed
				receipts[w.receiptIndex].Reason = "同批次其他场景持久化失败，已整批事务回滚"
			}
		}
	}

	if dbWrap, ok := s.db.(*sqlutil.DB); ok {
		tx, txErr := dbWrap.BeginTx(ctx, nil)
		if txErr != nil {
			markRolledBack(writes[0].receiptIndex, txErr)
			return receipts, txErr
		}
		defer tx.Rollback()
		for _, w := range writes {
			if wErr := execWrite(tx, w); wErr != nil {
				markRolledBack(w.receiptIndex, wErr)
				return receipts, fmt.Errorf("persist solution view %s: %w", w.view.ID, wErr)
			}
		}
		if cErr := tx.Commit(); cErr != nil {
			markRolledBack(writes[len(writes)-1].receiptIndex, cErr)
			return receipts, cErr
		}
		return receipts, nil
	}

	for _, w := range writes {
		if wErr := execWrite(s.db, w); wErr != nil {
			markRolledBack(w.receiptIndex, wErr)
			return receipts, fmt.Errorf("persist solution view %s: %w", w.view.ID, wErr)
		}
	}
	return receipts, nil
}

package factory

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	aiplogic "dintal.io/harvest/aip/logic"
	"dintal.io/harvest/fde/workspace"
	datasupplyports "dintal.io/harvest/foundry/datasupply/ports"
	"dintal.io/harvest/foundry/snapshot"
)

type FactoryValidationRequest struct {
	Mode            string                  `json:"mode"`
	Revision        string                  `json:"revision"`
	DatasetID       string                  `json:"dataset_id,omitempty"`
	DatasetRevision string                  `json:"dataset_revision,omitempty"`
	DatasetDigest   string                  `json:"dataset_digest,omitempty"`
	Input           string                  `json:"input,omitempty"`
	Facts           map[string]string       `json:"facts,omitempty"`
	BaselineFacts   map[string]string       `json:"baseline_facts,omitempty"`
	Cases           []FactoryValidationCase `json:"cases,omitempty"`
}

// FactoryValidationCase is a small, explicit test case. Data-center adapters
// can translate a dataset row into this shape without making the validation
// service depend on a particular storage engine.
type FactoryValidationCase struct {
	ID             string            `json:"id"`
	Input          string            `json:"input,omitempty"`
	Facts          map[string]string `json:"facts,omitempty"`
	ExpectedStatus map[string]string `json:"expected_status,omitempty"`
}

type FactoryManualValidationCasesRequest struct {
	Cases []FactoryValidationCase `json:"cases"`
}

type FactoryValidationCaseResult struct {
	CaseID   string `json:"case_id"`
	LogicID  string `json:"logic_id"`
	Expected string `json:"expected,omitempty"`
	Actual   string `json:"actual"`
	State    string `json:"state"` // passed | failed | review
	Detail   string `json:"detail"`
}

type FactoryValidationEvaluation struct {
	Total   int                           `json:"total"`
	Passed  int                           `json:"passed"`
	Failed  int                           `json:"failed"`
	Review  int                           `json:"review"`
	Results []FactoryValidationCaseResult `json:"results"`
}

type FactoryValidationCheck struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	State  string `json:"state"` // passed | warning | failed
	Detail string `json:"detail"`
}

type FactoryValidationStep struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Kind          string `json:"kind"`
	State         string `json:"state"` // planned | passed | unmatched | review | warning
	Detail        string `json:"detail"`
	ExternalWrite bool   `json:"external_write"`
}

type FactoryValidationComparison struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Before  string `json:"before"`
	After   string `json:"after"`
	Changed bool   `json:"changed"`
	Detail  string `json:"detail"`
}

type FactoryValidationResponse struct {
	WorkspaceID     string                        `json:"workspace_id"`
	Revision        string                        `json:"revision"`
	DraftDigest     string                        `json:"draft_digest"`
	Mode            string                        `json:"mode"`
	Status          string                        `json:"status"`
	CandidateCount  int                           `json:"candidate_count"`
	DatasetID       string                        `json:"dataset_id,omitempty"`
	DatasetRevision string                        `json:"dataset_revision,omitempty"`
	DatasetDigest   string                        `json:"dataset_digest,omitempty"`
	ReadOnly        bool                          `json:"read_only"`
	Steps           []FactoryValidationStep       `json:"steps,omitempty"`
	Comparisons     []FactoryValidationComparison `json:"comparisons,omitempty"`
	Evaluation      *FactoryValidationEvaluation  `json:"evaluation,omitempty"`
	CheckedAt       string                        `json:"checked_at"`
	Checks          []FactoryValidationCheck      `json:"checks"`
}

// FactoryValidationService owns the design-time quality gate. It intentionally
// allows a warning when no dataset exists: a manually authored project can
// still pass structural and source checks before data-center evaluation is
// available.
type FactoryValidationService struct {
	workspace   *workspace.WorkspaceService
	modelPack   *snapshot.ModelPackService
	snapshot    snapshot.Provider
	logicDryRun *aiplogic.LogicDryRunService
	datasetRepo datasupplyports.IDatasetRepository
}

// FactoryReleaseCandidate is the portable candidate envelope shared by the
// design-time validation gate and versioning operations.
type FactoryReleaseCandidate = factoryReleaseCandidate

func NewFactoryValidationService(workspace *workspace.WorkspaceService, modelPack *snapshot.ModelPackService) *FactoryValidationService {
	return &FactoryValidationService{workspace: workspace, modelPack: modelPack}
}

// WithSnapshot lets the validation gate resolve references against the active
// enterprise ontology as well as the current project candidates. Without this
// closure check a relation or Journey could be syntactically valid while
// pointing at an object/action that does not exist in the published model.
func (s *FactoryValidationService) WithSnapshot(snapshot snapshot.Provider) *FactoryValidationService {
	if s != nil {
		s.snapshot = snapshot
	}
	return s
}

// WithLogicDryRun enables deterministic/reasoning Logic evaluation in
// simulation and What-if modes. Actions remain plans only and are never
// executed by this design-time service.
func (s *FactoryValidationService) WithLogicDryRun(logicDryRun *aiplogic.LogicDryRunService) *FactoryValidationService {
	if s != nil {
		s.logicDryRun = logicDryRun
	}
	return s
}

// WithDatasetRepo enables the optional data-center adapter. The validation
// service only reads a bounded sample from the selected dataset; it never
// loads or mutates the production data source.
func (s *FactoryValidationService) WithDatasetRepo(repo datasupplyports.IDatasetRepository) *FactoryValidationService {
	if s != nil {
		s.datasetRepo = repo
	}
	return s
}

// ListManualCases reads the project-local cases used when no external dataset
// is available. They live beside the draft as validation input, not as
// ontology definitions.
func (s *FactoryValidationService) ListManualCases(ctx context.Context, workspaceID string) ([]FactoryValidationCase, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory validation service not configured")
	}
	rows, err := s.workspace.GetCognitions(ctx, strings.TrimSpace(workspaceID), "solution", "draft")
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row == nil || row.Key != "test_cases" || strings.TrimSpace(row.Value) == "" {
			continue
		}
		var cases []FactoryValidationCase
		if err := json.Unmarshal([]byte(row.Value), &cases); err != nil {
			return nil, fmt.Errorf("测试案例格式错误：%w", err)
		}
		return cases, nil
	}
	return []FactoryValidationCase{}, nil
}

// AppendManualCases adds explicit human-authored cases without replacing
// imported pack cases. A repeated case ID updates that case deterministically.
func (s *FactoryValidationService) AppendManualCases(ctx context.Context, workspaceID string, incoming []FactoryValidationCase) ([]FactoryValidationCase, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory validation service not configured")
	}
	if len(incoming) == 0 {
		return s.ListManualCases(ctx, workspaceID)
	}
	current, err := s.ListManualCases(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	index := make(map[string]int, len(current))
	for i := range current {
		if id := strings.TrimSpace(current[i].ID); id != "" {
			index[id] = i
		}
	}
	for i, item := range incoming {
		item.ID = strings.TrimSpace(item.ID)
		if item.ID == "" {
			item.ID = fmt.Sprintf("manual-case-%d", len(current)+i+1)
		}
		if len(item.Facts) > 100 {
			return nil, fmt.Errorf("案例 %s 字段数量超过 100", item.ID)
		}
		if item.ExpectedStatus == nil {
			item.ExpectedStatus = map[string]string{}
		}
		if position, ok := index[item.ID]; ok {
			current[position] = item
		} else {
			index[item.ID] = len(current)
			current = append(current, item)
		}
	}
	if len(current) > 1000 {
		return nil, fmt.Errorf("人工案例最多保存 1000 条")
	}
	encoded, err := json.Marshal(current)
	if err != nil {
		return nil, fmt.Errorf("encode manual cases: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, strings.TrimSpace(workspaceID), "solution", "draft", "test_cases", string(encoded)); err != nil {
		return nil, err
	}
	return current, nil
}

func (s *FactoryValidationService) Validate(ctx context.Context, workspaceID string, req FactoryValidationRequest) (*FactoryValidationResponse, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory validation service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return nil, fmt.Errorf("workspace id is required")
	}
	if ws, err := s.workspace.Get(ctx, workspaceID); err != nil {
		return nil, err
	} else if ws == nil {
		return nil, fmt.Errorf("workspace %s not found", workspaceID)
	}

	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "eval"
	}
	if mode != "eval" && mode != "simulation" && mode != "what-if" {
		return nil, fmt.Errorf("unsupported validation mode: %s", mode)
	}

	checks := []FactoryValidationCheck{
		{Key: "draft", Label: "草稿可读取", State: "warning", Detail: "尚未保存项目草稿"},
		{Key: "structure", Label: "原语结构", State: "warning", Detail: "尚未检查"},
		{Key: "sources", Label: "引用完整", State: "warning", Detail: "尚未检查"},
		{Key: "relations", Label: "关系端点", State: "warning", Detail: "尚未检查"},
		{Key: "runtime", Label: "运行契约", State: "warning", Detail: "尚未检查"},
		{Key: "dataset", Label: "数据集或人工记录", State: "warning", Detail: "没有锁定数据集，可先保留人工验证记录"},
	}
	result := &FactoryValidationResponse{WorkspaceID: workspaceID, Mode: mode, DatasetID: strings.TrimSpace(req.DatasetID), DatasetRevision: strings.TrimSpace(req.DatasetRevision), DatasetDigest: strings.TrimSpace(req.DatasetDigest), ReadOnly: true, Steps: []FactoryValidationStep{}, Comparisons: []FactoryValidationComparison{}, Checks: checks, CheckedAt: time.Now().UTC().Format(time.RFC3339)}
	defer func() {
		encoded, encodeErr := json.Marshal(result)
		if encodeErr == nil {
			// The latest record is convenient for the UI; the timestamped record
			// preserves an auditable validation history without a new table.
			_ = s.workspace.PutCognition(ctx, workspaceID, "solution", "validation:latest", "validation_record", string(encoded))
			_ = s.workspace.PutCognition(ctx, workspaceID, "solution", "validation:"+result.CheckedAt, "validation_record", string(encoded))
		}
	}()

	cognitions, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", "draft")
	if err != nil {
		return nil, err
	}
	raw := ""
	for _, cognition := range cognitions {
		if cognition != nil && cognition.Key == "primitive_draft" {
			raw = cognition.Value
			break
		}
	}
	if strings.TrimSpace(raw) == "" {
		result.Status = "warning"
		return result, nil
	}
	result.Checks[0] = FactoryValidationCheck{Key: "draft", Label: "草稿可读取", State: "passed", Detail: "项目草稿已保存"}

	var draft factoryReleaseDraft
	if err := json.Unmarshal([]byte(raw), &draft); err != nil {
		result.Checks[0] = FactoryValidationCheck{Key: "draft", Label: "草稿可读取", State: "failed", Detail: err.Error()}
		result.Status = "failed"
		return result, nil
	}
	result.DraftDigest = factoryDraftDigest(raw)
	if strings.TrimSpace(req.Revision) != "" {
		result.Revision = strings.TrimSpace(req.Revision)
	} else {
		result.Revision = strings.TrimSpace(draft.Revision)
	}
	rawCandidates, err := normalizeFactoryChanges(draft)
	if err != nil {
		result.Checks[0] = FactoryValidationCheck{Key: "draft", Label: "草稿可读取", State: "failed", Detail: err.Error()}
		result.Status = "failed"
		return result, nil
	}
	if mode == "eval" && len(req.Cases) == 0 {
		for _, cognition := range cognitions {
			if cognition == nil || cognition.Key != "test_cases" || strings.TrimSpace(cognition.Value) == "" {
				continue
			}
			if err := json.Unmarshal([]byte(cognition.Value), &req.Cases); err != nil {
				result.Checks[5] = FactoryValidationCheck{Key: "dataset", Label: "人工案例", State: "failed", Detail: fmt.Sprintf("测试案例格式错误：%v", err)}
				result.Status = "failed"
				return result, nil
			}
			break
		}
	}
	accepted := make([]factoryReleaseCandidate, 0, len(rawCandidates))
	for _, rawCandidate := range rawCandidates {
		var candidate factoryReleaseCandidate
		if err := json.Unmarshal(rawCandidate, &candidate); err != nil {
			result.Checks[0] = FactoryValidationCheck{Key: "draft", Label: "草稿可读取", State: "failed", Detail: fmt.Sprintf("候选定义格式错误: %v", err)}
			result.Status = "failed"
			return result, nil
		}
		if strings.EqualFold(strings.TrimSpace(candidate.State), "accepted") {
			accepted = append(accepted, candidate)
		}
	}
	result.CandidateCount = len(accepted)
	datasetBindingState := ""
	datasetBindingDetail := ""
	if mode == "eval" && strings.TrimSpace(req.DatasetID) != "" && s.datasetRepo != nil {
		dataset, datasetErr := s.datasetRepo.Get(ctx, strings.TrimSpace(req.DatasetID))
		if datasetErr != nil {
			datasetBindingState = "failed"
			datasetBindingDetail = fmt.Sprintf("读取数据集版本失败：%v", datasetErr)
		} else if dataset == nil {
			datasetBindingState = "failed"
			datasetBindingDetail = fmt.Sprintf("数据集 %q 不存在", strings.TrimSpace(req.DatasetID))
		} else if strings.TrimSpace(req.DatasetRevision) == "" {
			datasetBindingState = "warning"
			datasetBindingDetail = "已提供数据集，但缺少不可变版本；请从数据中心选择具体批次"
		} else if strings.TrimSpace(dataset.Revision) != strings.TrimSpace(req.DatasetRevision) {
			datasetBindingState = "failed"
			datasetBindingDetail = fmt.Sprintf("数据集版本不匹配：请求 %s，当前目录为 %s", strings.TrimSpace(req.DatasetRevision), strings.TrimSpace(dataset.Revision))
		} else if strings.TrimSpace(req.DatasetDigest) != "" && !strings.EqualFold(strings.TrimSpace(dataset.Digest), strings.TrimSpace(req.DatasetDigest)) {
			datasetBindingState = "failed"
			datasetBindingDetail = "数据集内容摘要不匹配，不能把评测结果绑定到当前样例"
		}
		if len(req.Cases) == 0 {
			cases, caseErr := factoryValidationCasesFromDataset(ctx, s.datasetRepo, req.DatasetID)
			if caseErr != nil {
				if datasetBindingState == "" {
					datasetBindingState = "warning"
					datasetBindingDetail = caseErr.Error()
				}
			} else {
				req.Cases = cases
			}
		}
	}
	if mode != "eval" {
		result.Steps = factoryValidationSteps(ctx, s.logicDryRun, accepted, req)
		if mode == "what-if" {
			result.Comparisons = factoryValidationComparisons(ctx, s.logicDryRun, accepted, req)
		}
	} else if len(req.Cases) > 0 {
		result.Evaluation = factoryValidationEvaluation(ctx, s.logicDryRun, accepted, req.Cases)
	}

	structureOK := len(accepted) > 0
	sourcesOK := structureOK
	relationsOK := true
	relationIssues := make([]string, 0)
	structureIssues := make([]string, 0)
	seenCandidateIDs := make(map[string]struct{}, len(accepted))
	for _, candidate := range accepted {
		if strings.TrimSpace(candidate.ID) == "" || strings.TrimSpace(candidate.Title) == "" || strings.TrimSpace(candidate.Kind) == "" {
			structureOK = false
			structureIssues = append(structureIssues, fmt.Sprintf("%s 缺少 id、名称或类型", candidate.ID))
		}
		candidateID := strings.TrimSpace(candidate.ID)
		if candidateID != "" {
			if _, duplicate := seenCandidateIDs[candidateID]; duplicate {
				structureOK = false
				structureIssues = append(structureIssues, fmt.Sprintf("候选 id %s 重复", candidateID))
			}
			seenCandidateIDs[candidateID] = struct{}{}
		}
		if _, supported := factoryPrimitiveKinds[strings.ToLower(strings.TrimSpace(candidate.Kind))]; !supported {
			structureOK = false
			structureIssues = append(structureIssues, fmt.Sprintf("%s 使用了不支持的类型 %q", candidateID, candidate.Kind))
		}
		if strings.TrimSpace(candidate.Source) == "" {
			sourcesOK = false
		}
		if strings.EqualFold(strings.TrimSpace(candidate.Kind), "relation") {
			from := strings.TrimSpace(fmt.Sprint(candidate.Payload["source_ref"]))
			to := strings.TrimSpace(fmt.Sprint(candidate.Payload["target_ref"]))
			if from == "" || to == "" || from == "<nil>" || to == "<nil>" {
				relationsOK = false
			}
		}
	}
	for _, issue := range validateFactoryCandidateReferences(accepted, s.snapshot) {
		relationsOK = false
		relationIssues = append(relationIssues, issue)
	}
	structureDetail := "至少接受一项，并补齐 id、名称和类型"
	if len(structureIssues) > 0 {
		structureDetail += "：" + strings.Join(structureIssues, "；")
	}
	result.Checks[1] = validationCheck("structure", "原语结构", structureOK, len(accepted), structureDetail)
	result.Checks[2] = validationCheck("sources", "引用完整", sourcesOK, len(accepted), "仍有已接受候选缺少来源")
	if relationsOK {
		result.Checks[3] = FactoryValidationCheck{Key: "relations", Label: "关系端点", State: "passed", Detail: "关系端点均已声明，或本次没有关系变更"}
	} else {
		detail := "关系和语义引用必须指向候选图或当前企业本体中的已知定义"
		if len(relationIssues) > 0 {
			detail += "：" + strings.Join(relationIssues, "；")
		}
		result.Checks[3] = FactoryValidationCheck{Key: "relations", Label: "关系端点", State: "failed", Detail: detail}
	}
	runtimeOK := s.modelPack != nil
	if runtimeOK {
		if active, activeErr := s.modelPack.GetActive(ctx); activeErr != nil || active == nil {
			runtimeOK = false
		}
	}
	if runtimeOK {
		result.Checks[4] = FactoryValidationCheck{Key: "runtime", Label: "运行契约", State: "passed", Detail: "当前运行包可读取"}
	} else {
		result.Checks[4] = FactoryValidationCheck{Key: "runtime", Label: "运行契约", State: "warning", Detail: "未读取到运行包；不阻止人工设计验证"}
	}
	if mode == "eval" {
		switch {
		case datasetBindingState == "failed":
			result.Checks[5] = FactoryValidationCheck{Key: "dataset", Label: "数据集版本", State: "failed", Detail: datasetBindingDetail}
		case datasetBindingState == "warning":
			// Keep the adapter warning (for example, a dataset without bounded
			// sample rows) instead of presenting the revision as evaluated.
			result.Checks[5] = FactoryValidationCheck{Key: "dataset", Label: "数据集版本", State: "warning", Detail: datasetBindingDetail}
		case result.Evaluation != nil && result.Evaluation.Total == 0:
			result.Checks[5] = FactoryValidationCheck{Key: "dataset", Label: "规则评测", State: "warning", Detail: "没有执行任何案例，请检查规则和案例的绑定"}
		case result.Evaluation != nil && result.Evaluation.Failed > 0:
			result.Checks[5] = FactoryValidationCheck{Key: "dataset", Label: "规则评测", State: "failed", Detail: fmt.Sprintf("%d/%d 条案例未通过", result.Evaluation.Failed, result.Evaluation.Total)}
		case result.Evaluation != nil && result.Evaluation.Review > 0:
			result.Checks[5] = FactoryValidationCheck{Key: "dataset", Label: "规则评测", State: "warning", Detail: fmt.Sprintf("%d/%d 条案例需要人工复核", result.Evaluation.Review, result.Evaluation.Total)}
		case result.Evaluation != nil:
			result.Checks[5] = FactoryValidationCheck{Key: "dataset", Label: "规则评测", State: "passed", Detail: fmt.Sprintf("%d 条案例全部通过只读评测", result.Evaluation.Passed)}
		case strings.TrimSpace(req.DatasetID) == "":
			result.Checks[5] = FactoryValidationCheck{Key: "dataset", Label: "数据集或人工记录", State: "warning", Detail: "没有锁定数据集，可先保留人工验证记录"}
		case strings.TrimSpace(req.DatasetRevision) == "":
			result.Checks[5] = FactoryValidationCheck{Key: "dataset", Label: "数据集版本", State: "warning", Detail: "已提供数据集，但缺少不可变版本；请从数据中心选择具体批次"}
		default:
			detail := fmt.Sprintf("已锁定 %s@%s", strings.TrimSpace(req.DatasetID), strings.TrimSpace(req.DatasetRevision))
			if strings.TrimSpace(req.DatasetDigest) != "" {
				detail += "（含内容摘要）"
			}
			result.Checks[5] = FactoryValidationCheck{Key: "dataset", Label: "数据集版本", State: "passed", Detail: detail}
		}
	} else if s.logicDryRun == nil {
		result.Checks[5] = FactoryValidationCheck{Key: "dataset", Label: "沙箱模拟", State: "warning", Detail: "未配置 Logic dry-run；已生成只读计划，未执行外部写入"}
	} else {
		result.Checks[5] = FactoryValidationCheck{Key: "dataset", Label: "沙箱模拟", State: "passed", Detail: fmt.Sprintf("已生成 %d 个只读步骤，未执行外部写入", len(result.Steps))}
	}

	if !structureOK || !sourcesOK || !relationsOK {
		result.Status = "failed"
	} else if !runtimeOK || mode != "eval" || result.Checks[5].State != "passed" {
		result.Status = "warning"
	} else {
		result.Status = "passed"
	}
	return result, nil
}

// validateFactoryCandidateReferences performs the semantic part of the
// candidate gate. The model may suggest a new relation, action or Journey,
// but publishing it must not create dangling references. References can point
// to another accepted candidate in this draft or to a definition already
// present in the active enterprise snapshot.
func validateFactoryCandidateReferences(candidates []factoryReleaseCandidate, snapshot snapshot.Provider) []string {
	known := make(map[string]struct{}, len(candidates)+32)
	for _, candidate := range candidates {
		id := strings.TrimSpace(candidate.ID)
		if id == "" {
			continue
		}
		known[id] = struct{}{}
	}
	if snapshot != nil {
		if model := snapshot.CurrentModel(); model != nil {
			for id := range model.EntityTypes {
				known[strings.TrimSpace(id)] = struct{}{}
			}
			for _, item := range model.Relations {
				known[strings.TrimSpace(item.Type)] = struct{}{}
			}
			for _, item := range model.Logic {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.PolicyPacks {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.Actions {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.EventTypes {
				known[strings.TrimSpace(item.Name)] = struct{}{}
			}
			for _, item := range model.Journeys {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.LegacyScenarioPolicies {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.Orchestrations {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.Functions {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.AnalysisSpecs {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.AnalysisMethods {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.ReportSections {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.ReportTemplates {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.Workflows {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
		}
	}
	resolve := func(ref any) (string, bool) {
		value := strings.TrimSpace(fmt.Sprint(ref))
		if value == "" || value == "<nil>" {
			return "", false
		}
		_, ok := known[value]
		return value, ok
	}
	issues := make([]string, 0)
	appendRefIssue := func(candidateID, field string, ref any) {
		value, ok := resolve(ref)
		if !ok {
			if strings.TrimSpace(fmt.Sprint(ref)) == "" || strings.TrimSpace(fmt.Sprint(ref)) == "<nil>" {
				issues = append(issues, fmt.Sprintf("%s 缺少 %s", candidateID, field))
			} else {
				issues = append(issues, fmt.Sprintf("%s.%s=%s 未解析", candidateID, field, value))
			}
		}
	}
	appendOptionalRefIssue := func(candidateID, field string, ref any) {
		value := strings.TrimSpace(fmt.Sprint(ref))
		if value == "" || value == "<nil>" {
			return
		}
		// Offline release/import callers do not have an enterprise snapshot.
		// They can still reference another candidate in the same draft; an
		// external object type is checked once the production snapshot is wired.
		if snapshot == nil {
			if _, ok := known[value]; !ok {
				return
			}
		}
		appendRefIssue(candidateID, field, value)
	}
	for _, candidate := range candidates {
		id := strings.TrimSpace(candidate.ID)
		payload := candidate.Payload
		if payload == nil {
			payload = map[string]any{}
		}
		switch strings.ToLower(strings.TrimSpace(candidate.Kind)) {
		case "relation":
			appendRefIssue(id, "source_ref", payload["source_ref"])
			appendRefIssue(id, "target_ref", payload["target_ref"])
		case "action":
			for _, field := range []string{"target_entity", "target_ref", "target_object_ref"} {
				if value := strings.TrimSpace(fmt.Sprint(payload[field])); value != "" && value != "<nil>" {
					appendOptionalRefIssue(id, field, value)
				}
			}
		case "journey":
			for _, field := range []string{"bound_object_type", "object_ref", "tracked_object_ref"} {
				if value := strings.TrimSpace(fmt.Sprint(payload[field])); value != "" && value != "<nil>" {
					appendOptionalRefIssue(id, field, value)
				}
			}
			for _, field := range []string{"action_ids", "event_ids", "logic_ids", "policy_ids"} {
				if values, ok := payload[field].([]any); ok {
					for _, value := range values {
						appendRefIssue(id, field, value)
					}
				}
			}
		case "analysis", "analysis_spec":
			for _, field := range []string{"method_refs", "function_refs", "logic_refs", "section_refs"} {
				if values, ok := payload[field].([]any); ok {
					for _, value := range values {
						appendRefIssue(id, field, value)
					}
				}
			}
		case "report_section", "report_section_spec":
			for _, field := range []string{"analysis_refs", "method_refs"} {
				if values, ok := payload[field].([]any); ok {
					for _, value := range values {
						appendRefIssue(id, field, value)
					}
				}
			}
		case "report_template", "report_template_spec":
			if values, ok := payload["section_order"].([]any); ok {
				for _, value := range values {
					appendRefIssue(id, "section_order", value)
				}
			}
		}
	}
	if len(issues) > 20 {
		issues = append(issues[:20], fmt.Sprintf("另有 %d 个引用问题", len(issues)-20))
	}
	return issues
}

// ValidateCandidateReferences is the exported bridge for compatibility code
// that still owns the release operation while that operation moves to FDE.
func ValidateCandidateReferences(candidates []FactoryReleaseCandidate, snapshot snapshot.Provider) []string {
	return validateFactoryCandidateReferences(candidates, snapshot)
}

func factoryValidationCasesFromDataset(ctx context.Context, repo datasupplyports.IDatasetRepository, datasetID string) ([]FactoryValidationCase, error) {
	dataset, err := repo.Get(ctx, strings.TrimSpace(datasetID))
	if err != nil {
		return nil, fmt.Errorf("读取数据集样例失败：%w", err)
	}
	if dataset == nil {
		return nil, fmt.Errorf("数据集 %q 不存在", strings.TrimSpace(datasetID))
	}
	if len(dataset.Rows) == 0 {
		return nil, fmt.Errorf("数据集 %q 没有可用于评测的样例行", strings.TrimSpace(datasetID))
	}
	cases := make([]FactoryValidationCase, 0, len(dataset.Rows))
	for index, row := range dataset.Rows {
		facts := make(map[string]string, len(row))
		for key, value := range row {
			facts[key] = value
		}
		caseID := strings.TrimSpace(facts["case_id"])
		delete(facts, "case_id")
		input := strings.TrimSpace(facts["input"])
		delete(facts, "input")
		expected := strings.TrimSpace(facts["expected_status"])
		delete(facts, "expected_status")
		if expected == "" {
			expected = strings.TrimSpace(facts["expected"])
			delete(facts, "expected")
		}
		status := map[string]string{}
		if expected != "" {
			status["*"] = expected
		}
		cases = append(cases, FactoryValidationCase{
			ID:             firstNonEmpty(caseID, fmt.Sprintf("%s-%d", dataset.ID, index+1)),
			Input:          input,
			Facts:          facts,
			ExpectedStatus: status,
		})
	}
	return cases, nil
}

// ValidationCasesFromDataset exposes the bounded dataset-to-case adapter to
// compatibility callers and transport tests without exposing repository
// internals or making the dataset store part of the FDE release model.
func ValidationCasesFromDataset(ctx context.Context, repo datasupplyports.IDatasetRepository, datasetID string) ([]FactoryValidationCase, error) {
	return factoryValidationCasesFromDataset(ctx, repo, datasetID)
}

func factoryValidationEvaluation(ctx context.Context, dryRun *aiplogic.LogicDryRunService, accepted []factoryReleaseCandidate, cases []FactoryValidationCase) *FactoryValidationEvaluation {
	evaluation := &FactoryValidationEvaluation{Results: make([]FactoryValidationCaseResult, 0)}
	if len(cases) == 0 {
		return evaluation
	}
	for _, candidate := range accepted {
		if !strings.EqualFold(candidate.Kind, "logic") && !strings.EqualFold(candidate.Kind, "policy") {
			continue
		}
		for index, testCase := range cases {
			caseID := strings.TrimSpace(testCase.ID)
			if caseID == "" {
				caseID = fmt.Sprintf("case-%d", index+1)
			}
			ruleID := candidate.ID
			if candidate.Payload != nil && strings.TrimSpace(fmt.Sprint(candidate.Payload["id"])) != "" {
				ruleID = strings.TrimSpace(fmt.Sprint(candidate.Payload["id"]))
			}
			expected := strings.TrimSpace(testCase.ExpectedStatus[candidate.ID])
			if expected == "" {
				expected = strings.TrimSpace(testCase.ExpectedStatus[ruleID])
			}
			if expected == "" {
				expected = strings.TrimSpace(testCase.ExpectedStatus["*"])
			}
			// Pack rule cases are keyed by their source rule id. Do not create
			// artificial review rows for the other 98 policies when one case is
			// intended for a single policy.
			if strings.EqualFold(candidate.Kind, "policy") && expected == "" {
				continue
			}
			item := FactoryValidationCaseResult{CaseID: caseID, LogicID: candidate.ID, Expected: expected, State: "review"}
			evaluation.Total++
			if strings.EqualFold(candidate.Kind, "policy") {
				actual, evaluated, detail := evaluateFactoryPolicy(ruleID, testCase.Facts)
				if !evaluated {
					item.Detail = detail
					evaluation.Review++
					evaluation.Results = append(evaluation.Results, item)
					continue
				}
				item.Actual = actual
				if expected == "" {
					item.Detail = "未提供 expected_status，保留为人工复核"
					evaluation.Review++
				} else if strings.EqualFold(expected, actual) {
					item.State = "passed"
					item.Detail = "策略结果与预期一致"
					evaluation.Passed++
				} else {
					item.State = "failed"
					item.Detail = fmt.Sprintf("预期 %s，实际 %s", expected, actual)
					evaluation.Failed++
				}
				evaluation.Results = append(evaluation.Results, item)
				continue
			}
			if dryRun == nil {
				item.Detail = "未配置 Logic dry-run，无法执行案例"
				evaluation.Review++
				evaluation.Results = append(evaluation.Results, item)
				continue
			}
			response, err := dryRun.Run(ctx, aiplogic.DryRunRequest{LogicID: candidate.ID, Input: testCase.Input, Context: testCase.Facts})
			if err != nil {
				item.Detail = err.Error()
				evaluation.Review++
				evaluation.Results = append(evaluation.Results, item)
				continue
			}
			item.Actual = response.Status
			if expected == "" {
				item.Detail = "未提供 expected_status，保留为人工复核"
				evaluation.Review++
			} else if strings.EqualFold(expected, response.Status) {
				item.State = "passed"
				item.Detail = "实际状态与预期一致"
				evaluation.Passed++
			} else {
				item.State = "failed"
				item.Detail = fmt.Sprintf("预期 %s，实际 %s", expected, response.Status)
				evaluation.Failed++
			}
			evaluation.Results = append(evaluation.Results, item)
		}
	}
	return evaluation
}

// evaluateFactoryPolicy covers the small deterministic subset of the
// contract-review smoke suite. Unknown policies remain review cases; they are
// never guessed from Chinese prose or silently treated as passed.
func evaluateFactoryPolicy(ruleID string, facts map[string]string) (actual string, evaluated bool, detail string) {
	value := func(key string) string { return strings.TrimSpace(facts[key]) }
	number := func(key string) (float64, bool) {
		parsed, err := strconv.ParseFloat(value(key), 64)
		return parsed, err == nil
	}
	boolean := func(key string) (bool, bool) {
		parsed, err := strconv.ParseBool(value(key))
		return parsed, err == nil
	}
	switch ruleID {
	case "HS-SC-005":
		cases, ok := number("customer.enforcement_cases")
		if !ok {
			return "", false, "缺少 customer.enforcement_cases，需人工复核"
		}
		if cases <= 0 {
			return "pass", true, "没有被执行案件"
		}
		return "reserve", true, "存在被执行案件，要求增信"
	case "HS-SC-039":
		rate, ok := number("contract.tax_rate")
		if !ok || value("contract.transaction_type") == "" {
			return "", false, "缺少货物类型或税率，需人工复核"
		}
		if value("contract.transaction_type") == "goods" && rate == 0.13 {
			return "pass", true, "货物销售税率为 13%"
		}
		return "reject", true, "货物销售税率不是 13%"
	case "HS-SC-046":
		amount, amountOK := number("order.advance_amount")
		funded, fundedOK := boolean("treasury.funding_confirmation")
		if !amountOK || !fundedOK {
			return "", false, "缺少垫资金额或资金匹配确认，需人工复核"
		}
		if amount > 5000000 && funded {
			return "pass", true, "大额垫资已有资金匹配"
		}
		return "reject", true, "大额垫资无法匹配资金"
	case "HS-PC-001":
		complete, ok := boolean("contract.required_elements_complete")
		if !ok {
			return "", false, "缺少合同要素完整性，需人工复核"
		}
		if complete {
			return "pass", true, "采购合同基本要素齐备"
		}
		return "modify", true, "采购合同缺少必要要素"
	case "HS-PC-004":
		rate, ok := number("contract.customer_late_payment_penalty_rate")
		if !ok {
			return "", false, "缺少逾期付款违约金比例，需人工复核"
		}
		if rate <= 0.0003 {
			return "pass", true, "逾期付款违约金未超过上限"
		}
		return "reject", true, "逾期付款违约金超过上限"
	case "HS-PP-005":
		payment, paymentOK := number("payment_request.payment_ratio")
		collection, collectionOK := number("sales_contract.collection_ratio")
		if value("sales_contract.type") == "" || !paymentOK || !collectionOK {
			return "", false, "缺少 BKB 付款比例或回款比例，需人工复核"
		}
		if value("sales_contract.type") == "BKB" && payment <= collection {
			return "pass", true, "采购付款比例不高于销售回款比例"
		}
		return "reserve", true, "采购付款比例高于销售回款比例"
	case "HS-LN-005":
		contractMethod, loanMethod := value("contract.payment_method"), value("loan.payment_method")
		if contractMethod == "" || loanMethod == "" {
			return "", false, "缺少合同或借款付款方式，需人工复核"
		}
		if contractMethod == "guarantee" && loanMethod != "guarantee" {
			return "reject", true, "合同要求保函但未走保函流程"
		}
		if loanMethod == "wire" || loanMethod == "online_bank" || loanMethod == "guarantee" {
			return "pass", true, "付款方式与合同要求一致"
		}
		return "manual", true, "其他付款方式转人工"
	case "HS-GF-002":
		amount, amountOK := number("guarantee.amount")
		registered, registeredOK := boolean("guarantee.pre_registration")
		if !amountOK || !registeredOK || value("guarantee.template_type") == "" {
			return "", false, "缺少保函金额、模板或提前报备状态，需人工复核"
		}
		if amount > 5000000 && value("guarantee.template_type") == "bank" && registered {
			return "pass", true, "大额银行模板保函已提前报备"
		}
		return "reject", true, "大额保函未满足提前报备条件"
	case "HS-EX-001":
		for _, key := range []string{"employee.performance_ytd", "department.budget", "employee.expense_ytd"} {
			if _, ok := facts[key]; !ok {
				return "manual", true, "费用审批展示字段缺失，需补充数据"
			}
		}
		return "display", true, "展示经营数据，不执行评审判断"
	default:
		return "", false, "未配置该规则的确定性评估器，需人工复核"
	}
}

func factoryValidationSteps(ctx context.Context, dryRun *aiplogic.LogicDryRunService, accepted []factoryReleaseCandidate, req FactoryValidationRequest) []FactoryValidationStep {
	steps := make([]FactoryValidationStep, 0, len(accepted))
	for _, candidate := range accepted {
		step := FactoryValidationStep{ID: candidate.ID, Title: candidate.Title, Kind: candidate.Kind, State: "planned", Detail: "只读沙箱步骤；不会调用外部 Action", ExternalWrite: false}
		if strings.EqualFold(candidate.Kind, "logic") && dryRun != nil {
			resp, err := dryRun.Run(ctx, aiplogic.DryRunRequest{LogicID: candidate.ID, Input: req.Input, Context: req.Facts})
			if err != nil {
				step.State = "warning"
				step.Detail = fmt.Sprintf("Logic dry-run 未能执行：%v；未产生外部写入", err)
			} else {
				step.State = resp.Status
				step.Detail = resp.Explanation
				if step.Detail == "" {
					step.Detail = "Logic 已完成只读评估；未产生外部写入"
				}
			}
		}
		steps = append(steps, step)
	}
	return steps
}

func factoryValidationComparisons(ctx context.Context, dryRun *aiplogic.LogicDryRunService, accepted []factoryReleaseCandidate, req FactoryValidationRequest) []FactoryValidationComparison {
	comparisons := make([]FactoryValidationComparison, 0)
	for _, candidate := range accepted {
		if !strings.EqualFold(candidate.Kind, "logic") {
			continue
		}
		comparison := FactoryValidationComparison{ID: candidate.ID, Title: candidate.Title, Before: "unavailable", After: "unavailable", Detail: "未配置 Logic dry-run，无法比较基线和假设"}
		if dryRun == nil {
			comparisons = append(comparisons, comparison)
			continue
		}
		before, beforeErr := dryRun.Run(ctx, aiplogic.DryRunRequest{LogicID: candidate.ID, Input: req.Input, Context: req.BaselineFacts})
		after, afterErr := dryRun.Run(ctx, aiplogic.DryRunRequest{LogicID: candidate.ID, Input: req.Input, Context: req.Facts})
		if beforeErr != nil || afterErr != nil {
			comparison.Detail = "基线或假设事实不足，未形成确定性差异"
			if beforeErr != nil {
				comparison.Detail += fmt.Sprintf(" 基线：%v。", beforeErr)
			}
			if afterErr != nil {
				comparison.Detail += fmt.Sprintf(" 假设：%v。", afterErr)
			}
			comparisons = append(comparisons, comparison)
			continue
		}
		comparison.Before, comparison.After = before.Status, after.Status
		comparison.Changed = comparison.Before != comparison.After
		comparison.Detail = "基线与假设均完成只读评估；未产生外部写入"
		comparisons = append(comparisons, comparison)
	}
	return comparisons
}

func validationCheck(key, label string, passed bool, count int, failure string) FactoryValidationCheck {
	if passed {
		return FactoryValidationCheck{Key: key, Label: label, State: "passed", Detail: fmt.Sprintf("%d 项已接受定义通过检查", count)}
	}
	return FactoryValidationCheck{Key: key, Label: label, State: "failed", Detail: failure}
}

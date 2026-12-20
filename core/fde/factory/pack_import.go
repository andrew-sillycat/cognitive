package factory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"dintal.io/harvest/fde/workspace"
)

// FactoryPackImportRequest imports a reviewed industry pack into a project
// draft.  Import is deliberately a proposal operation: every imported
// candidate remains pending until the project owner accepts it.
type FactoryPackImportRequest struct {
	PackID  string `json:"pack_id"`
	Replace bool   `json:"replace,omitempty"`
	Actor   string `json:"actor,omitempty"`
}

type FactoryPackImportResponse struct {
	WorkspaceID    string         `json:"workspace_id"`
	PackID         string         `json:"pack_id"`
	PackRevision   string         `json:"pack_revision"`
	Revision       string         `json:"revision"`
	CandidateCount int            `json:"candidate_count"`
	TestCaseCount  int            `json:"test_case_count"`
	Counts         map[string]int `json:"counts"`
	Sources        []string       `json:"sources"`
}

// FactoryPackValidationCase is the portable pack form of a validation case.
// The validation service owns the richer runtime case type; import only needs
// to preserve this JSON envelope in the project draft.
type FactoryPackValidationCase struct {
	ID             string            `json:"id"`
	Input          string            `json:"input,omitempty"`
	Facts          map[string]string `json:"facts,omitempty"`
	ExpectedStatus map[string]string `json:"expected_status,omitempty"`
}

// FactoryPackImportService projects the portable JSON industry pack into the
// same project draft envelope used by AI-generated candidates.  It is an
// adapter, not a second ontology store: the imported raw item remains in the
// candidate payload and is later validated/reviewed by the normal Factory
// release chain.
type FactoryPackImportService struct {
	workspace *workspace.WorkspaceService
	root      string
}

func NewFactoryPackImportService(workspace *workspace.WorkspaceService, root string) *FactoryPackImportService {
	return &FactoryPackImportService{workspace: workspace, root: strings.TrimSpace(root)}
}

func (s *FactoryPackImportService) Import(ctx context.Context, workspaceID string, req FactoryPackImportRequest) (*FactoryPackImportResponse, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory pack import service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" || strings.TrimSpace(req.PackID) == "" {
		return nil, fmt.Errorf("workspace id and pack id are required")
	}
	if _, err := s.workspace.Get(ctx, workspaceID); err != nil {
		return nil, err
	}
	packID := strings.TrimSpace(req.PackID)
	if filepath.Base(packID) != packID || strings.Contains(packID, "..") {
		return nil, fmt.Errorf("invalid pack id")
	}
	if s.root == "" {
		return nil, fmt.Errorf("industry pack root is not configured")
	}
	packDir := filepath.Join(s.root, packID)
	if info, err := os.Stat(packDir); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("industry pack %s not found", packID)
	}

	if _, err := os.Stat(filepath.Join(packDir, "ontology", "metrics.json")); err == nil {
		return nil, fmt.Errorf("ontology/metrics.json 已停用，请先将事实迁移到属性、计算迁移到函数")
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if !req.Replace {
		if existing, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", "draft"); err != nil {
			return nil, err
		} else if len(existing) > 0 {
			return nil, fmt.Errorf("workspace already has a draft; set replace=true to import the pack")
		}
	} else if existingSources, err := s.workspace.ListSources(ctx, workspaceID); err != nil {
		return nil, err
	} else {
		for _, source := range existingSources {
			if err := s.workspace.RemoveSource(ctx, workspaceID, source); err != nil {
				return nil, err
			}
		}
	}

	manifest, err := readJSONFile(filepath.Join(packDir, "pack.json"))
	if err != nil {
		return nil, fmt.Errorf("read pack manifest: %w", err)
	}
	packRevision := strings.TrimSpace(asString(manifest["revision"]))
	if packRevision == "" {
		packRevision = "candidate"
	}

	type sourceFile struct {
		path string
		key  string
		kind string
	}
	files := []sourceFile{
		{path: "ontology/classes.json", key: "classes", kind: "object"},
		{path: "ontology/relations.json", key: "relations", kind: "relation"},
		{path: "ontology/analysis_specs.json", key: "definitions", kind: "analysis_spec"},
		{path: "ontology/journey_templates.json", key: "templates", kind: "journey"},
		{path: "knowledge/rules.json", key: "rules", kind: "policy"},
	}
	testCases, err := loadFactoryPackTestCases(packDir, manifest)
	if err != nil {
		return nil, err
	}
	candidates := make([]map[string]any, 0)
	counts := map[string]int{}
	sources := make([]string, 0, len(files))
	for _, file := range files {
		document, err := readJSONFile(filepath.Join(packDir, file.path))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", file.path, err)
		}
		items, ok := document[file.key].([]any)
		if !ok {
			return nil, fmt.Errorf("%s.%s must be an array", file.path, file.key)
		}
		source := "industry-pack://" + packID + "/" + file.path
		sources = append(sources, source)
		for index, item := range items {
			payload, ok := item.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%s item %d must be an object", file.path, index)
			}
			id := asString(payload["id"])
			if id == "" {
				id = asString(payload["journey_type"])
			}
			if id == "" {
				id = fmt.Sprintf("%s-%d", file.kind, index+1)
			}
			title := asString(payload["name"])
			if title == "" {
				title = asString(payload["label"])
			}
			if title == "" {
				title = asString(payload["title"])
			}
			if title == "" {
				title = id
			}
			candidateID := packID + ":" + file.kind + ":" + id
			candidate := map[string]any{
				"id": candidateID, "title": title, "kind": file.kind,
				"state": "pending", "origin": "import", "source": source,
				"confidence": 100, "reason": "来自已登记行业方案包，等待项目确认",
				"payload": payload,
			}
			candidates = append(candidates, candidate)
			counts[file.kind]++
		}
	}
	// The portable relation files use domain/range names while the project
	// projection links candidate IDs. Add only a derived view hint; the raw
	// relation payload remains unchanged for provenance and later validation.
	objectIDs := make(map[string]string)
	for _, candidate := range candidates {
		if strings.EqualFold(asString(candidate["kind"]), "object") {
			payload, _ := candidate["payload"].(map[string]any)
			if payload != nil {
				if id := asString(payload["id"]); id != "" {
					objectIDs[id] = asString(candidate["id"])
				}
			}
		}
	}
	for _, candidate := range candidates {
		if !strings.EqualFold(asString(candidate["kind"]), "relation") {
			continue
		}
		payload, _ := candidate["payload"].(map[string]any)
		if payload == nil {
			continue
		}
		if from := objectIDs[asString(payload["domain"])]; from != "" {
			payload["source_ref"] = from
		}
		if to := objectIDs[asString(payload["range"])]; to != "" {
			payload["target_ref"] = to
		}
		if asString(payload["label"]) == "" {
			payload["label"] = asString(candidate["title"])
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return fmt.Sprint(candidates[i]["id"]) < fmt.Sprint(candidates[j]["id"])
	})

	goal := "导入行业方案包：" + asString(manifest["label"])
	if solution, solutionErr := readJSONFile(filepath.Join(packDir, "solution.json")); solutionErr == nil {
		if description := asString(solution["description"]); description != "" {
			goal = description
		}
	}
	revisionSeed := packID + "|" + packRevision + "|" + fmt.Sprint(len(candidates))
	digest := sha256.Sum256([]byte(revisionSeed))
	revision := "pack·" + hex.EncodeToString(digest[:])[:10]
	draft := map[string]any{
		"goal": goal, "request": goal, "status": "draft", "revision": revision,
		"pack_id": packID, "pack_revision": packRevision, "candidates": candidates,
		"imported_by": strings.TrimSpace(req.Actor),
	}
	encoded, err := json.Marshal(draft)
	if err != nil {
		return nil, fmt.Errorf("encode imported draft: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", string(encoded)); err != nil {
		return nil, err
	}
	if len(testCases) > 0 {
		caseBytes, err := json.Marshal(testCases)
		if err != nil {
			return nil, fmt.Errorf("encode pack test cases: %w", err)
		}
		if err := s.workspace.PutCognition(ctx, workspaceID, "solution", "draft", "test_cases", string(caseBytes)); err != nil {
			return nil, err
		}
	}
	packManifest, _ := json.Marshal(map[string]any{"pack_id": packID, "pack_revision": packRevision, "source": "industry-pack://" + packID + "/pack.json", "candidate_count": len(candidates)})
	if err := s.workspace.PutCognition(ctx, workspaceID, "solution", "draft", "pack_manifest", string(packManifest)); err != nil {
		return nil, err
	}
	for _, source := range sources {
		if err := s.workspace.AddSource(ctx, workspaceID, source); err != nil {
			return nil, err
		}
	}
	return &FactoryPackImportResponse{WorkspaceID: workspaceID, PackID: packID, PackRevision: packRevision, Revision: revision, CandidateCount: len(candidates), TestCaseCount: len(testCases), Counts: counts, Sources: sources}, nil
}

func loadFactoryPackTestCases(packDir string, manifest map[string]any) ([]FactoryPackValidationCase, error) {
	entries, ok := manifest["test_case_files"].([]any)
	if !ok || len(entries) == 0 {
		return []FactoryPackValidationCase{}, nil
	}
	cases := make([]FactoryPackValidationCase, 0)
	for _, entry := range entries {
		relative := filepath.Clean(asString(entry))
		if relative == "." || filepath.IsAbs(relative) {
			return nil, fmt.Errorf("invalid test case path %q", relative)
		}
		document, err := readJSONFile(filepath.Join(packDir, relative))
		if err != nil {
			return nil, fmt.Errorf("read test cases %s: %w", relative, err)
		}
		items, ok := document["cases"].([]any)
		if !ok {
			return nil, fmt.Errorf("%s.cases must be an array", relative)
		}
		for index, raw := range items {
			item, ok := raw.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%s case %d must be an object", relative, index)
			}
			facts := map[string]string{}
			if inputs, ok := item["inputs"].(map[string]any); ok {
				for key, value := range inputs {
					facts[key] = formatFactoryTestValue(value)
				}
			}
			ruleID := asString(item["rule_id"])
			expected := asString(item["expected"])
			expectedStatus := map[string]string{}
			if ruleID != "" && expected != "" {
				expectedStatus[ruleID] = expected
			}
			caseID := asString(item["case_id"])
			if caseID == "" {
				caseID = fmt.Sprintf("pack-case-%d", len(cases)+1)
			}
			cases = append(cases, FactoryPackValidationCase{ID: caseID, Facts: facts, ExpectedStatus: expectedStatus})
		}
	}
	return cases, nil
}

func formatFactoryTestValue(value any) string {
	switch typed := value.(type) {
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(typed)
	case string:
		return typed
	default:
		encoded, err := json.Marshal(value)
		if err == nil {
			return string(encoded)
		}
		return fmt.Sprint(value)
	}
}

func readJSONFile(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	return value, nil
}

func asString(value any) string {
	text := strings.TrimSpace(fmt.Sprint(value))
	if text == "<nil>" {
		return ""
	}
	return text
}

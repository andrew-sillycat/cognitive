package pipeline

import (
	"context"
	"dintal.io/ontology/schema"
	"fmt"
	"maps"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type SampleSourceProvider interface {
	LoadSample(ctx context.Context, node DefinitionNode, descriptor OperatorDescriptor, limit int) ([]Row, error)
}

// SampleExecutor 是扩展算子的显式样本运行适配器。Registry 中出现 api://、mcp://
// 或 skill:// 只代表契约可见；宿主还必须按 implementation ref 注入适配器才能执行。
type SampleExecutor interface {
	ExecuteSample(ctx context.Context, node DefinitionNode, descriptor OperatorDescriptor, target OntologyTarget, inputs map[string][][]Row, limit int) (map[string][]Row, error)
}

type SampleExecutorFunc func(context.Context, DefinitionNode, OperatorDescriptor, OntologyTarget, map[string][][]Row, int) (map[string][]Row, error)

func (f SampleExecutorFunc) ExecuteSample(ctx context.Context, node DefinitionNode, descriptor OperatorDescriptor, target OntologyTarget, inputs map[string][][]Row, limit int) (map[string][]Row, error) {
	return f(ctx, node, descriptor, target, inputs, limit)
}

type SampleExecutorRegistry interface {
	ResolveSampleExecutor(implementation string) (SampleExecutor, bool)
}

type StaticSampleExecutorRegistry struct {
	byImplementation map[string]SampleExecutor
}

type ChainedSampleExecutorRegistry struct {
	registries []SampleExecutorRegistry
}

func NewStaticSampleExecutorRegistry(executors map[string]SampleExecutor) *StaticSampleExecutorRegistry {
	copyOfExecutors := make(map[string]SampleExecutor, len(executors))
	for implementation, executor := range executors {
		if strings.TrimSpace(implementation) != "" && executor != nil {
			copyOfExecutors[implementation] = executor
		}
	}
	return &StaticSampleExecutorRegistry{byImplementation: copyOfExecutors}
}

func (r *StaticSampleExecutorRegistry) ResolveSampleExecutor(implementation string) (SampleExecutor, bool) {
	if r == nil {
		return nil, false
	}
	executor, ok := r.byImplementation[implementation]
	return executor, ok
}

func ChainSampleExecutorRegistries(registries ...SampleExecutorRegistry) *ChainedSampleExecutorRegistry {
	items := make([]SampleExecutorRegistry, 0, len(registries))
	for _, registry := range registries {
		if registry != nil {
			items = append(items, registry)
		}
	}
	return &ChainedSampleExecutorRegistry{registries: items}
}

func (r *ChainedSampleExecutorRegistry) ResolveSampleExecutor(implementation string) (SampleExecutor, bool) {
	if r == nil {
		return nil, false
	}
	for _, registry := range r.registries {
		if executor, ok := registry.ResolveSampleExecutor(implementation); ok {
			return executor, true
		}
	}
	return nil, false
}

type SampleNodeResult struct {
	NodeID       string                 `json:"node_id"`
	OperatorRef  string                 `json:"operator_ref"`
	Status       string                 `json:"status"`
	InputRows    int                    `json:"input_rows"`
	OutputRows   map[string]int         `json:"output_rows"`
	PreviewPort  string                 `json:"preview_port,omitempty"`
	Preview      []Row                  `json:"preview,omitempty"`
	Diagnostics  *SampleNodeDiagnostics `json:"diagnostics,omitempty"`
	DurationMS   int64                  `json:"duration_ms"`
	ErrorMessage string                 `json:"error_message,omitempty"`
}

// SampleNodeDiagnostics is a bounded observability projection over the full
// output selected for preview. It deliberately contains only counts, ranges
// and field names: document text, model output and binary payloads never enter
// the run summary through diagnostics.
type SampleNodeDiagnostics struct {
	TotalRows      int            `json:"total_rows"`
	PageCount      int            `json:"page_count,omitempty"`
	PageStart      int            `json:"page_start,omitempty"`
	PageEnd        int            `json:"page_end,omitempty"`
	EvidenceRows   int            `json:"evidence_rows,omitempty"`
	IssueRows      int            `json:"issue_rows,omitempty"`
	BlockKinds     map[string]int `json:"block_kinds,omitempty"`
	OCRStatuses    map[string]int `json:"ocr_statuses,omitempty"`
	OCRProviders   map[string]int `json:"ocr_providers,omitempty"`
	CandidateKinds map[string]int `json:"candidate_kinds,omitempty"`
	RedactedFields []string       `json:"redacted_fields,omitempty"`
}

type SampleRunResult struct {
	Status     string             `json:"status"`
	Revision   int                `json:"revision"`
	SampleSize int                `json:"sample_size"`
	StartedAt  string             `json:"started_at"`
	FinishedAt string             `json:"finished_at"`
	DurationMS int64              `json:"duration_ms"`
	Nodes      []SampleNodeResult `json:"nodes"`
	Issues     []string           `json:"issues"`
}

// RunSample 执行已编译 Definition 的有限样本。sink 算子只返回 preview receipt，
// 不调用正式事实写入器，因此样本试跑永远不会修改 L1。
func RunSample(ctx context.Context, def Definition, plan ExecutionPlan, provider SampleSourceProvider, limit int) SampleRunResult {
	return RunSampleWithExecutors(ctx, def, plan, provider, nil, limit)
}

// RunSampleWithExecutors 执行内置算子，并只对宿主显式注入的扩展实现开放样本调用。
func RunSampleWithExecutors(ctx context.Context, def Definition, plan ExecutionPlan, provider SampleSourceProvider, executors SampleExecutorRegistry, limit int) SampleRunResult {
	return RunSampleWithModel(ctx, def, plan, provider, executors, limit, nil)
}

func RunSampleWithModel(ctx context.Context, def Definition, plan ExecutionPlan, provider SampleSourceProvider, executors SampleExecutorRegistry, limit int, model *schema.OntologyModel) SampleRunResult {
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	started := time.Now()
	result := SampleRunResult{Status: "success", Revision: def.Metadata.Revision, SampleSize: limit, StartedAt: started.UTC().Format(time.RFC3339), Nodes: []SampleNodeResult{}, Issues: []string{}}
	outputs := map[string][]Row{}
	incoming := map[string][]DefinitionEdge{}
	for _, edge := range def.Spec.Edges {
		incoming[edge.To.Node] = append(incoming[edge.To.Node], edge)
	}
	for _, stage := range plan.Stages {
		for _, planned := range stage.Nodes {
			if err := ctx.Err(); err != nil {
				return finishSampleRun(result, started, "failed", "sample run cancelled: "+err.Error())
			}
			nodeStarted := time.Now()
			inputs := map[string][][]Row{}
			inputCount := 0
			for _, edge := range incoming[planned.Node.ID] {
				batch := cloneRows(outputs[sampleEndpointKey(edge.From.Node, edge.From.Port)])
				inputs[edge.To.Port] = append(inputs[edge.To.Port], batch)
				inputCount += len(batch)
			}
			nodeTarget, targetErr := ResolveDefinitionNodeTarget(def, planned.Node)
			var nodeOutputs map[string][]Row
			var err error
			if targetErr != nil {
				err = targetErr
			} else {
				nodeOutputs, err = executeSampleNode(ctx, planned, nodeTarget, inputs, provider, executors, limit, model)
			}
			nodeResult := SampleNodeResult{
				NodeID: planned.Node.ID, OperatorRef: planned.Node.OperatorRef, Status: "success",
				InputRows: inputCount, OutputRows: map[string]int{}, DurationMS: time.Since(nodeStarted).Milliseconds(),
			}
			if err != nil {
				nodeResult.Status = "failed"
				nodeResult.ErrorMessage = err.Error()
				result.Nodes = append(result.Nodes, nodeResult)
				return finishSampleRun(result, started, "failed", fmt.Sprintf("%s: %v", planned.Node.ID, err))
			}
			ports := make([]string, 0, len(nodeOutputs))
			for port, rows := range nodeOutputs {
				ports = append(ports, port)
				outputs[sampleEndpointKey(planned.Node.ID, port)] = cloneRows(rows)
				nodeResult.OutputRows[port] = len(rows)
			}
			sort.Strings(ports)
			for _, port := range ports {
				if rows := nodeOutputs[port]; len(rows) > 0 {
					nodeResult.PreviewPort = port
					nodeResult.Diagnostics = analyzeSampleRows(rows)
					nodeResult.Preview = sanitizeSamplePreview(rows[:minInt(5, len(rows))])
					break
				}
			}
			nodeResult.DurationMS = time.Since(nodeStarted).Milliseconds()
			result.Nodes = append(result.Nodes, nodeResult)
		}
	}
	return finishSampleRun(result, started, "success", "")
}

func executeSampleNode(ctx context.Context, planned PlannedNode, target OntologyTarget, inputs map[string][][]Row, provider SampleSourceProvider, executors SampleExecutorRegistry, limit int, model *schema.OntologyModel) (map[string][]Row, error) {
	node, descriptor := planned.Node, planned.Descriptor
	switch node.OperatorRef {
	case "source.table@1", "source.file@1", "source.document@1":
		if provider == nil {
			return nil, fmt.Errorf("sample source provider not configured")
		}
		rows, err := provider.LoadSample(ctx, node, descriptor, limit)
		if err != nil {
			return nil, err
		}
		port := "records"
		if node.OperatorRef == "source.document@1" {
			port = "document"
		}
		return map[string][]Row{port: rows}, nil
	}
	if outputs, handled, err := ExecuteBuiltinRowsWithModel(node, target, inputs, model); handled {
		return outputs, err
	}
	switch node.OperatorRef {
	case "quality.gate@1":
		accepted, issues := gateSampleCandidates(flattenSampleInputs(inputs["candidates"]))
		return map[string][]Row{"accepted": accepted, "issues": issues}, nil
	case "sink.graph-upsert@1":
		rows := flattenSampleInputs(inputs["accepted"])
		byTarget := map[string]int{}
		for _, row := range rows {
			kind := strings.TrimSpace(fmt.Sprint(row["_candidate_kind"]))
			ref := strings.TrimSpace(fmt.Sprint(row["_target_ref"]))
			if kind == "" || kind == "<nil>" || ref == "" || ref == "<nil>" {
				kind, ref = target.Kind, target.Ref
			}
			ref = strings.TrimPrefix(ref, kind+"://")
			byTarget[kind+"://"+ref]++
		}
		return map[string][]Row{"receipt": {{"sample_only": true, "would_upsert": len(rows), "would_upsert_by_target": byTarget}}}, nil
	case "sink.quarantine@1":
		rows := flattenSampleInputs(inputs["issues"])
		return map[string][]Row{"receipt": {{"sample_only": true, "would_quarantine": len(rows)}}}, nil
	default:
		if executors != nil {
			if executor, ok := executors.ResolveSampleExecutor(descriptor.Implementation); ok {
				return executor.ExecuteSample(ctx, node, descriptor, target, inputs, limit)
			}
		}
		return nil, fmt.Errorf("operator has no sample executor: %s", node.OperatorRef)
	}
}

// ExecuteBuiltinRows 执行不产生外部副作用的内置行算子。样本运行与生产 Runtime
// 共享这一实现，确保 Select/Filter/Join/Mapping 在两种模式下不会发生语义漂移。
// source、质量门禁和 sink 由宿主分别处理：生产质量门禁必须读取当前本体，sink 必须
// 经过 WriteGrant，因此它们不能复用样本预览逻辑。
func ExecuteBuiltinRows(node DefinitionNode, target OntologyTarget, inputs map[string][][]Row) (map[string][]Row, bool, error) {
	return ExecuteBuiltinRowsWithModel(node, target, inputs, nil)
}

func ExecuteBuiltinRowsWithModel(node DefinitionNode, target OntologyTarget, inputs map[string][][]Row, model *schema.OntologyModel) (map[string][]Row, bool, error) {
	switch node.OperatorRef {
	case "transform.select@1":
		mappings, err := parseArrowMappings(configString(node.Config, "projection"))
		if err != nil {
			return nil, true, err
		}
		rows := flattenSampleInputs(inputs["records"])
		out := make([]Row, 0, len(rows))
		for _, row := range rows {
			projected := copySampleMetadata(row)
			for source, destination := range mappings {
				if value, ok := row[source]; ok {
					projected[destination] = value
				}
			}
			out = append(out, projected)
		}
		return map[string][]Row{"records": out}, true, nil
	case "transform.filter@1":
		rows, err := filterSampleRows(flattenSampleInputs(inputs["records"]), configString(node.Config, "expression"))
		return map[string][]Row{"records": rows}, true, err
	case "transform.aggregate@1":
		rows, err := aggregateSampleRows(flattenSampleInputs(inputs["records"]), configString(node.Config, "group_by"), configString(node.Config, "measures"))
		return map[string][]Row{"records": rows}, true, err
	case "transform.join@1":
		rows, err := joinSampleRows(inputs["records"], configString(node.Config, "left_key"), configString(node.Config, "right_key"), configString(node.Config, "join_type"))
		return map[string][]Row{"records": rows}, true, err
	case "transform.dedup@1":
		rows, err := dedupSampleRows(flattenSampleInputs(inputs["records"]), configString(node.Config, "keys"), configString(node.Config, "keep"))
		return map[string][]Row{"records": rows}, true, err
	case "knowledge.identity@1":
		return map[string][]Row{"records": cloneRows(flattenSampleInputs(inputs["records"]))}, true, nil
	case "knowledge.entity-map@1":
		return map[string][]Row{"candidates": mapEntityCandidates(flattenSampleInputs(inputs["records"]), target, node.Config, model)}, true, nil
	case "knowledge.relation-map@1":
		return map[string][]Row{"candidates": mapRelationCandidates(flattenSampleInputs(inputs["records"]), target, configString(node.Config, "source_identity"), configString(node.Config, "target_identity"))}, true, nil
	default:
		return nil, false, nil
	}
}

func finishSampleRun(result SampleRunResult, started time.Time, status, issue string) SampleRunResult {
	result.Status = status
	if issue != "" {
		result.Issues = append(result.Issues, issue)
	}
	finished := time.Now()
	result.FinishedAt = finished.UTC().Format(time.RFC3339)
	result.DurationMS = finished.Sub(started).Milliseconds()
	return result
}

func sampleEndpointKey(node, port string) string { return node + ":" + port }

func flattenSampleInputs(batches [][]Row) []Row {
	out := make([]Row, 0)
	for _, batch := range batches {
		out = append(out, cloneRows(batch)...)
	}
	return out
}

func cloneRows(rows []Row) []Row {
	out := make([]Row, 0, len(rows))
	for _, row := range rows {
		clone := Row{}
		for key, value := range row {
			clone[key] = value
		}
		out = append(out, clone)
	}
	return out
}

const maxSamplePreviewStringRunes = 4096
const maxSampleDiagnosticValues = 16

func analyzeSampleRows(rows []Row) *SampleNodeDiagnostics {
	diagnostics := &SampleNodeDiagnostics{
		TotalRows:      len(rows),
		BlockKinds:     map[string]int{},
		OCRStatuses:    map[string]int{},
		OCRProviders:   map[string]int{},
		CandidateKinds: map[string]int{},
	}
	pages := map[int]struct{}{}
	redactedFields := map[string]struct{}{}
	for _, row := range rows {
		for _, key := range []string{"_source_page", "_source_page_end"} {
			if page, ok := sampleDiagnosticInt(row[key]); ok && page > 0 {
				pages[page] = struct{}{}
				if diagnostics.PageStart == 0 || page < diagnostics.PageStart {
					diagnostics.PageStart = page
				}
				if page > diagnostics.PageEnd {
					diagnostics.PageEnd = page
				}
			}
		}
		if sampleValuePresent(row["_document_digest"]) || sampleValuePresent(row["_evidence_ref"]) || sampleValuePresent(row["_source_path"]) {
			diagnostics.EvidenceRows++
		}
		if sampleValuePresent(row["_quality_issue"]) || sampleValuePresent(row["_sample_issue"]) {
			diagnostics.IssueRows++
		}
		incrementSampleDiagnostic(diagnostics.BlockKinds, row["block_kind"])
		incrementSampleDiagnostic(diagnostics.OCRStatuses, row["_ocr_status"])
		incrementSampleDiagnostic(diagnostics.OCRProviders, row["_ocr_provider"])
		incrementSampleDiagnostic(diagnostics.CandidateKinds, row["_candidate_kind"])
		for key, value := range row {
			lower := strings.ToLower(key)
			if strings.HasSuffix(lower, "_base64") || strings.Contains(lower, "content_base64") {
				redactedFields[key] = struct{}{}
				continue
			}
			if text, ok := value.(string); ok && len([]rune(text)) > maxSamplePreviewStringRunes {
				redactedFields[key] = struct{}{}
			}
		}
	}
	diagnostics.PageCount = len(pages)
	for key := range redactedFields {
		diagnostics.RedactedFields = append(diagnostics.RedactedFields, key)
	}
	sort.Strings(diagnostics.RedactedFields)
	if len(diagnostics.BlockKinds) == 0 {
		diagnostics.BlockKinds = nil
	}
	if len(diagnostics.OCRStatuses) == 0 {
		diagnostics.OCRStatuses = nil
	}
	if len(diagnostics.OCRProviders) == 0 {
		diagnostics.OCRProviders = nil
	}
	if len(diagnostics.CandidateKinds) == 0 {
		diagnostics.CandidateKinds = nil
	}
	return diagnostics
}

func incrementSampleDiagnostic(counter map[string]int, value any) {
	if !sampleValuePresent(value) {
		return
	}
	label := strings.TrimSpace(fmt.Sprint(value))
	if len([]rune(label)) > 80 {
		label = string([]rune(label)[:80]) + "…"
	}
	if _, exists := counter[label]; !exists && len(counter) >= maxSampleDiagnosticValues {
		counter["其他"]++
		return
	}
	counter[label]++
}

func sampleValuePresent(value any) bool {
	if value == nil {
		return false
	}
	text := strings.TrimSpace(fmt.Sprint(value))
	return text != "" && text != "<nil>"
}

func sampleDiagnosticInt(value any) (int, bool) {
	if !sampleValuePresent(value) {
		return 0, false
	}
	number, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(value)), 64)
	if err != nil {
		return 0, false
	}
	return int(number), true
}

// sanitizeSamplePreview prevents document/image payloads and unbounded model
// output from being persisted in sample-run JSON or sent to the browser. The
// execution graph still receives the exact row; only its observability
// projection is redacted and bounded.
func sanitizeSamplePreview(rows []Row) []Row {
	result := make([]Row, 0, len(rows))
	for _, row := range rows {
		preview := Row{}
		redacted := []string{}
		for key, value := range row {
			lower := strings.ToLower(key)
			if strings.HasSuffix(lower, "_base64") || strings.Contains(lower, "content_base64") {
				preview[key] = "[binary omitted]"
				redacted = append(redacted, key)
				continue
			}
			if text, ok := value.(string); ok {
				runes := []rune(text)
				if len(runes) > maxSamplePreviewStringRunes {
					preview[key] = string(runes[:maxSamplePreviewStringRunes]) + "…"
					redacted = append(redacted, key)
					continue
				}
			}
			preview[key] = value
		}
		if len(redacted) > 0 {
			sort.Strings(redacted)
			preview["_preview_redacted_fields"] = redacted
		}
		result = append(result, preview)
	}
	return result
}

func configString(config map[string]any, key string) string {
	return strings.TrimSpace(fmt.Sprint(config[key]))
}

func parseArrowMappings(spec string) (map[string]string, error) {
	mappings := map[string]string{}
	for _, line := range strings.FieldsFunc(spec, func(r rune) bool { return r == '\n' || r == ';' }) {
		parts := strings.Split(line, "->")
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
			return nil, fmt.Errorf("invalid mapping %q; expected source -> target", strings.TrimSpace(line))
		}
		mappings[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	}
	if len(mappings) == 0 {
		return nil, fmt.Errorf("mapping is empty")
	}
	return mappings, nil
}

var sampleFilterPattern = regexp.MustCompile(`^\s*([A-Za-z0-9_.-]+)\s*(==|!=)\s*['"]?([^'"]+)['"]?\s*$`)

func filterSampleRows(rows []Row, expression string) ([]Row, error) {
	match := sampleFilterPattern.FindStringSubmatch(expression)
	if len(match) != 4 {
		return nil, fmt.Errorf("unsupported sample filter %q; use field == value or field != value", expression)
	}
	out := make([]Row, 0, len(rows))
	for _, row := range rows {
		equal := fmt.Sprint(row[match[1]]) == match[3]
		if (match[2] == "==" && equal) || (match[2] == "!=" && !equal) {
			out = append(out, row)
		}
	}
	return out, nil
}

var sampleMeasurePattern = regexp.MustCompile(`(?i)^\s*(count\(\*\)|sum\(([A-Za-z0-9_.-]+)\))\s+as\s+([A-Za-z0-9_.-]+)\s*$`)

func aggregateSampleRows(rows []Row, groupSpec, measureSpec string) ([]Row, error) {
	groups := splitCSVConfig(groupSpec)
	measure := sampleMeasurePattern.FindStringSubmatch(measureSpec)
	if len(groups) == 0 || len(measure) != 4 {
		return nil, fmt.Errorf("sample aggregate requires group_by and count(*) as x or sum(field) as x")
	}
	type bucket struct {
		row   Row
		count int
		sum   float64
	}
	buckets := map[string]*bucket{}
	order := []string{}
	for _, row := range rows {
		keyParts := make([]string, len(groups))
		groupRow := Row{}
		for i, field := range groups {
			keyParts[i] = fmt.Sprint(row[field])
			groupRow[field] = row[field]
		}
		key := strings.Join(keyParts, "\x1f")
		b := buckets[key]
		if b == nil {
			b = &bucket{row: groupRow}
			buckets[key] = b
			order = append(order, key)
		}
		b.count++
		if measure[2] != "" {
			value, _ := strconv.ParseFloat(fmt.Sprint(row[measure[2]]), 64)
			b.sum += value
		}
	}
	out := make([]Row, 0, len(order))
	for _, key := range order {
		b := buckets[key]
		if measure[2] == "" {
			b.row[measure[3]] = b.count
		} else {
			b.row[measure[3]] = b.sum
		}
		out = append(out, b.row)
	}
	return out, nil
}

func joinSampleRows(batches [][]Row, leftKey, rightKey, joinType string) ([]Row, error) {
	if len(batches) == 0 {
		return nil, fmt.Errorf("join has no input batches")
	}
	if leftKey == "" || rightKey == "" {
		return nil, fmt.Errorf("join keys are required")
	}
	current := cloneRows(batches[0])
	for _, right := range batches[1:] {
		index := map[string][]Row{}
		for _, row := range right {
			key := fmt.Sprint(row[rightKey])
			index[key] = append(index[key], row)
		}
		merged := make([]Row, 0, len(current))
		for _, left := range current {
			matches := index[fmt.Sprint(left[leftKey])]
			if len(matches) == 0 {
				if joinType != "inner" {
					merged = append(merged, left)
				}
				continue
			}
			for _, rightRow := range matches {
				row := cloneRows([]Row{left})[0]
				for key, value := range rightRow {
					if _, exists := row[key]; !exists {
						row[key] = value
					}
				}
				merged = append(merged, row)
			}
		}
		current = merged
	}
	return current, nil
}

func dedupSampleRows(rows []Row, keySpec, keep string) ([]Row, error) {
	keys := splitCSVConfig(keySpec)
	if len(keys) == 0 {
		return nil, fmt.Errorf("dedup keys are required")
	}
	if keep != "last" {
		keep = "first"
	}
	byKey := map[string]Row{}
	order := []string{}
	for _, row := range rows {
		parts := make([]string, len(keys))
		for i, key := range keys {
			parts[i] = fmt.Sprint(row[key])
		}
		identity := strings.Join(parts, "\x1f")
		if _, exists := byKey[identity]; !exists {
			order = append(order, identity)
			byKey[identity] = row
		} else if keep == "last" {
			byKey[identity] = row
		}
	}
	out := make([]Row, 0, len(order))
	for _, key := range order {
		out = append(out, byKey[key])
	}
	return out, nil
}

func mapEntityCandidates(rows []Row, target OntologyTarget, config map[string]any, model *schema.OntologyModel) []Row {
	spec := configString(config, "field_map")
	mappings, err := parseArrowMappings(spec)
	if err != nil {
		return []Row{{"_sample_issue": err.Error()}}
	}
	binding := schema.SourceMappingDef{FieldMap: mappings, Descriptor: map[string]string{}}
	for _, k := range []string{"array_property", "array_order_by"} {
		if config[k] != nil {
			binding.Descriptor[k] = configString(config, k)
		}
	}
	if binding.GroupsRows() {
		batch := make([]map[string]any, len(rows))
		for i, r := range rows {
			if r["_sample_issue"] != nil || r["_chunk_id"] != nil || fmt.Sprint(r["_source_path"]) != fmt.Sprint(rows[0]["_source_path"]) {
				return []Row{{"_sample_issue": "array grouping requires valid rows from one structured source"}}
			}
			batch[i] = r
		}
		groups, e := model.AssembleSourceGroups(strings.TrimPrefix(target.Ref, "entity://"), binding, batch)
		if e != nil {
			return []Row{{"_sample_issue": e.Error()}}
		}
		out := make([]Row, 0, len(groups))
		for _, g := range groups {
			candidate := copySampleMetadata(rows[g.Rows[0]])
			lines := make([]string, len(g.Rows))
			for j, index := range g.Rows {
				line := rows[index]["_source_row"]
				if line == nil && candidate["_source_path"] != nil {
					return []Row{{"_sample_issue": "missing source row for array element"}}
				}
				lines[j] = fmt.Sprint(line)
			}
			if candidate["_source_path"] != nil {
				candidate["_source_row"] = strings.Join(lines, ",")
			}
			candidate["_candidate_kind"] = "entity"
			candidate["_target_ref"] = target.Ref
			maps.Copy(candidate, g.Props)
			out = append(out, candidate)
		}
		return out
	}
	out := make([]Row, 0, len(rows))
	for _, row := range rows {
		candidate := copySampleMetadata(row)
		candidate["_candidate_kind"] = "entity"
		candidate["_target_ref"] = target.Ref
		if model != nil {
			entity := strings.TrimPrefix(target.Ref, "entity://")
			if _, ok := model.EntityTypes[entity]; ok {
				props, e := model.AssembleSourceRow(entity, schema.SourceMappingDef{FieldMap: mappings}, row)
				if e != nil {
					candidate["_sample_issue"] = e.Error()
				} else {
					maps.Copy(candidate, props)
				}
				out = append(out, candidate)
				continue
			}
		}
		for source, property := range mappings {
			if value, ok := row[source]; ok {
				candidate[property] = value
			}
		}
		out = append(out, candidate)
	}
	return out
}

func mapRelationCandidates(rows []Row, target OntologyTarget, sourceField, targetField string) []Row {
	out := make([]Row, 0, len(rows))
	for _, row := range rows {
		candidate := copySampleMetadata(row)
		candidate["_candidate_kind"] = "relation"
		candidate["_target_ref"] = target.Ref
		candidate["_source_identity"] = row[sourceField]
		candidate["_target_identity"] = row[targetField]
		candidate["_from_entity_id"] = row[sourceField]
		candidate["_to_entity_id"] = row[targetField]
		if sourceField == "" || targetField == "" || row[sourceField] == nil || row[targetField] == nil {
			candidate["_sample_issue"] = "relation endpoint identity missing"
		}
		out = append(out, candidate)
	}
	return out
}

func gateSampleCandidates(rows []Row) ([]Row, []Row) {
	accepted, issues := make([]Row, 0, len(rows)), make([]Row, 0)
	for _, row := range rows {
		if issue := strings.TrimSpace(fmt.Sprint(row["_sample_issue"])); issue != "" && issue != "<nil>" {
			problem := cloneRows([]Row{row})[0]
			problem["_quality_issue"] = issue
			issues = append(issues, problem)
			continue
		}
		if row["_candidate_kind"] == nil || strings.TrimSpace(fmt.Sprint(row["_target_ref"])) == "" {
			problem := cloneRows([]Row{row})[0]
			problem["_quality_issue"] = "candidate target missing"
			issues = append(issues, problem)
			continue
		}
		accepted = append(accepted, row)
	}
	return accepted, issues
}

func copySampleMetadata(row Row) Row {
	out := Row{}
	for key, value := range row {
		if strings.HasPrefix(key, "_") {
			out[key] = value
		}
	}
	return out
}

func splitCSVConfig(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Package modelcheck 给本体模型做"结构完善性体检"。
//
// 与 loader.validate / checkCrossRefs（首错即止、用于装包门禁）不同，本包是
// **草案体检**：非致命、聚合全部 issue，给建模平台一次性回所有结构缺口。
// 纯函数，只 import schema + yaml，不碰 DB、不起 HTTP。
package modelcheck

import (
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

// Severity 体检结论的严重度。
type Severity string

const (
	// SeverityError 结构性断裂：会让引擎/投影无法解析，必须修。
	SeverityError Severity = "error"
	// SeverityWarning 完善性缺口：能跑但来历未接全，建议补。
	SeverityWarning Severity = "warning"
)

// Issue 单条体检发现。
type Issue struct {
	Severity Severity `json:"severity"`
	Code     string   `json:"code"`
	Location string   `json:"location"`
	Message  string   `json:"message"`
}

// ModelValidationReport 体检报告 — 聚合全部 issue，不在首错处中断。
type ModelValidationReport struct {
	OK       bool    `json:"ok"`
	Errors   int     `json:"errors"`
	Warnings int     `json:"warnings"`
	Issues   []Issue `json:"issues"`
}

func (r *ModelValidationReport) add(sev Severity, code, location, format string, args ...any) {
	r.Issues = append(r.Issues, Issue{
		Severity: sev,
		Code:     code,
		Location: location,
		Message:  fmt.Sprintf(format, args...),
	})
	switch sev {
	case SeverityError:
		r.Errors++
	case SeverityWarning:
		r.Warnings++
	}
}

// ValidateBytes 解析 YAML/JSON 草案后体检。
// 解析失败返回 error（调用方应回 400）；解析成功则永远返回非 nil report。
func ValidateBytes(data []byte) (*ModelValidationReport, error) {
	var m schema.OntologyModel
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse model draft: %w", err)
	}
	return ValidateModel(&m), nil
}

// ValidateModel 对已解析的模型做结构完善性体检。永远返回非 nil report。
func ValidateModel(m *schema.OntologyModel) *ModelValidationReport {
	report := &ModelValidationReport{}
	if m == nil {
		report.add(SeverityError, "model.nil", "model", "model is nil")
		return report
	}

	checkModelHeader(m, report)
	checkGovernanceAndEvidenceNodes(m, report)
	checkOperationalNamespace(m, report)
	checkStructTypes(m, report)
	checkInterfaces(m, report)
	checkStorageBindings(m, report)
	logicIDs := checkLogic(m, report)
	functionIDs := checkFunctionIDs(m, report)
	checkLogicGovernance(m, report)
	checkPolicyPacks(m, logicIDs, report)
	materialCodes, slotIDs := checkMaterialCatalogAndSlotProfiles(m, logicIDs, report)
	allMappingKeys := collectAllMappingKeys(m)
	checkRelations(m, materialCodes, allMappingKeys, report)
	checkActions(m, report)
	if _, err := LogSources(m); err != nil {
		report.add(SeverityError, "log_object.invalid", "log_object_types", "%v", err)
	}
	checkEntities(m, logicIDs, functionIDs, materialCodes, slotIDs, report)
	checkCapabilities(m, report)
	checkSolutionAssets(m, report)
	checkBlueprints(m, report)

	report.OK = report.Errors == 0
	return report
}

package engine

import (
	"regexp"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type TaskElement struct {
	EntityType string
	Field      string
	FieldType  string
	FieldDesc  string
	Source     string
	Schedule   string
}

type ElementCheckResult struct {
	Elements TaskElement
	Missing  []string
	Complete bool
}

var typeInferMap = map[string]string{
	"数量": "integer", "数": "integer", "个数": "integer", "次数": "integer",
	"价格": "number", "金额": "number", "费用": "number",
	"日期": "date", "时间": "date",
	"名称": "string", "描述": "string", "原因": "string",
}

var scheduleKeywords = map[string]string{
	"每日": "@daily", "每天": "@daily",
	"每周": "@weekly", "每周一": "0 0 * * 1",
	"每月":   "@monthly",
	"事件驱动": "event", "实时": "event",
	"一次性": "once", "回填": "once",
}

var fieldPattern = regexp.MustCompile(`(?:增加|新增|添加|扩充)\s*(\w+)\.(\w+)\s*字段`)
var fieldAltPattern = regexp.MustCompile(`(?:增加|新增|添加|扩充)([a-zA-Z_]\w*)\s*字段`)

func ExtractElements(query string, model *schema.OntologyModel) *ElementCheckResult {
	result := &ElementCheckResult{}

	// 提取实体类型：匹配已知实体
	for name := range model.EntityTypes {
		if strings.Contains(query, name) {
			result.Elements.EntityType = name
			break
		}
	}

	// 提取字段名：EntityType.field 或 "增加xxx字段"
	if m := fieldPattern.FindStringSubmatch(query); m != nil {
		if result.Elements.EntityType == "" {
			result.Elements.EntityType = m[1]
		}
		result.Elements.Field = m[2]
	} else if m := fieldAltPattern.FindStringSubmatch(query); m != nil {
		result.Elements.Field = m[1]
	}

	// 推断字段类型
	for kw, t := range typeInferMap {
		if strings.Contains(query, kw) {
			result.Elements.FieldType = t
			break
		}
	}

	// 提取字段描述：逗号/句号后的短语，或"用于/追踪"后的内容
	if idx := strings.Index(query, "追踪"); idx >= 0 {
		result.Elements.FieldDesc = strings.TrimSpace(query[idx+len("追踪"):])
	} else if idx := strings.Index(query, "用于"); idx >= 0 {
		result.Elements.FieldDesc = strings.TrimSpace(query[idx+len("用于"):])
	}
	// 截断到逗号/句号
	for _, sep := range []string{"，", ",", "。", ".", "；", "来源"} {
		if i := strings.Index(result.Elements.FieldDesc, sep); i > 0 {
			result.Elements.FieldDesc = result.Elements.FieldDesc[:i]
		}
	}

	// 提取数据来源
	if idx := strings.Index(query, "来源"); idx >= 0 {
		after := strings.TrimLeft(query[idx+len("来源"):], "是为：: ")
		for _, sep := range []string{"，", ",", "。", "；"} {
			if i := strings.Index(after, sep); i > 0 {
				after = after[:i]
			}
		}
		result.Elements.Source = strings.TrimSpace(after)
	}

	// 提取触发周期
	for kw, cron := range scheduleKeywords {
		if strings.Contains(query, kw) {
			result.Elements.Schedule = cron
			break
		}
	}

	// 完整性检查
	if result.Elements.EntityType == "" {
		result.Missing = append(result.Missing, "实体类型")
	}
	if result.Elements.Field == "" {
		result.Missing = append(result.Missing, "字段名")
	}
	if result.Elements.FieldType == "" {
		result.Missing = append(result.Missing, "字段类型")
	}
	if result.Elements.FieldDesc == "" {
		result.Missing = append(result.Missing, "字段描述")
	}
	if result.Elements.Source == "" {
		result.Missing = append(result.Missing, "数据来源")
	}
	if result.Elements.Schedule == "" {
		result.Missing = append(result.Missing, "触发周期")
	}

	result.Complete = len(result.Missing) == 0
	return result
}

// MergeElements 将补充输入合并到已有要素中
func MergeElements(existing *ElementCheckResult, supplement string, model *schema.OntologyModel) *ElementCheckResult {
	supplementResult := ExtractElements(supplement, model)

	if existing.Elements.EntityType == "" && supplementResult.Elements.EntityType != "" {
		existing.Elements.EntityType = supplementResult.Elements.EntityType
	}
	if existing.Elements.Field == "" && supplementResult.Elements.Field != "" {
		existing.Elements.Field = supplementResult.Elements.Field
	}
	if existing.Elements.FieldType == "" && supplementResult.Elements.FieldType != "" {
		existing.Elements.FieldType = supplementResult.Elements.FieldType
	}
	if existing.Elements.FieldDesc == "" && supplementResult.Elements.FieldDesc != "" {
		existing.Elements.FieldDesc = supplementResult.Elements.FieldDesc
	}
	if existing.Elements.Source == "" && supplementResult.Elements.Source != "" {
		existing.Elements.Source = supplementResult.Elements.Source
	}
	if existing.Elements.Schedule == "" && supplementResult.Elements.Schedule != "" {
		existing.Elements.Schedule = supplementResult.Elements.Schedule
	}

	// 重新检查
	existing.Missing = nil
	if existing.Elements.EntityType == "" {
		existing.Missing = append(existing.Missing, "实体类型")
	}
	if existing.Elements.Field == "" {
		existing.Missing = append(existing.Missing, "字段名")
	}
	if existing.Elements.FieldType == "" {
		existing.Missing = append(existing.Missing, "字段类型")
	}
	if existing.Elements.FieldDesc == "" {
		existing.Missing = append(existing.Missing, "字段描述")
	}
	if existing.Elements.Source == "" {
		existing.Missing = append(existing.Missing, "数据来源")
	}
	if existing.Elements.Schedule == "" {
		existing.Missing = append(existing.Missing, "触发周期")
	}
	existing.Complete = len(existing.Missing) == 0
	return existing
}

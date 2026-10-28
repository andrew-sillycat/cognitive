package datasupply

import (
	"context"
	platformerrors "dintal.io/harvest/platform/errors"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"
)

// --- E-13 / E-14: 从文件分析 + 确认注册 ---

// AnalyzeFileResult E-13 分析结果。
type AnalyzeFileResult struct {
	FileName               string          `json:"file_name"`
	SuggestedName          string          `json:"suggested_name"`
	SuggestedCategory      string          `json:"suggested_category"`
	SuggestedType          string          `json:"suggested_type"`
	RowCount               int             `json:"row_count"`
	Fields                 []AnalyzedField `json:"fields"`
	AISummary              string          `json:"ai_summary"`
	SuggestedIdentityField string          `json:"suggested_identity_field"`
	// Rows is a bounded design-time sample; it is never the full source file.
	Rows []map[string]string `json:"rows,omitempty"`
}

// AnalyzedField 分析出的单个字段。
type AnalyzedField struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Sample   string `json:"sample"`
	Nullable bool   `json:"nullable"`
}

// ImportConfirmRequest E-14 确认请求。
type ImportConfirmRequest struct {
	FileName      string               `json:"file_name"`
	Name          string               `json:"name"`
	Category      string               `json:"category"`
	Type          string               `json:"type"`
	Level         string               `json:"level"`
	Fields        []ImportConfirmField `json:"fields"`
	IdentityField string               `json:"identity_field"`
}

// ImportConfirmField 用户确认的字段定义。
type ImportConfirmField struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
}

// ImportConfirmResponse E-14 确认响应。
type ImportConfirmResponse struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	FieldCount int    `json:"field_count"`
	Message    string `json:"message"`
}

// AnalyzeFile E-13: 分析上传的文件，推断 schema。
func (s *DataSupplyService) AnalyzeFile(ctx context.Context, filename string, content io.Reader, suggestedName string) (*AnalyzeFileResult, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	data, err := io.ReadAll(content)
	if err != nil {
		return nil, &ImportFormatError{Message: "读取文件失败"}
	}
	if len(data) == 0 {
		return nil, &ImportFormatError{Message: "无法识别文件格式或内容为空"}
	}

	var result *AnalyzeFileResult

	switch ext {
	case ".csv":
		result, err = analyzeCSV(filename, data)
	case ".json":
		result, err = analyzeJSON(filename, data)
	case ".xlsx", ".xls":
		// Phase 1: Excel 暂不支持解析内容，返回基本信息
		result = &AnalyzeFileResult{
			FileName:          filename,
			SuggestedName:     nameFromFilename(filename),
			SuggestedCategory: "file",
			SuggestedType:     "Excel",
			RowCount:          0,
			Fields:            []AnalyzedField{},
			AISummary:         "Excel 文件已接收，需要进一步解析。",
		}
	default:
		return nil, &ImportFormatError{Message: "无法识别文件格式或内容为空"}
	}

	if err != nil {
		return nil, err
	}

	// 用户指定名称优先
	if suggestedName != "" {
		result.SuggestedName = suggestedName
	}

	return result, nil
}

// ImportConfirm E-14: 用户确认后注册数据源。
func (s *DataSupplyService) ImportConfirm(ctx context.Context, req ImportConfirmRequest) (*ImportConfirmResponse, error) {
	if req.Name == "" {
		return nil, &platformerrors.ValidationError{Field: "name", Message: "数据源名称不能为空"}
	}

	// 构建 DataSourceObject 的 fields
	fields := make([]DataSourceObjField, 0, len(req.Fields))
	for _, f := range req.Fields {
		fields = append(fields, DataSourceObjField{
			Name:     f.Name,
			Type:     f.Type,
			MappedTo: nil,
		})
	}

	// 通过 Register 创建
	category := defaultStr2(req.Category, "file")
	fileType := defaultStr2(req.Type, "CSV")
	level := defaultStr2(req.Level, "read")

	id := generateID("ds")
	rec := &DataSourceRecord{
		ID:       id,
		Name:     req.Name,
		Category: category,
		Type:     fileType,
		Level:    level,
		Status:   "pending",
		Connection: map[string]any{
			"file_name":      req.FileName,
			"identity_field": req.IdentityField,
		},
		Objects: []DataSourceObject{
			{
				Name:   req.FileName,
				Fields: fields,
			},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.store.Create(ctx, rec); err != nil {
		return nil, fmt.Errorf("data_supply: create: %w", err)
	}

	return &ImportConfirmResponse{
		ID:         id,
		Name:       req.Name,
		Status:     "pending",
		FieldCount: len(fields),
		Message:    fmt.Sprintf("数据源已注册，%d 个字段已识别", len(fields)),
	}, nil
}

// --- CSV 分析 ---

func analyzeCSV(filename string, data []byte) (*AnalyzeFileResult, error) {
	reader := csv.NewReader(strings.NewReader(string(data)))
	reader.TrimLeadingSpace = true
	reader.LazyQuotes = true

	records, err := reader.ReadAll()
	if err != nil || len(records) < 1 {
		return nil, &ImportFormatError{Message: "无法识别文件格式或内容为空"}
	}

	header := records[0]
	dataRows := records[1:]

	fields := make([]AnalyzedField, 0, len(header))
	sampleRows := make([]map[string]string, 0, 100)
	for rowIndex, row := range dataRows {
		if rowIndex >= 100 {
			break
		}
		item := make(map[string]string, len(header))
		for i, col := range header {
			name := strings.TrimSpace(col)
			if name == "" {
				name = fmt.Sprintf("column_%d", i+1)
			}
			if i < len(row) {
				item[name] = strings.TrimSpace(row[i])
			}
		}
		sampleRows = append(sampleRows, item)
	}
	var identityField string

	for i, col := range header {
		col = strings.TrimSpace(col)
		if col == "" {
			col = fmt.Sprintf("column_%d", i+1)
		}

		f := AnalyzedField{
			Name:     col,
			Type:     "string",
			Nullable: false,
		}

		// 取样例值
		if len(dataRows) > 0 && i < len(dataRows[0]) {
			f.Sample = strings.TrimSpace(dataRows[0][i])
		}

		// 推断类型
		f.Type = inferFieldType(dataRows, i)

		// 推断 nullable
		for _, row := range dataRows {
			if i < len(row) && strings.TrimSpace(row[i]) == "" {
				f.Nullable = true
				break
			}
		}

		// 推断主键（第一个含 id/guid/key 的字段）
		if identityField == "" {
			lower := strings.ToLower(col)
			if strings.Contains(lower, "id") || strings.Contains(lower, "guid") || strings.Contains(lower, "key") || strings.Contains(lower, "编号") || strings.Contains(lower, "编码") {
				identityField = col
			}
		}

		fields = append(fields, f)
	}

	name := nameFromFilename(filename)
	rowCount := len(dataRows)

	summary := fmt.Sprintf("%s，包含 %d 个字段，%d 行记录。", name, len(fields), rowCount)
	if identityField != "" {
		summary += fmt.Sprintf("主键推断为 %s。", identityField)
	}

	return &AnalyzeFileResult{
		FileName:               filename,
		SuggestedName:          name,
		SuggestedCategory:      "file",
		SuggestedType:          "CSV",
		RowCount:               rowCount,
		Fields:                 fields,
		AISummary:              summary,
		SuggestedIdentityField: identityField,
		Rows:                   sampleRows,
	}, nil
}

// --- JSON 分析 ---

func analyzeJSON(filename string, data []byte) (*AnalyzeFileResult, error) {
	// 尝试解析为数组
	var arr []map[string]any
	if err := json.Unmarshal(data, &arr); err != nil {
		// 尝试单对象
		var obj map[string]any
		if err2 := json.Unmarshal(data, &obj); err2 != nil {
			return nil, &ImportFormatError{Message: "无法识别文件格式或内容为空"}
		}
		arr = []map[string]any{obj}
	}

	if len(arr) == 0 {
		return nil, &ImportFormatError{Message: "无法识别文件格式或内容为空"}
	}

	// 收集所有字段
	fieldMap := make(map[string]*AnalyzedField)
	var fieldOrder []string

	for _, obj := range arr {
		for key, val := range obj {
			if _, exists := fieldMap[key]; !exists {
				f := &AnalyzedField{
					Name:     key,
					Type:     inferJSONType(val),
					Sample:   fmt.Sprintf("%v", val),
					Nullable: false,
				}
				if len(f.Sample) > 50 {
					f.Sample = f.Sample[:50] + "..."
				}
				fieldMap[key] = f
				fieldOrder = append(fieldOrder, key)
			}
		}
	}

	// 检查 nullable
	for _, obj := range arr {
		for _, key := range fieldOrder {
			if _, exists := obj[key]; !exists {
				fieldMap[key].Nullable = true
			} else if obj[key] == nil {
				fieldMap[key].Nullable = true
			}
		}
	}

	fields := make([]AnalyzedField, 0, len(fieldOrder))
	sampleRows := make([]map[string]string, 0, 100)
	for index, obj := range arr {
		if index >= 100 {
			break
		}
		row := make(map[string]string, len(obj))
		for key, value := range obj {
			if value == nil {
				row[key] = ""
			} else {
				row[key] = fmt.Sprint(value)
			}
		}
		sampleRows = append(sampleRows, row)
	}
	var identityField string
	for _, key := range fieldOrder {
		fields = append(fields, *fieldMap[key])
		if identityField == "" {
			lower := strings.ToLower(key)
			if strings.Contains(lower, "id") || strings.Contains(lower, "guid") || strings.Contains(lower, "key") || strings.Contains(lower, "编号") || strings.Contains(lower, "编码") {
				identityField = key
			}
		}
	}

	name := nameFromFilename(filename)
	rowCount := len(arr)

	summary := fmt.Sprintf("%s，包含 %d 个字段，%d 条记录。", name, len(fields), rowCount)
	if identityField != "" {
		summary += fmt.Sprintf("主键推断为 %s。", identityField)
	}

	return &AnalyzeFileResult{
		FileName:               filename,
		SuggestedName:          name,
		SuggestedCategory:      "file",
		SuggestedType:          "JSON",
		RowCount:               rowCount,
		Fields:                 fields,
		AISummary:              summary,
		SuggestedIdentityField: identityField,
		Rows:                   sampleRows,
	}, nil
}

// --- 工具函数 ---

func inferFieldType(rows [][]string, colIdx int) string {
	if len(rows) == 0 {
		return "string"
	}

	isInt, isFloat, isDatetime, isBool := true, true, true, true
	samples := rows
	if len(samples) > 20 {
		samples = samples[:20]
	}

	for _, row := range samples {
		if colIdx >= len(row) {
			continue
		}
		val := strings.TrimSpace(row[colIdx])
		if val == "" {
			continue
		}

		// int check
		if isInt {
			for _, ch := range val {
				if ch < '0' || ch > '9' {
					if ch != '-' || val[0] != '-' {
						isInt = false
						break
					}
				}
			}
		}

		// float check
		if isFloat && !isInt {
			dotCount := 0
			for _, ch := range val {
				if ch == '.' {
					dotCount++
				} else if ch < '0' || ch > '9' {
					if ch != '-' || val[0] != '-' {
						isFloat = false
						break
					}
				}
			}
			if dotCount > 1 {
				isFloat = false
			}
		}

		// datetime check
		if isDatetime {
			if !looksLikeDatetime(val) {
				isDatetime = false
			}
		}

		// bool check
		if isBool {
			lower := strings.ToLower(val)
			if lower != "true" && lower != "false" && lower != "0" && lower != "1" && lower != "是" && lower != "否" {
				isBool = false
			}
		}
	}

	switch {
	case isInt:
		return "integer"
	case isFloat:
		return "decimal"
	case isDatetime:
		return "datetime"
	case isBool:
		return "boolean"
	default:
		// 检查是否 enum（unique 值少于总行数的 30%）
		if len(samples) > 5 {
			uniq := make(map[string]bool)
			for _, row := range samples {
				if colIdx < len(row) {
					uniq[strings.TrimSpace(row[colIdx])] = true
				}
			}
			if len(uniq) <= len(samples)*30/100 && len(uniq) <= 10 {
				return "enum"
			}
		}
		return "string"
	}
}

func inferJSONType(val any) string {
	switch v := val.(type) {
	case float64:
		if v == float64(int64(v)) {
			return "integer"
		}
		return "decimal"
	case bool:
		return "boolean"
	case nil:
		return "string"
	case string:
		if looksLikeDatetime(v) {
			return "datetime"
		}
		return "string"
	default:
		return "string"
	}
}

func looksLikeDatetime(s string) bool {
	if len(s) < 8 {
		return false
	}
	// 简单判断: 含 - 且数字开头，或含 T 且长度>= 10
	if len(s) >= 10 && (s[4] == '-' || s[4] == '/') {
		return true
	}
	if strings.Contains(s, "T") && len(s) >= 16 {
		return true
	}
	return false
}

func nameFromFilename(filename string) string {
	base := filepath.Base(filename)
	name := strings.TrimSuffix(base, filepath.Ext(base))
	// 替换下划线/连字符为空格
	name = strings.ReplaceAll(name, "_", " ")
	name = strings.ReplaceAll(name, "-", " ")
	return name
}

// ImportFormatError 文件格式解析错误（422）。
type ImportFormatError struct {
	Message string `json:"message"`
}

func (e *ImportFormatError) Error() string { return e.Message }

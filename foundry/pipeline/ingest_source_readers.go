package pipeline

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// 本文件承载管线生产 source-file 适配器与评审/样本投影共用的只读 helper。
// 以下函数与 foundry/factingestion（自 cognitive 迁出时分别拷贝）同源，改动需同步：
// 结构化 source 读取在本包，入图任务样本源在 factingestion 各自持有一份。

// readCSVSample 读取 CSV 源为 Row 列表（首行表头，_source_path/_source_row 回链）。
func readCSVSample(reader io.Reader, sourcePath string, limit int) ([]Row, error) {
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true
	headers, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("read csv header: %w", err)
	}
	seen := map[string]bool{}
	for i, header := range headers {
		headers[i] = strings.TrimSpace(header)
		if headers[i] == "" || seen[headers[i]] {
			return nil, fmt.Errorf("csv header is empty or duplicated at column %d", i+1)
		}
		seen[headers[i]] = true
	}
	rows := make([]Row, 0, limit)
	for len(rows) < limit {
		values, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read csv row %d: %w", len(rows)+2, err)
		}
		row := Row{"_source_path": sourcePath, "_source_row": len(rows) + 2}
		for i, header := range headers {
			row[header] = values[i]
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// readJSONLSample 读取 JSONL 源为 Row 列表。
func readJSONLSample(reader io.Reader, sourcePath string, limit int) ([]Row, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
	rows := make([]Row, 0, limit)
	line := 0
	for scanner.Scan() && len(rows) < limit {
		line++
		if strings.TrimSpace(scanner.Text()) == "" {
			continue
		}
		row := Row{}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return nil, fmt.Errorf("decode jsonl line %d: %w", line, err)
		}
		row["_source_path"] = sourcePath
		row["_source_row"] = line
		rows = append(rows, row)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return rows, nil
}

// pipelineConfigFloatValue 把 any 配置值折算为 float64（供候选置信度解析）。
func pipelineConfigFloatValue(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	default:
		return 0, false
	}
}

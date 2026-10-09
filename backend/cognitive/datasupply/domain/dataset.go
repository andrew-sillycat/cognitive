// Package domain 是数据供给上下文(Data Supply Context)的领域层。
//
// 依据 datasource-dataset-model-spec.md：DataSource(连接) 与 Dataset(数据集) 两个
// 聚合根职责分离。本文件先建 Dataset 聚合根——采集器与成图链的共同落点：
// 采集产 Dataset，成图链消费 Dataset。
//
// 范围注记：完整 DDD 重构(破坏性 migration 把 data_source_object→dataset)属
// spec §10 待 PLM 拍板项，本期不做。这里只建 Dataset 领域模型 + 不变量，
// 配 ports + 可换 store，让采集器有真实落点。物理迁移后续单独排期。
package domain

import (
	"errors"
	"strings"
)

// DatasetKind 数据集种类。表/端点/topic/文件/分区，全部是 dataset。
type DatasetKind string

const (
	KindTable     DatasetKind = "table"
	KindEndpoint  DatasetKind = "endpoint"
	KindTopic     DatasetKind = "topic"
	KindFile      DatasetKind = "file"      // 上传文件 / 单文件（采集器产这个）
	KindPartition DatasetKind = "partition" // 数据湖按时间分区批次
)

// DatasetStatus 数据集状态。
type DatasetStatus string

const (
	StatusParsing       DatasetStatus = "parsing"        // 解析中
	StatusParsed        DatasetStatus = "parsed"         // 已解析出 Schema（采集 profile 完成落此）
	StatusFailed        DatasetStatus = "failed"         // 解析失败，必带 ErrorReason
	StatusImported      DatasetStatus = "imported"       // records 已落本体
	StatusSourceDeleted DatasetStatus = "source_deleted" // 源端文件已删除，保留历史 profile（增量策略 G）
)

// Dataset 数据集聚合根。管"数据长什么样、从哪来"。
type Dataset struct {
	ID           string        `json:"id"`
	DataSourceID string        `json:"data_source_id"` // 不变量：恒非空（上传场景挂 ds_local_upload）
	Name         string        `json:"name"`
	Kind         DatasetKind   `json:"kind"`
	Schema       Schema        `json:"schema"` // 值对象：字段集合，随每次解析整体替换
	RowCount     int           `json:"row_count"`
	Status       DatasetStatus `json:"status"`
	Provenance   Provenance    `json:"provenance"` // 值对象：来源锚点
	// Rows is an optional bounded sample used by design-time evaluation. It is
	// never treated as the full production dataset.
	Rows []map[string]string `json:"rows,omitempty"`
	// Revision/Digest identify this immutable profile snapshot. A new source
	// profile creates a new Dataset record rather than mutating a published one.
	Revision string `json:"revision,omitempty"`
	Digest   string `json:"digest,omitempty"`
	// 增量策略 G：源端文件的 mtime/size，用于判"修改"（mtime 变 → 重 profile 覆盖）。
	SourceMtime string `json:"source_mtime,omitempty"`
	SourceSize  int64  `json:"source_size,omitempty"`
	// 用途路由 F：profile 后该文件往哪走（知识→成图链 / 数问 / RAG / 引用 / 存档）。
	// 一个文件可多标签；LLM 画像推导 + 硬规则覆盖。
	UsageTags []string `json:"usage_tags,omitempty"`
	CreatedAt string   `json:"created_at,omitempty"`
	UpdatedAt string   `json:"updated_at,omitempty"`
}

// 领域错误。
var (
	ErrDatasetSourceRequired = errors.New("dataset: DataSourceID 恒非空")
	ErrDatasetIDRequired     = errors.New("dataset: ID 必填")
	ErrFailedNeedsReason     = errors.New("dataset: Status=failed 必带 Schema.ErrorReason")
)

// NewDataset 构造并校验不变量。
func NewDataset(id, datasourceID, name string, kind DatasetKind) (*Dataset, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrDatasetIDRequired
	}
	if strings.TrimSpace(datasourceID) == "" {
		// 不变量：杜绝 null 父源污染全链路（spec §2.4）。
		return nil, ErrDatasetSourceRequired
	}
	return &Dataset{ID: id, DataSourceID: datasourceID, Name: name, Kind: kind, Status: StatusParsing}, nil
}

// MarkParsed 解析成功，整体替换 Schema。
func (d *Dataset) MarkParsed(schema Schema, rowCount int) {
	d.Schema = schema
	d.RowCount = rowCount
	d.Status = StatusParsed
}

// MarkSourceDeleted 源端文件已删除（增量策略 G）：标记删除态，保留历史 profile，不物理删。
func (d *Dataset) MarkSourceDeleted() {
	d.Status = StatusSourceDeleted
}

// NeedsReprofile 报告源端 mtime 是否变化（增量策略 G：修改文件重新 profile）。
func (d *Dataset) NeedsReprofile(currentMtime string) bool {
	return d.SourceMtime != "" && currentMtime != "" && d.SourceMtime != currentMtime
}

// MarkFailed 解析失败。不变量：必带原因，不静默丢失。
func (d *Dataset) MarkFailed(reason string) error {
	if strings.TrimSpace(reason) == "" {
		return ErrFailedNeedsReason
	}
	d.Schema = Schema{ErrorReason: reason}
	d.Status = StatusFailed
	return nil
}

// Validate 校验聚合不变量（持久化前调用）。
func (d *Dataset) Validate() error {
	if strings.TrimSpace(d.ID) == "" {
		return ErrDatasetIDRequired
	}
	if strings.TrimSpace(d.DataSourceID) == "" {
		return ErrDatasetSourceRequired
	}
	if d.Status == StatusFailed && strings.TrimSpace(d.Schema.ErrorReason) == "" {
		return ErrFailedNeedsReason
	}
	return nil
}

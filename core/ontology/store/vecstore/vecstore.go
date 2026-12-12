// Package vecstore 本体语义向量持久化缓存。
//
// 设计:向量用 gob 编码存 BLOB,不用 sqlite_vec 扩展(CLAUDE.md 禁止 CGo,
// sqlite_vec 官方是 C 扩展,纯 Go 绑定拉取受阻)。量小(本体 schema ~230 条),
// KNN 查询在 Go 内存算余弦(<1ms),无需 ANN 索引。
//
// 核心收益:启动时按 model_version 命中缓存则跳过远程 embedding 调用;
// 本体 reload 时同步刷新(rebuildSemanticVectors 调 PutVectors)。
package vecstore

import (
	"bytes"
	"context"
	"encoding/gob"
	"fmt"
)

// VecKind 向量种类。
type VecKind string

const (
	VecKindEntity   VecKind = "entity"
	VecKindProperty VecKind = "property"
	VecKindRelation VecKind = "relation"
)

// VecItem 单条向量条目。
type VecItem struct {
	Kind VecKind
	Key  string // entity 名 / property 名(entity.prop) / relation type
	Text string // 拼接的源文本(name+alias+description),调试/重算用
	Vec  []float64
}

// Store 向量缓存存储接口。由 sqlite/mysql 各自实现。
type Store interface {
	// LoadByModel 按 model_version 拉全量向量。空切片=未命中。
	LoadByModel(ctx context.Context, modelVersion string) ([]VecItem, error)
	// PutVectors 批量写向量(先删同版本再写,保证幂等)。
	PutVectors(ctx context.Context, modelVersion string, items []VecItem) error
	// DeleteByModel 删某版本全量向量(model_pack 升级后清旧)。
	DeleteByModel(ctx context.Context, modelVersion string) error
}

// encodeVec gob 编码 []float64 为 BLOB。
func encodeVec(v []float64) ([]byte, error) {
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(v); err != nil {
		return nil, fmt.Errorf("vecstore: encode vec: %w", err)
	}
	return buf.Bytes(), nil
}

// decodeVec gob 解码 BLOB 为 []float64。
func decodeVec(b []byte) ([]float64, error) {
	if len(b) == 0 {
		return nil, nil
	}
	var v []float64
	if err := gob.NewDecoder(bytes.NewReader(b)).Decode(&v); err != nil {
		return nil, fmt.Errorf("vecstore: decode vec: %w", err)
	}
	return v, nil
}

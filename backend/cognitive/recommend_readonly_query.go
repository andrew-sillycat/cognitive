package cognitive

import (
	"context"
	"fmt"

	"dintal.io/harvest/cognitive/recommend"
	"dintal.io/ontology/oag"
)

// oagReadOnlyQuery 把 OAGClient 适配成 recommend.ReadOnlyQuery（L2 数据画像探针的只读数据访问）。
//
// 只暴露 SampleColumn —— 探针结构上拿不到任何写原语（守 recommend 只读边界）。
// OAG 无聚合原语，故走 object_search 取样本，由探针做采样估计。
type oagReadOnlyQuery struct {
	oag      OAGClient
	tenantID string
}

// NewOAGReadOnlyQuery 构造只读查询适配器；oag 为 nil 时返回 nil（L2 优雅降级）。
func NewOAGReadOnlyQuery(oagClient OAGClient, tenantID string) recommend.ReadOnlyQuery {
	if oagClient == nil {
		return nil
	}
	return &oagReadOnlyQuery{oag: oagClient, tenantID: tenantID}
}

// SampleColumn 用 object_search 取某实体的样本对象，抽出指定属性的值。
func (q *oagReadOnlyQuery) SampleColumn(ctx context.Context, entityType, property string, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 100
	}
	result, err := q.oag.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType:   oag.QueryObjectSearch,
		Target:      oag.Target{EntityTypes: []string{entityType}},
		Constraints: newAgentDefaultConstraints(q.tenantID, limit),
	})
	if err != nil {
		return nil, fmt.Errorf("sample column %s.%s: %w", entityType, property, err)
	}
	out := make([]string, 0, len(result.Objects))
	for _, obj := range result.Objects {
		if v, ok := obj.PrimaryProps[property]; ok {
			out = append(out, fmt.Sprintf("%v", v))
		}
	}
	return out, nil
}

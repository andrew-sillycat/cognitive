package transport

import (
	"net/http"
	"strconv"
)

// 列表分页约定:query 参数 offset/limit。
// limit 默认 10,clamp 到 [1, 200];offset < 0 归零。
// 数据来自内存本体快照,统一在 handler 层内存切片;total 始终为过滤后全量条数。

const (
	defaultPageLimit = 10
	maxPageLimit     = 200
)

type pageParams struct {
	Offset int
	Limit  int
}

func parsePage(r *http.Request) pageParams {
	q := r.URL.Query()
	limit := defaultPageLimit
	if raw := q.Get("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			limit = v
		}
	}
	if limit < 1 {
		limit = defaultPageLimit
	}
	if limit > maxPageLimit {
		limit = maxPageLimit
	}

	offset := 0
	if raw := q.Get("offset"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			offset = v
		}
	}
	return pageParams{Offset: offset, Limit: limit}
}

// slicePage 按 offset/limit 对切片做内存分页,越界返回空切片(非 nil)。
func slicePage[T any](items []T, p pageParams) []T {
	total := len(items)
	if p.Offset >= total {
		return []T{}
	}
	end := p.Offset + p.Limit
	if end > total {
		end = total
	}
	return items[p.Offset:end]
}

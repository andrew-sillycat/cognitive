package cognitive

// 分页工具 —— 认知中心列表接口统一遵循 `30-interface/pagination.md`：
//   响应 = { data: [...], pagination: { page, page_size, total, total_pages, has_next, has_prev } }
//   page_size 只允许 10 / 20 / 50，默认 20。
//
// 仓库此前无统一分页 helper，列表接口各自拼装。这里收敛成泛型工具，避免重复。

// PageParams 解析后的分页/排序参数。SortBy/SortOrder 由各接口自行解释（本工具只做切片）。
type PageParams struct {
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}

// allowedPageSizes 是契约允许的每页条数枚举（pagination.md §核心原则 4）。
var allowedPageSizes = map[int]bool{10: true, 20: true, 50: true}

// NormalizePageParams 把原始参数规整到合法区间：page<1 回落 1；page_size 非枚举回落 20。
func NormalizePageParams(p PageParams) PageParams {
	if p.Page < 1 {
		p.Page = 1
	}
	if !allowedPageSizes[p.PageSize] {
		p.PageSize = 20
	}
	if p.SortOrder != "asc" && p.SortOrder != "desc" {
		p.SortOrder = "desc"
	}
	return p
}

// Pagination 是响应里的分页元信息块。
type Pagination struct {
	Page       int  `json:"page"`
	PageSize   int  `json:"page_size"`
	Total      int  `json:"total"`
	TotalPages int  `json:"total_pages"`
	HasNext    bool `json:"has_next"`
	HasPrev    bool `json:"has_prev"`
}

// Paginated 是统一的列表响应信封。data 永远是非 nil 切片（空页返回 []，不返回 null）。
type Paginated[T any] struct {
	Data       []T        `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// Paginate 按 params 对内存中的全量 items 做切片分页。
// 排序由调用方在传入前完成（本工具不假设字段，只切片）。
func Paginate[T any](items []T, params PageParams) Paginated[T] {
	params = NormalizePageParams(params)
	total := len(items)
	totalPages := 0
	if total > 0 {
		totalPages = (total + params.PageSize - 1) / params.PageSize
	}

	start := (params.Page - 1) * params.PageSize
	end := start + params.PageSize
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	page := make([]T, 0, end-start)
	page = append(page, items[start:end]...)

	return Paginated[T]{
		Data: page,
		Pagination: Pagination{
			Page:       params.Page,
			PageSize:   params.PageSize,
			Total:      total,
			TotalPages: totalPages,
			HasNext:    params.Page < totalPages,
			HasPrev:    params.Page > 1 && total > 0,
		},
	}
}

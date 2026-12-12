// Package pagination contains the shared list response contract.
package pagination

type PageParams struct {
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}

var allowedPageSizes = map[int]bool{10: true, 20: true, 50: true}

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

type Pagination struct {
	Page       int  `json:"page"`
	PageSize   int  `json:"page_size"`
	Total      int  `json:"total"`
	TotalPages int  `json:"total_pages"`
	HasNext    bool `json:"has_next"`
	HasPrev    bool `json:"has_prev"`
}

type Paginated[T any] struct {
	Data       []T        `json:"data"`
	Pagination Pagination `json:"pagination"`
}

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
			Page: params.Page, PageSize: params.PageSize, Total: total, TotalPages: totalPages,
			HasNext: params.Page < totalPages, HasPrev: params.Page > 1 && total > 0,
		},
	}
}

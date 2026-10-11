package cognitive

import "dintal.io/harvest/platform/pagination"

// Compatibility aliases. Pagination is a shared platform response contract.
type PageParams = pagination.PageParams
type Pagination = pagination.Pagination
type Paginated[T any] = pagination.Paginated[T]

func NormalizePageParams(p PageParams) PageParams { return pagination.NormalizePageParams(p) }

func Paginate[T any](items []T, params PageParams) Paginated[T] {
	return pagination.Paginate(items, params)
}

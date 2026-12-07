package biz

import (
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
)

type ListOption func(*ListOptions)

type ListOptions struct {
	Filter       filtering.Filter
	OrderBy      ordering.OrderBy
	BoolFilters  map[string]bool
	Int64Filters map[string]int64
	AccountIDs   []int64
	Page         int
	PageSize     int
	Offset       int
	Limit        int
}

func ListAccountIDs(ids []int64) ListOption {
	return func(o *ListOptions) {
		o.AccountIDs = ids
	}
}

func ListBoolFilter(key string, value bool) ListOption {
	return func(o *ListOptions) {
		if o.BoolFilters == nil {
			o.BoolFilters = make(map[string]bool)
		}
		o.BoolFilters[key] = value
	}
}

func ListInt64Filter(key string, value int64) ListOption {
	return func(o *ListOptions) {
		if o.Int64Filters == nil {
			o.Int64Filters = make(map[string]int64)
		}
		o.Int64Filters[key] = value
	}
}

func ListFilter(filter filtering.Filter) ListOption {
	return func(o *ListOptions) {
		o.Filter = filter
	}
}

func ListOrderBy(orderBy ordering.OrderBy) ListOption {
	return func(o *ListOptions) {
		o.OrderBy = orderBy
	}
}

func ListPage(page int32) ListOption {
	return func(o *ListOptions) {
		p := int(page)
		if p <= 0 {
			p = 1
		}
		o.Page = p
		if o.PageSize > 0 {
			o.Offset = (p - 1) * o.PageSize
		}
	}
}

func ListPageSize(pageSize int32) ListOption {
	return func(o *ListOptions) {
		ps := int(pageSize)
		if ps < 0 {
			ps = 20
		}
		o.PageSize = ps
		o.Limit = ps
		if ps > 0 && o.Page > 0 {
			o.Offset = (o.Page - 1) * ps
		}
	}
}

package biz

import (
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
)

type ListOption func(*ListOptions)

type ListOptions struct {
	Filter   filtering.Filter
	OrderBy  ordering.OrderBy
	Page     int
	PageSize int
	Offset   int
	Limit    int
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

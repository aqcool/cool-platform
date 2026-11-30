package biz

import (
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
)

type ListOption func(*ListOptions)

type ListOptions struct {
	Filter          filtering.Filter
	OrderBy         ordering.OrderBy
	Category        string
	IntegrationType string
	ProviderType    string
	Status          *int
	Keyword         string
	Offset          int
	Limit           int
	// Project specific fields
	Types []string
	Name  string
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

func ListFilterByCategory(category string) ListOption {
	return func(o *ListOptions) {
		o.Category = category
	}
}

func ListFilterByType(integrationType string) ListOption {
	return func(o *ListOptions) {
		o.IntegrationType = integrationType
	}
}

func ListFilterByProviderType(providerType string) ListOption {
	return func(o *ListOptions) {
		o.ProviderType = providerType
	}
}

func ListFilterByStatus(status int) ListOption {
	return func(o *ListOptions) {
		o.Status = &status
	}
}

func ListFilterByKeyword(keyword string) ListOption {
	return func(o *ListOptions) {
		o.Keyword = keyword
	}
}

func ListOffset(offset int) ListOption {
	return func(o *ListOptions) {
		o.Offset = offset
	}
}

func ListLimit(limit int) ListOption {
	return func(o *ListOptions) {
		o.Limit = limit
	}
}

func WithTypes(types []string) ListOption {
	return func(o *ListOptions) {
		o.Types = types
	}
}

func WithStatus(status int) ListOption {
	return func(o *ListOptions) {
		o.Status = &status
	}
}

func WithName(name string) ListOption {
	return func(o *ListOptions) {
		o.Name = name
	}
}

func WithOrderBy(orderBy string) ListOption {
	return func(o *ListOptions) {
		if orderBy != "" {
			o.OrderBy = ordering.OrderBy{}
		}
	}
}

func WithPage(page, pageSize int) ListOption {
	return func(o *ListOptions) {
		if page <= 0 {
			page = 1
		}
		if pageSize <= 0 {
			pageSize = 20
		}
		o.Offset = (page - 1) * pageSize
		o.Limit = pageSize
	}
}

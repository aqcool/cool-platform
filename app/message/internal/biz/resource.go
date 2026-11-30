package biz

import (
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
)

// optionalString returns a pointer to the string if it's not empty.
func OptionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

type ListOption func(*ListOptions)

type ListOptions struct {
	Filter  filtering.Filter
	OrderBy ordering.OrderBy
	Offset  int
	Limit   int
	Channel int32
	Status  int32
	Keyword string
}

func ListChannel(channel int32) ListOption {
	return func(o *ListOptions) {
		o.Channel = channel
	}
}

func ListStatus(status int32) ListOption {
	return func(o *ListOptions) {
		o.Status = status
	}
}

func ListKeyword(keyword string) ListOption {
	return func(o *ListOptions) {
		o.Keyword = keyword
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

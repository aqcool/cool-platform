package listing

import (
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
)

// Option is a function that modifies Options.
type Option func(*Options)

// Options contains options for list operations.
type Options struct {
	Filter  filtering.Filter
	OrderBy ordering.OrderBy
	Offset  int
	Limit   int
}

// Filter returns an Option that sets the filter.
func Filter(filter filtering.Filter) Option {
	return func(o *Options) {
		o.Filter = filter
	}
}

// OrderBy returns an Option that sets the order by.
func OrderBy(orderBy ordering.OrderBy) Option {
	return func(o *Options) {
		o.OrderBy = orderBy
	}
}

// Offset returns an Option that sets the offset.
func Offset(offset int) Option {
	return func(o *Options) {
		o.Offset = offset
	}
}

// Limit returns an Option that sets the limit.
func Limit(limit int) Option {
	return func(o *Options) {
		o.Limit = limit
	}
}

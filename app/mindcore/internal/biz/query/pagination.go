package query

import (
	"strings"

	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
)

func DefaultPage(page int32) int {
	if page < 1 {
		return 1
	}
	return int(page)
}

func DefaultPageSize(pageSize int32) int {
	if pageSize < 1 {
		return 20
	}
	if pageSize > 200 {
		return 200
	}
	return int(pageSize)
}

type ListOption func(*ListOptions)

type ListOptions struct {
	Filter            filtering.Filter
	OrderBy           ordering.OrderBy
	Category          string
	IntegrationType   string
	ProviderType      string
	Status            *int
	IntegrationStatus *string
	HealthStatus      *string
	Keyword           string
	BotMode           string
	PublishedOnly     bool
	DefaultOnly       bool
	Offset            int
	Limit             int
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

func ListFilterByIntegrationStatus(status string) ListOption {
	return func(o *ListOptions) {
		o.IntegrationStatus = &status
	}
}

func ListFilterByHealthStatus(status string) ListOption {
	return func(o *ListOptions) {
		o.HealthStatus = &status
	}
}

func ListFilterByKeyword(keyword string) ListOption {
	return func(o *ListOptions) {
		o.Keyword = keyword
	}
}

func ListFilterByBotMode(botMode string) ListOption {
	return func(o *ListOptions) {
		o.BotMode = botMode
	}
}

func ListFilterByPublished() ListOption {
	return func(o *ListOptions) {
		o.PublishedOnly = true
	}
}

func ListFilterByDefault() ListOption {
	return func(o *ListOptions) {
		o.DefaultOnly = true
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
		orderByText := strings.TrimSpace(orderBy)
		if orderByText == "" {
			return
		}
		if strings.HasPrefix(orderByText, "-") {
			orderByText = strings.TrimPrefix(orderByText, "-") + " desc"
		}
		var parsed ordering.OrderBy
		if err := parsed.UnmarshalString(orderByText); err == nil {
			o.OrderBy = parsed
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

package integration

import (
	"fmt"
	"sort"
)

type Registry struct {
	templates map[string]Template
}

func NewRegistry(templates ...Template) *Registry {
	r := &Registry{templates: map[string]Template{}}
	for _, template := range templates {
		r.MustRegister(template)
	}
	return r
}

func (r *Registry) Register(template Template) error {
	def := template.Definition()
	if def.IntegrationType == "" || def.ProviderType == "" {
		return fmt.Errorf("integration template requires integration_type and provider_type")
	}
	key := TemplateKey(def.IntegrationType, def.ProviderType)
	if _, ok := r.templates[key]; ok {
		return fmt.Errorf("duplicate integration template: %s", key)
	}
	r.templates[key] = template
	return nil
}

func (r *Registry) MustRegister(template Template) {
	if err := r.Register(template); err != nil {
		panic(err)
	}
}

func (r *Registry) Get(integrationType, providerType string) (Template, bool) {
	template, ok := r.templates[TemplateKey(integrationType, providerType)]
	return template, ok
}

func (r *Registry) MustGet(integrationType, providerType string) (Template, error) {
	template, ok := r.Get(integrationType, providerType)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrTemplateNotFound, TemplateKey(integrationType, providerType))
	}
	return template, nil
}

func (r *Registry) List(category, integrationType string) []Template {
	items := make([]Template, 0, len(r.templates))
	for _, template := range r.templates {
		def := template.Definition()
		if category != "" && def.Category != category {
			continue
		}
		if integrationType != "" && def.IntegrationType != integrationType {
			continue
		}
		items = append(items, template)
	}
	sort.Slice(items, func(i, j int) bool {
		left := items[i].Definition()
		right := items[j].Definition()
		// 按 SortOrder 排序（数字越小越靠前）
		if left.SortOrder != right.SortOrder {
			return left.SortOrder < right.SortOrder
		}
		// 同 SortOrder 按 Category 字母排序
		if left.Category != right.Category {
			return left.Category < right.Category
		}
		// 同 Category 按 IntegrationType 字母排序
		if left.IntegrationType != right.IntegrationType {
			return left.IntegrationType < right.IntegrationType
		}
		// 最后按 ProviderType 排序
		return left.ProviderType < right.ProviderType
	})
	return items
}

func TemplateKey(integrationType, providerType string) string {
	return integrationType + ":" + providerType
}

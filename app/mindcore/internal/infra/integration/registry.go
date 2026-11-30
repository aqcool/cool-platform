package integration

import (
	"fmt"
	"sort"
	"strings"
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
	if def.Key == "" || def.ProviderKey == "" || len(def.Services) == 0 {
		return fmt.Errorf("integration template requires key, provider_key and services")
	}
	seenServices := make(map[ServiceType]struct{}, len(def.Services))
	for _, service := range def.Services {
		if _, valid := service.Type.Category(); !valid || (service.Discoverable && strings.TrimSpace(service.AdapterKey) == "") {
			return fmt.Errorf("integration template %s has an invalid service definition", def.Key)
		}
		if _, exists := seenServices[service.Type]; exists {
			return fmt.Errorf("integration template %s declares duplicate service %s", def.Key, service.Type)
		}
		seenServices[service.Type] = struct{}{}
	}
	if _, ok := r.templates[def.Key]; ok {
		return fmt.Errorf("duplicate integration template: %s", def.Key)
	}
	r.templates[def.Key] = template
	return nil
}

func (r *Registry) MustRegister(template Template) {
	if err := r.Register(template); err != nil {
		panic(err)
	}
}

func (r *Registry) Get(key string) (Template, bool) {
	template, ok := r.templates[key]
	return template, ok
}

func (r *Registry) MustGet(key string) (Template, error) {
	template, ok := r.Get(key)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrTemplateNotFound, key)
	}
	return template, nil
}

func (r *Registry) List(keyword string, category CapabilityCategory) []Template {
	return r.ListFiltered(keyword, category, nil)
}

func (r *Registry) ListFiltered(keyword string, category CapabilityCategory, serviceTypes []ServiceType) []Template {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	items := make([]Template, 0, len(r.templates))
	for _, template := range r.templates {
		def := template.Definition()
		if keyword != "" && !strings.Contains(strings.ToLower(def.Name+" "+def.Description+" "+def.ProviderKey), keyword) {
			continue
		}
		if category != "" && !containsCategory(def.ServiceCategories(), category) {
			continue
		}
		if len(serviceTypes) > 0 && !supportsAnyService(def, serviceTypes) {
			continue
		}
		items = append(items, template)
	}
	sort.Slice(items, func(i, j int) bool {
		left, right := items[i].Definition(), items[j].Definition()
		if left.SortOrder != right.SortOrder {
			return left.SortOrder < right.SortOrder
		}
		return left.Name < right.Name
	})
	return items
}

func supportsAnyService(def Definition, serviceTypes []ServiceType) bool {
	for _, serviceType := range serviceTypes {
		if _, ok := def.Service(serviceType); ok {
			return true
		}
	}
	return false
}

func containsCategory(categories []CapabilityCategory, category CapabilityCategory) bool {
	for _, current := range categories {
		if current == category {
			return true
		}
	}
	return false
}

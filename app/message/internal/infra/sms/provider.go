package sms

import (
	"context"
)

// Provider is the SMS provider interface.
type Provider interface {
	// Send sends an SMS.
	Send(ctx context.Context, sms *SMS) error
	// SendBatch sends multiple SMS.
	SendBatch(ctx context.Context, sms []*SMS) error
	// SendTemplate sends a template SMS.
	SendTemplate(ctx context.Context, phones []string, templateCode string, params map[string]string) error
	// GetProviderName returns the provider name.
	GetProviderName() string
}

// SMS represents an SMS message.
type SMS struct {
	Phones         []string
	Content        string
	SignName       string
	TemplateCode   string
	TemplateParams map[string]string
}

// Manager manages SMS providers.
type Manager struct {
	providers       map[string]Provider
	defaultProvider string
}

// NewManager creates a new Manager.
func NewManager() *Manager {
	return &Manager{
		providers: make(map[string]Provider),
	}
}

// RegisterProvider registers a provider.
func (m *Manager) RegisterProvider(name string, provider Provider) {
	m.providers[name] = provider
	if m.defaultProvider == "" {
		m.defaultProvider = name
	}
}

// SetDefaultProvider sets the default provider.
func (m *Manager) SetDefaultProvider(name string) {
	m.defaultProvider = name
}

// Send sends an SMS using the default provider.
func (m *Manager) Send(ctx context.Context, sms *SMS) error {
	provider, ok := m.providers[m.defaultProvider]
	if !ok {
		return ErrProviderNotFound
	}
	return provider.Send(ctx, sms)
}

// SendBatch sends multiple SMS using the default provider.
func (m *Manager) SendBatch(ctx context.Context, sms []*SMS) error {
	provider, ok := m.providers[m.defaultProvider]
	if !ok {
		return ErrProviderNotFound
	}
	return provider.SendBatch(ctx, sms)
}

// SendTemplate sends a template SMS using the default provider.
func (m *Manager) SendTemplate(ctx context.Context, phones []string, templateCode string, params map[string]string) error {
	provider, ok := m.providers[m.defaultProvider]
	if !ok {
		return ErrProviderNotFound
	}
	return provider.SendTemplate(ctx, phones, templateCode, params)
}

// SendWithProvider sends an SMS using a specific provider.
func (m *Manager) SendWithProvider(ctx context.Context, providerName string, sms *SMS) error {
	provider, ok := m.providers[providerName]
	if !ok {
		return ErrProviderNotFound
	}
	return provider.Send(ctx, sms)
}

// GetProvider returns a provider by name.
func (m *Manager) GetProvider(name string) (Provider, bool) {
	p, ok := m.providers[name]
	return p, ok
}

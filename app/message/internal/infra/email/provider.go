package email

import (
	"context"
)

// Provider is the email provider interface.
type Provider interface {
	// Send sends an email.
	Send(ctx context.Context, email *Email) error
	// SendBatch sends multiple emails.
	SendBatch(ctx context.Context, emails []*Email) error
	// GetProviderName returns the provider name.
	GetProviderName() string
}

// Email represents an email message.
type Email struct {
	To          []string
	Subject     string
	Content     string
	IsHTML      bool
	Attachments []*Attachment
	Headers     map[string]string
}

// Attachment represents an email attachment.
type Attachment struct {
	Name        string
	ContentType string
	Data        []byte
	FileID      int64
}

// Manager manages email providers.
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

// Send sends an email using the default provider.
func (m *Manager) Send(ctx context.Context, email *Email) error {
	provider, ok := m.providers[m.defaultProvider]
	if !ok {
		return ErrProviderNotFound
	}
	return provider.Send(ctx, email)
}

// SendBatch sends multiple emails using the default provider.
func (m *Manager) SendBatch(ctx context.Context, emails []*Email) error {
	provider, ok := m.providers[m.defaultProvider]
	if !ok {
		return ErrProviderNotFound
	}
	return provider.SendBatch(ctx, emails)
}

// SendWithProvider sends an email using a specific provider.
func (m *Manager) SendWithProvider(ctx context.Context, providerName string, email *Email) error {
	provider, ok := m.providers[providerName]
	if !ok {
		return ErrProviderNotFound
	}
	return provider.Send(ctx, email)
}

// GetProvider returns a provider by name.
func (m *Manager) GetProvider(name string) (Provider, bool) {
	p, ok := m.providers[name]
	return p, ok
}

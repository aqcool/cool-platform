package entity

import "time"

// ResolvedCapability contains the runtime-safe provider configuration produced
// by the data-layer Integration resolver. Parser adapters never query ENT or
// decrypt credentials themselves.
type ResolvedCapability struct {
	IntegrationID    int64
	CapabilityID     int64
	Endpoint         string
	AdapterKey       string
	ExternalID       string
	Features         []string
	SupportedFormats []string
	Config           map[string]any
	Credential       map[string]any
	Timeout          time.Duration
}

package sms

import "errors"

var (
	// ErrProviderNotFound is returned when the provider is not found.
	ErrProviderNotFound = errors.New("sms provider not found")
	// ErrNoRecipients is returned when no recipients are specified.
	ErrNoRecipients = errors.New("no recipients specified")
	// ErrSendFailed is returned when sending SMS fails.
	ErrSendFailed = errors.New("failed to send sms")
	// ErrInvalidConfig is returned when the configuration is invalid.
	ErrInvalidConfig = errors.New("invalid sms configuration")
)

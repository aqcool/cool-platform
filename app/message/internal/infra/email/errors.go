
package email

import "errors"

var (
	// ErrProviderNotFound is returned when the provider is not found.
	ErrProviderNotFound = errors.New("email provider not found")
	// ErrNoRecipients is returned when no recipients are specified.
	ErrNoRecipients = errors.New("no recipients specified")
	// ErrSendFailed is returned when sending email fails.
	ErrSendFailed = errors.New("failed to send email")
	// ErrInvalidConfig is returned when the configuration is invalid.
	ErrInvalidConfig = errors.New("invalid email configuration")
)
package biz

import "github.com/go-kratos/kratos/v2/errors"

var (
	// ErrNotificationNotFound is notification not found.
	ErrNotificationNotFound = errors.NotFound("Notification", "notification not found")
	// ErrTemplateNotFound is template not found.
	ErrTemplateNotFound = errors.NotFound("Template", "template not found")
	// ErrConversationNotFound is conversation not found.
	ErrConversationNotFound = errors.NotFound("Conversation", "conversation not found")
	// ErrMessageNotFound is message not found.
	ErrMessageNotFound = errors.NotFound("Message", "message not found")
	// ErrParticipantNotFound is participant not found.
	ErrParticipantNotFound = errors.NotFound("Participant", "participant not found")
	// ErrVerificationCodeExpired is verification code expired.
	ErrVerificationCodeExpired = errors.BadRequest("Verification", "verification code expired")
	// ErrVerificationCodeInvalid is verification code invalid.
	ErrVerificationCodeInvalid = errors.BadRequest("Verification", "verification code invalid")
	// ErrVerificationCodeUsed is verification code already used.
	ErrVerificationCodeUsed = errors.BadRequest("Verification", "verification code already used")
	// ErrRateLimitExceeded is rate limit exceeded.
	ErrRateLimitExceeded = errors.New(429, "RateLimit", "rate limit exceeded")
	// ErrUnauthorized is unauthorized error.
	ErrUnauthorized = errors.Unauthorized("AUTH", "unauthorized")
	// ErrForbidden is forbidden error.
	ErrForbidden = errors.Forbidden("AUTH", "forbidden")
	// ErrDatabaseConnection is database connection failed.
	ErrDatabaseConnection = errors.ServiceUnavailable("DATABASE", "database connection failed")
	// ErrMessageEditTimeout is message edit timeout.
	ErrMessageEditTimeout = errors.BadRequest("Message", "message edit timeout (5 minutes)")
	// ErrFileNotFound is file not found.
	ErrFileNotFound = errors.NotFound("File", "file not found")
	// ErrFileTooLarge is file too large.
	ErrFileTooLarge = errors.BadRequest("File", "file too large")
	// ErrTemplateNameDuplicate is template name duplicate.
	ErrTemplateNameDuplicate = errors.BadRequest("Template", "template name already exists")
	// ErrTemplateInactive is template inactive.
	ErrTemplateInactive = errors.BadRequest("Template", "template is inactive")
	// ErrTemplateCodeExists is template code already exists.
	ErrTemplateCodeExists = errors.New(409, "Template", "template code already exists")
	// ErrTemplateRenderFailed is template render failed.
	ErrTemplateRenderFailed = errors.New(500, "Template", "template render failed")
	// ErrMissingVariable is missing required variable.
	ErrMissingVariable = errors.BadRequest("Template", "missing required variable")
)

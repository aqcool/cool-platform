package saml

import (
	"github.com/go-kratos/kratos/v2/errors"
)

// SAML 错误定义
var (
	// ErrInvalidSAMLResponse SAML Response 无效
	ErrInvalidSAMLResponse = errors.BadRequest("SAML_INVALID_RESPONSE", "invalid SAML response")

	// ErrSAMLAssertionExpired SAML Assertion 已过期
	ErrSAMLAssertionExpired = errors.BadRequest("SAML_ASSERTION_EXPIRED", "SAML assertion expired")

	// ErrSAMLUserNotFound SAML 用户未找到
	ErrSAMLUserNotFound = errors.NotFound("SAML_USER_NOT_FOUND", "SAML user not found")

	// ErrSAMLProviderNotFound SAML Provider 未找到
	ErrSAMLProviderNotFound = errors.NotFound("SAML_PROVIDER_NOT_FOUND", "SAML provider not found")

	// ErrSAMLSignatureInvalid SAML 签名无效
	ErrSAMLSignatureInvalid = errors.BadRequest("SAML_SIGNATURE_INVALID", "SAML signature invalid")

	// ErrSAMLAudienceInvalid SAML Audience 无效
	ErrSAMLAudienceInvalid = errors.BadRequest("SAML_AUDIENCE_INVALID", "SAML audience invalid")

	// ErrSAMLRecipientInvalid SAML Recipient 无效
	ErrSAMLRecipientInvalid = errors.BadRequest("SAML_RECIPIENT_INVALID", "SAML recipient invalid")

	// ErrSAMLDestinationInvalid SAML Destination 无效
	ErrSAMLDestinationInvalid = errors.BadRequest("SAML_DESTINATION_INVALID", "SAML destination invalid")

	// ErrSAMLTimeInvalid SAML 时间无效
	ErrSAMLTimeInvalid = errors.BadRequest("SAML_TIME_INVALID", "SAML time validation failed")

	// ErrSAMLReplayAttack SAML 重放攻击
	ErrSAMLReplayAttack = errors.BadRequest("SAML_REPLAY_ATTACK", "SAML response already used")

	// ErrSAMLSessionNotFound SAML Session 未找到
	ErrSAMLSessionNotFound = errors.NotFound("SAML_SESSION_NOT_FOUND", "SAML session not found")

	// ErrSAMLBindingNotFound SAML Binding 未找到
	ErrSAMLBindingNotFound = errors.NotFound("SAML_BINDING_NOT_FOUND", "SAML binding not found")

	// ErrSAMLMetadataInvalid SAML 元数据无效
	ErrSAMLMetadataInvalid = errors.BadRequest("SAML_METADATA_INVALID", "SAML metadata invalid")

	// ErrSAMLConfigInvalid SAML 配置无效
	ErrSAMLConfigInvalid = errors.BadRequest("SAML_CONFIG_INVALID", "SAML configuration invalid")

	// ErrSAMLNameIDFormatUnsupported SAML NameID 格式不支持
	ErrSAMLNameIDFormatUnsupported = errors.BadRequest("SAML_NAMEID_FORMAT_UNSUPPORTED", "SAML NameID format unsupported")
)
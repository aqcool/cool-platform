package oauth

import (
	"fmt"

	"github.com/go-kratos/kratos/v2/errors"
)

// OAuth 2.0 标准错误码
const (
	// 授权错误
	ErrInvalidRequest          = "invalid_request"
	ErrUnauthorizedClient      = "unauthorized_client"
	ErrAccessDenied            = "access_denied"
	ErrUnsupportedResponseType = "unsupported_response_type"
	ErrInvalidScope            = "invalid_scope"
	ErrServerError             = "server_error"
	ErrTemporarilyUnavailable  = "temporarily_unavailable"

	// Token 错误
	ErrInvalidClient  = "invalid_client"
	ErrInvalidGrant   = "invalid_grant"
	ErrUnsupportedGrantType = "unsupported_grant_type"

	// PKCE 错误
	ErrInvalidCodeVerifier  = "invalid_code_verifier"
	ErrInvalidCodeChallenge = "invalid_code_challenge"
	ErrMissingCodeVerifier  = "missing_code_verifier"
)

// OAuthError OAuth 2.0 标准错误响应
type OAuthError struct {
	ErrorCode        string `json:"error"`
	ErrorDescription string `json:"error_description,omitempty"`
	ErrorURI         string `json:"error_uri,omitempty"`
	State            string `json:"state,omitempty"`
}

// Error 实现 error 接口
func (e *OAuthError) Error() string {
	return fmt.Sprintf("%s: %s", e.ErrorCode, e.ErrorDescription)
}

// NewOAuthError 创建 OAuth 错误
func NewOAuthError(errorCode, description string) *OAuthError {
	return &OAuthError{
		ErrorCode:        errorCode,
		ErrorDescription: description,
	}
}

// NewOAuthErrorWithState 创建带 state 的 OAuth 错误
func NewOAuthErrorWithState(errorCode, description, state string) *OAuthError {
	return &OAuthError{
		ErrorCode:        errorCode,
		ErrorDescription: description,
		State:            state,
	}
}

// ToKratosError 转换为 Kratos 错误
func (e *OAuthError) ToKratosError() *errors.Error {
	switch e.ErrorCode {
	case ErrInvalidRequest:
		return errors.BadRequest("OAUTH_INVALID_REQUEST", e.ErrorDescription)
	case ErrUnauthorizedClient, ErrInvalidClient:
		return errors.Unauthorized("OAUTH_UNAUTHORIZED_CLIENT", e.ErrorDescription)
	case ErrAccessDenied:
		return errors.Forbidden("OAUTH_ACCESS_DENIED", e.ErrorDescription)
	case ErrInvalidScope:
		return errors.BadRequest("OAUTH_INVALID_SCOPE", e.ErrorDescription)
	case ErrInvalidGrant:
		return errors.BadRequest("OAUTH_INVALID_GRANT", e.ErrorDescription)
	case ErrUnsupportedGrantType, ErrUnsupportedResponseType:
		return errors.BadRequest("OAUTH_UNSUPPORTED", e.ErrorDescription)
	default:
		return errors.InternalServer("OAUTH_SERVER_ERROR", e.ErrorDescription)
	}
}

// 常用错误实例
var (
	// 授权错误
	ErrInvalidRequestError          = NewOAuthError(ErrInvalidRequest, "the request is missing a required parameter")
	ErrUnauthorizedClientError      = NewOAuthError(ErrUnauthorizedClient, "the client is not authorized to request an authorization code")
	ErrAccessDeniedError            = NewOAuthError(ErrAccessDenied, "the resource owner denied the request")
	ErrUnsupportedResponseTypeError = NewOAuthError(ErrUnsupportedResponseType, "the authorization server does not support this response type")
	ErrInvalidScopeError            = NewOAuthError(ErrInvalidScope, "the requested scope is invalid or unknown")
	ErrServerErrorError             = NewOAuthError(ErrServerError, "the authorization server encountered an unexpected condition")

	// Token 错误
	ErrInvalidClientError       = NewOAuthError(ErrInvalidClient, "client authentication failed")
	ErrInvalidGrantError        = NewOAuthError(ErrInvalidGrant, "the provided authorization grant is invalid")
	ErrUnsupportedGrantTypeError = NewOAuthError(ErrUnsupportedGrantType, "the authorization grant type is not supported")

	// PKCE 错误
	ErrInvalidCodeVerifierError  = NewOAuthError(ErrInvalidCodeVerifier, "code_verifier does not match code_challenge")
	ErrInvalidCodeChallengeError = NewOAuthError(ErrInvalidCodeChallenge, "invalid code_challenge method")
	ErrMissingCodeVerifierError  = NewOAuthError(ErrMissingCodeVerifier, "code_verifier is required for PKCE")
)
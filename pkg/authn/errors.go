package authn

import "github.com/go-kratos/kratos/v3/errors"

// ErrUnauthorized is the sole public authentication failure. Authenticators
// keep protocol-specific diagnostics internally and expose one stable 401
// boundary to services.
var ErrUnauthorized = errors.Unauthorized("UNAUTHORIZED", "未授权访问")

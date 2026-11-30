package authz

import "github.com/go-kratos/kratos/v3/errors"

var ErrForbidden = errors.Forbidden("FORBIDDEN", "访问被拒绝")

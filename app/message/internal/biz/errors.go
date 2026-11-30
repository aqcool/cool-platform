package biz

import (
	"github.com/go-kratos/kratos/v3/errors"
)

var (
	// ErrDatabaseConnection is database connection failed.
	ErrDatabaseConnection = errors.ServiceUnavailable("DATABASE", "数据库连接失败")
)

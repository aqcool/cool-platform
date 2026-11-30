package biz

import (
	"github.com/go-kratos/kratos/v3/errors"
)

var (
	ErrDatabaseNotRunnable = errors.BadRequest("DATABASE_NOT_RUNNABLE", "数据库不可运行")
)

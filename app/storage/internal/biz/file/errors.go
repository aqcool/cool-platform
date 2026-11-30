package file

import (
	"github.com/go-kratos/kratos/v3/errors"
)

// 文件夹相关错误
var (
	ErrFolderNotFound      = errors.NotFound("FOLDER_NOT_FOUND", "文件夹不存在")
	ErrFolderAlreadyExists = errors.Conflict("FOLDER_ALREADY_EXISTS", "同名文件夹已存在")
	ErrFolderHasChildren   = errors.Conflict("FOLDER_HAS_CHILDREN", "文件夹下存在子项，无法删除")
	ErrInvalidFolderName   = errors.BadRequest("INVALID_FOLDER_NAME", "文件夹名称无效")

	// 文件相关错误

	ErrFileNotFound      = errors.NotFound("FILE_NOT_FOUND", "文件不存在")
	ErrFileAlreadyExists = errors.Conflict("FILE_ALREADY_EXISTS", "文件已存在")
	ErrFileUploadExpired = errors.BadRequest("FILE_UPLOAD_EXPIRED", "上传链接已过期")
	ErrInvalidFileName   = errors.BadRequest("INVALID_FILE_NAME", "文件名称无效")
	ErrFileSizeTooLarge  = errors.BadRequest("FILE_SIZE_TOO_LARGE", "文件大小超出限制")
	ErrFileNotUploaded   = errors.BadRequest("FILE_NOT_UPLOADED", "文件未上传")

	// 权限相关错误

	ErrTenantIsolation = errors.Forbidden("TENANT_ISOLATION", "租户隔离检查失败")
)

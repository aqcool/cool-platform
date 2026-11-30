package conf

import "time"

// Storage Storage configuration
type Storage struct {
	S3     *S3     `json:"s3" yaml:"s3"`
	Bucket *Bucket `json:"bucket" yaml:"bucket"`
	Presign *Presign `json:"presign" yaml:"presign"`
}

// S3 S3 configuration
type S3 struct {
	Endpoint  string        `json:"endpoint" yaml:"endpoint"`
	AccessKey string        `json:"access_key" yaml:"access_key"`
	SecretKey string        `json:"secret_key" yaml:"secret_key"`
	UseSsl    bool          `json:"use_ssl" yaml:"use_ssl"`
	Region    string        `json:"region" yaml:"region"`
	Timeout   time.Duration `json:"timeout" yaml:"timeout"`
}

// Bucket Bucket configuration
type Bucket struct {
	Name       string `json:"name" yaml:"name"`
	AutoCreate bool   `json:"auto_create" yaml:"auto_create"`
}

// Presign Presign URL configuration
type Presign struct {
	UploadExpires   int64 `json:"upload_expires" yaml:"upload_expires"`     // 上传URL过期时间(秒)
	DownloadExpires int64 `json:"download_expires" yaml:"download_expires"` // 下载URL过期时间(秒)
}
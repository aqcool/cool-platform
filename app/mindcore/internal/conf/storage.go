package conf

// Storage Storage configuration
type Storage struct {
	// ServiceURL is the storage microservice base URL (e.g. http://127.0.0.1:8103).
	// When set, knowledge uploads use POST /v1/file/initiate-upload instead of direct S3.
	ServiceURL string  `json:"service_url" yaml:"service_url"`
	S3         *S3     `json:"s3" yaml:"s3"`
	Bucket     *Bucket `json:"bucket" yaml:"bucket"`
}

// S3 S3 configuration
type S3 struct {
	Endpoint  string `json:"endpoint" yaml:"endpoint"`
	AccessKey string `json:"access_key" yaml:"access_key"`
	SecretKey string `json:"secret_key" yaml:"secret_key"`
	UseSsl    bool   `json:"use_ssl" yaml:"use_ssl"`
	Region    string `json:"region" yaml:"region"`
}

// Bucket Bucket configuration
type Bucket struct {
	Name       string `json:"name" yaml:"name"`
	AutoCreate bool   `json:"auto_create" yaml:"auto_create"`
}

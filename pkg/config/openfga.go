package config

// OpenFGA  授权引擎连接配置
type OpenFGA struct {
	APIURL    string `json:"api_url" yaml:"api_url"`
	StoreName string `json:"store_name" yaml:"store_name"`
	StoreID   string `json:"store_id" yaml:"store_id"`
	ModelID   string `json:"model_id" yaml:"model_id"`
}

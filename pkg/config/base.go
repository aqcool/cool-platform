package config

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
)

type CodeRunnerType int64

const (
	CodeRunnerType_Local   CodeRunnerType = 0
	CodeRunnerType_Sandbox CodeRunnerType = 1
)

func CodeRunnerTypeFromString(s string) (CodeRunnerType, error) {
	switch s {
	case "Local":
		return CodeRunnerType_Local, nil
	case "Sandbox":
		return CodeRunnerType_Sandbox, nil
	}
	return CodeRunnerType(0), fmt.Errorf("not a valid CodeRunnerType string")
}

func CodeRunnerTypePtr(v CodeRunnerType) *CodeRunnerType { return &v }
func (p *CodeRunnerType) Scan(value interface{}) (err error) {
	var result sql.NullInt64
	err = result.Scan(value)
	*p = CodeRunnerType(result.Int64)
	return
}

func (p *CodeRunnerType) Value() (driver.Value, error) {
	if p == nil {
		return nil, nil
	}
	return int64(*p), nil
}

type SandboxConfig struct {
	AllowEnv       string  `thrift:"allow_env,1" form:"allow_env" json:"allow_env" query:"allow_env"`
	AllowRead      string  `thrift:"allow_read,2" form:"allow_read" json:"allow_read" query:"allow_read"`
	AllowWrite     string  `thrift:"allow_write,3" form:"allow_write" json:"allow_write" query:"allow_write"`
	AllowRun       string  `thrift:"allow_run,4" form:"allow_run" json:"allow_run" query:"allow_run"`
	AllowNet       string  `thrift:"allow_net,5" form:"allow_net" json:"allow_net" query:"allow_net"`
	AllowFfi       string  `thrift:"allow_ffi,6" form:"allow_ffi" json:"allow_ffi" query:"allow_ffi"`
	NodeModulesDir string  `thrift:"node_modules_dir,7" form:"node_modules_dir" json:"node_modules_dir" query:"node_modules_dir"`
	TimeoutSeconds float64 `thrift:"timeout_seconds,8" form:"timeout_seconds" json:"timeout_seconds" query:"timeout_seconds"`
	MemoryLimitMb  int64   `thrift:"memory_limit_mb,9" form:"memory_limit_mb" json:"memory_limit_mb" query:"memory_limit_mb"`
}

type PluginConfiguration struct {
	CozeSaasPluginEnabled bool   `thrift:"coze_saas_plugin_enabled,1" form:"coze_saas_plugin_enabled" json:"coze_saas_plugin_enabled" query:"coze_saas_plugin_enabled"`
	CozeAPIToken          string `thrift:"coze_api_token,2" form:"coze_api_token" json:"coze_api_token" query:"coze_api_token"`
	CozeSaasAPIBaseURL    string `thrift:"coze_saas_api_base_url,3" form:"coze_saas_api_base_url" json:"coze_saas_api_base_url" query:"coze_saas_api_base_url"`
}

type BasicConfiguration struct {
	AdminEmails             string               `thrift:"admin_emails,1" form:"admin_emails" json:"admin_emails" query:"admin_emails"`
	DisableUserRegistration bool                 `thrift:"disable_user_registration,2" form:"disable_user_registration" json:"disable_user_registration" query:"disable_user_registration"`
	AllowRegistrationEmail  string               `thrift:"allow_registration_email,3" form:"allow_registration_email" json:"allow_registration_email" query:"allow_registration_email"`
	PluginConfiguration     *PluginConfiguration `thrift:"plugin_configuration,4" form:"plugin_configuration" json:"plugin_configuration" query:"plugin_configuration"`
	CodeRunnerType          CodeRunnerType       `thrift:"code_runner_type,5" form:"code_runner_type" json:"code_runner_type" query:"code_runner_type"`
	SandboxConfig           *SandboxConfig       `thrift:"sandbox_config,6,optional" form:"sandbox_config" json:"sandbox_config,omitempty" query:"sandbox_config"`
	ServerHost              string               `thrift:"server_host,7" form:"server_host" json:"server_host" query:"server_host"`
}

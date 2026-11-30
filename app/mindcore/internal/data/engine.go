package data

import (
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/agent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/adapter"
	"github.com/redis/go-redis/v9"
	"trpc.group/trpc-go/trpc-agent-go/artifact"
	"trpc.group/trpc-go/trpc-agent-go/codeexecutor"
	trpclocalexec "trpc.group/trpc-go/trpc-agent-go/codeexecutor/local"
)

// NewEngine creates the MindCore workflow engine wired with infra adapters.
func NewEngine(
	data *Data,
	redisClient *redis.Client,
	integrationRepo *integrationRepo,
	knowledgeRepo knowledgebiz.KnowledgeRepo,
	knowledgeRetriever knowledgebiz.KnowledgeRetriever,
	workflowRepo *workflowRepo,
	databaseRepo biz.DatabaseRepo,
	pluginRepo pluginbiz.PluginRepo,
	pluginOAuthRepo pluginbiz.PluginOAuthRepo,
	pluginToolExecutor pluginbiz.PluginToolExecutor,
	skillRepo biz.SkillRepo,
	sessionRepo *sessionRepo,
	artifactSvc artifact.Service,
	logger *slog.Logger,
) (*workflow.Engine, func(), error) {
	toolRecorder := NewToolExecutionRecorder(data, logger)
	pluginExec := pluginbiz.NewPluginUsecase(pluginRepo, pluginOAuthRepo, pluginToolExecutor, logger).WithToolRecorder(toolRecorder)
	deps := adapter.Deps{
		DB:                 data.db,
		TenantID:           TenantIDFromCtx,
		IntegrationLLM:     integrationRepo,
		Knowledge:          knowledgeRepo,
		KnowledgeRetriever: knowledgeRetriever,
		Workflow:           workflowRepo,
		Database:           databaseRepo,
		Plugin:             pluginRepo,
		PluginToolExecutor: pluginExec,
	}
	deps.AgentCodeExecutor = newAgentCodeExecutorFromEnv(logger)
	deps.CodeExecutor = newWorkflowCodeExecutorFromEnv(logger)
	deps.Artifact = artifactSvc
	deps.WorkspaceExecAllowedCommands = commandListFromEnv("MINDCORE_AGENT_WORKSPACE_EXEC_ALLOWED_COMMANDS", nil)
	deps.WorkspaceExecDeniedCommands = commandListFromEnv("MINDCORE_AGENT_WORKSPACE_EXEC_DENIED_COMMANDS", defaultAgentDeniedCommands())
	deps.SkillRunAllowedCommands = commandListFromEnv("MINDCORE_AGENT_SKILL_RUN_ALLOWED_COMMANDS", nil)
	deps.SkillRunDeniedCommands = commandListFromEnv("MINDCORE_AGENT_SKILL_RUN_DENIED_COMMANDS", defaultAgentDeniedCommands())
	if sessionRepo != nil {
		deps.Session = sessionRepo.Service
	}
	if skills := newSkillsRepositoryFromEnv(logger, skillRepo); skills != nil {
		deps.Skills = skills
	}
	deps.ToolRecorder = toolRecorder
	providers := adapter.NewProviders(deps, logger)
	recorder := adapter.NewExecutionRecorder(data.db, TenantIDFromCtx, logger)
	checkpointSaver := newWorkflowCheckpointSaver(data.db, TenantIDFromCtx)
	runControl := newWorkflowRunControl(data.db, redisClient, TenantIDFromCtx, logger)
	eng := workflow.NewEngine(providers, recorder, logger).
		WithCheckpointSaver(checkpointSaver).
		WithRunControl(runControl)
	providers.SubWorkflow = adapter.NewSubWorkflowRunner(eng, workflowRepo)
	agent.BindWorkflowInvoker(providers.AgentRunner, providers.SubWorkflow)
	maintainer := newWorkflowRuntimeMaintainer(data.db, logger)
	maintainer.Start()
	cleanup := func() {
		maintainer.Close()
		runControl.Close()
	}
	return eng, cleanup, nil
}

const allowUnsafeLocalCodeExecEnv = "MINDCORE_ALLOW_UNSAFE_LOCAL_CODEEXEC"

func allowUnsafeLocalCodeExec() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv(allowUnsafeLocalCodeExecEnv)), "true")
}

func newAgentCodeExecutorFromEnv(logger *slog.Logger) codeexecutor.CodeExecutor {
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("MINDCORE_AGENT_CODE_EXECUTOR")))
	if mode == "" || mode == "disabled" || mode == "off" || mode == "false" {
		return nil
	}
	switch mode {
	case "local":
		// local 模式直接在宿主机执行代码，无隔离边界；必须显式开启危险开关，防止生产环境误配置导致 RCE。
		if !allowUnsafeLocalCodeExec() {
			if logger != nil {
				logger.Warn("mindcore agent code executor disabled: local mode is blocked unless MINDCORE_ALLOW_UNSAFE_LOCAL_CODEEXEC=true")
			}
			return nil
		}
		if logger != nil {
			logger.Warn("SECURITY WARNING: mindcore agent code executor enabled in UNSAFE local host mode (for local development/debugging ONLY; never enable in production)")
		}
		opts := []trpclocalexec.CodeExecutorOption{
			trpclocalexec.WithTimeout(agentCodeExecutorTimeout()),
		}
		if root := strings.TrimSpace(os.Getenv("MINDCORE_AGENT_CODE_EXECUTOR_WORKSPACE_ROOT")); root != "" {
			opts = append(opts, trpclocalexec.WithWorkDir(root))
		}
		return trpclocalexec.New(opts...)
	case "sandbox":
		if logger != nil {
			logger.Warn("mindcore agent code executor disabled: sandbox backend is unavailable")
		}
		return nil
	default:
		if logger != nil {
			logger.Warn("mindcore agent code executor disabled: unsupported backend", "backend", mode)
		}
		return nil
	}
}

func newWorkflowCodeExecutorFromEnv(logger *slog.Logger) codeexecutor.CodeExecutor {
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("MINDCORE_WORKFLOW_CODE_EXECUTOR")))
	if mode == "" || mode == "disabled" || mode == "off" || mode == "false" {
		return nil
	}
	switch mode {
	case "local":
		// local 模式直接在宿主机执行代码，无隔离边界；必须显式开启危险开关，防止生产环境误配置导致 RCE。
		if !allowUnsafeLocalCodeExec() {
			if logger != nil {
				logger.Warn("mindcore workflow code executor disabled: local mode is blocked unless MINDCORE_ALLOW_UNSAFE_LOCAL_CODEEXEC=true")
			}
			return nil
		}
		if logger != nil {
			logger.Warn("SECURITY WARNING: mindcore workflow code executor enabled in UNSAFE local host mode (for local development/debugging ONLY; never enable in production)")
		}
		opts := []trpclocalexec.CodeExecutorOption{
			trpclocalexec.WithTimeout(workflowCodeExecutorTimeout()),
		}
		if root := strings.TrimSpace(os.Getenv("MINDCORE_WORKFLOW_CODE_EXECUTOR_WORKSPACE_ROOT")); root != "" {
			opts = append(opts, trpclocalexec.WithWorkDir(root))
		}
		return trpclocalexec.New(opts...)
	case "sandbox":
		if logger != nil {
			logger.Warn("mindcore workflow code executor disabled: sandbox backend is unavailable")
		}
		return nil
	default:
		if logger != nil {
			logger.Warn("mindcore workflow code executor disabled: unsupported backend", "backend", mode)
		}
		return nil
	}
}

func agentCodeExecutorTimeout() time.Duration {
	raw := strings.TrimSpace(os.Getenv("MINDCORE_AGENT_CODE_EXECUTOR_TIMEOUT"))
	if raw == "" {
		return 30 * time.Second
	}
	timeout, err := time.ParseDuration(raw)
	if err != nil || timeout <= 0 {
		return 30 * time.Second
	}
	return timeout
}

func workflowCodeExecutorTimeout() time.Duration {
	raw := strings.TrimSpace(os.Getenv("MINDCORE_WORKFLOW_CODE_EXECUTOR_TIMEOUT"))
	if raw == "" {
		return 30 * time.Second
	}
	timeout, err := time.ParseDuration(raw)
	if err != nil || timeout <= 0 {
		return 30 * time.Second
	}
	return timeout
}

func defaultAgentDeniedCommands() []string {
	return []string{"curl", "wget", "nc", "ncat", "telnet", "ssh", "scp", "rsync", "rm", "shutdown", "reboot"}
}

func commandListFromEnv(key string, defaults []string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return append([]string(nil), defaults...)
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\t' || r == ' '
	})
	out := make([]string, 0, len(defaults)+len(parts))
	seen := map[string]struct{}{}
	for _, item := range defaults {
		addCommand(&out, seen, item)
	}
	for _, item := range parts {
		addCommand(&out, seen, item)
	}
	return out
}

func addCommand(out *[]string, seen map[string]struct{}, cmd string) {
	cmd = strings.ToLower(strings.TrimSpace(cmd))
	if cmd == "" {
		return
	}
	if _, ok := seen[cmd]; ok {
		return
	}
	seen[cmd] = struct{}{}
	*out = append(*out, cmd)
}

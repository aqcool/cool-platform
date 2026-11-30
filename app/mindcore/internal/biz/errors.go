package biz

import (
	"github.com/go-kratos/kratos/v2/errors"
)

var (
	// App / agent / workflow resources.
	ErrAppNotFound             = errors.NotFound("APP", "app not found")
	ErrAgentNotFound           = errors.NotFound("AGENT", "agent not found")
	ErrAgentVersionNotFound    = errors.NotFound("AGENT_VERSION", "agent version not found")
	ErrAgentPublishNotFound    = errors.NotFound("AGENT_PUBLISH", "agent publish record not found")
	ErrWorkflowNotFound        = errors.NotFound("WORKFLOW", "workflow not found")
	ErrKnowledgeNotFound       = errors.NotFound("KNOWLEDGE", "knowledge not found")
	ErrDocumentNotFound        = errors.NotFound("DOCUMENT", "document not found")
	ErrChunkNotFound           = errors.NotFound("CHUNK", "chunk not found")
	ErrConversationNotFound    = errors.NotFound("CONVERSATION", "conversation not found")
	ErrMessageNotFound         = errors.NotFound("MESSAGE", "message not found")
	ErrRunNotFound             = errors.NotFound("RUN", "run not found")
	ErrNodeExecutionNotFound   = errors.NotFound("NODE_EXECUTION", "node execution not found")
	ErrResourceNotFound        = errors.NotFound("RESOURCE", "resource not found")
	ErrResourceFolderNotFound  = errors.NotFound("RESOURCE_FOLDER", "resource folder not found")
	ErrProjectFolderNotFound   = errors.NotFound("PROJECT_FOLDER", "project folder not found")
	ErrProjectItemNotFound     = errors.NotFound("PROJECT_ITEM", "project item not found")
	ErrIntegrationNotFound     = errors.NotFound("INTEGRATION", "integration not found")
	ErrWorkflowVersionNotFound = errors.NotFound("WORKFLOW_VERSION", "workflow version not found")
	ErrWorkflowVersionExists   = errors.Conflict("WORKFLOW_VERSION", "workflow version already exists")
	ErrWorkflowAlreadyRunning  = errors.BadRequest("WORKFLOW", "workflow is already running")
	ErrUnsupportedMimeType     = errors.BadRequest("MIME_TYPE", "unsupported mime type")
	ErrChatFlowRoleNotFound    = errors.NotFound("CHATFLOW_ROLE", "chatflow role config not found")
	ErrDocumentReviewNotFound  = errors.NotFound("DOCUMENT_REVIEW", "document review not found")
	ErrInvalidInput            = errors.BadRequest("INVALID_INPUT", "invalid input")

	// Workflow domain errors. Returned by *biz.WorkflowUsecase when wrapping
	// engine results into the public API contract. Phase 0.5 added the schema
	// / execution / cancel / timeout / interrupt variants so the biz layer
	// stops leaking infra/workflow/types codes upward.
	ErrWorkflowInvalidSchema   = errors.BadRequest("WORKFLOW_SCHEMA", "invalid workflow schema")
	ErrWorkflowCompileFailed   = errors.BadRequest("WORKFLOW_COMPILE", "workflow compile failed")
	ErrWorkflowExecuteFailed   = errors.InternalServer("WORKFLOW_EXECUTION", "workflow execution failed")
	ErrWorkflowNodeFailed      = errors.InternalServer("WORKFLOW_NODE", "workflow node execution failed")
	ErrWorkflowCanceled        = errors.BadRequest("WORKFLOW_CANCELED", "workflow canceled by user")
	ErrWorkflowTimeout         = errors.GatewayTimeout("WORKFLOW_TIMEOUT", "workflow execution timed out")
	ErrWorkflowInterruptNeeded = errors.BadRequest("WORKFLOW_INTERRUPT", "workflow requires user interaction")
	ErrWorkflowSnapshotMissing = errors.NotFound("WORKFLOW_SNAPSHOT", "workflow snapshot not found")
	ErrWorkflowVersionInvalid  = errors.BadRequest("WORKFLOW_VERSION", "workflow version is invalid")
	ErrWorkflowPluginAPI       = errors.InternalServer("WORKFLOW_PLUGIN_API", "workflow plugin api call failed")
	ErrWorkflowCodeExecute     = errors.InternalServer("WORKFLOW_CODE", "workflow code node execution failed")
	ErrWorkflowAuthRequired    = errors.Unauthorized("WORKFLOW_AUTH", "workflow requires authorization")
)

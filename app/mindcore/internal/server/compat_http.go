package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	pb "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/service"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

// CompatHTTPHandler serves legacy HTTP paths (/v1/draftbot, /v1/intelligence_api) on MindCore.
type CompatHTTPHandler struct {
	Agent       *service.AgentService
	App         *service.AppService
	Playground  *service.PlaygroundService
}

func RegisterCompatHTTPRoutes(srv *khttp.Server, h *CompatHTTPHandler) {
	if h == nil {
		return
	}
	// /api/draftbot/* and /v1/draftbot/*
	draftbot := func(path string, fn http.HandlerFunc) {
		srv.HandleFunc("/api/draftbot"+path, withHeaderAuth(fn))
		srv.HandleFunc("/v1/draftbot"+path, withHeaderAuth(fn))
	}
	draftbot("/create", h.draftBotCreate)
	draftbot("/delete", h.draftBotDelete)
	draftbot("/duplicate", h.draftBotDuplicate)
	draftbot("/publish", h.draftBotPublish)
	draftbot("/get_display_info", h.draftBotGetDisplay)
	draftbot("/update_display_info", h.draftBotUpdateDisplay)
	draftbot("/list_draft_history", h.draftBotListHistory)
	draftbot("/commit_check", h.draftBotCommitCheck)

	pub := func(path string, fn http.HandlerFunc) {
		srv.HandleFunc("/api/draftbot/publish"+path, withHeaderAuth(fn))
		srv.HandleFunc("/v1/draftbot/publish"+path, withHeaderAuth(fn))
	}
	pub("/connector/list", h.draftBotPublishConnectorList)

	intel := func(path string, fn http.HandlerFunc) {
		srv.HandleFunc("/api/intelligence_api"+path, withHeaderAuth(fn))
		srv.HandleFunc("/v1/intelligence_api"+path, withHeaderAuth(fn))
	}
	intel("/draft_project/create", h.draftProjectCreate)
	intel("/draft_project/update", h.draftProjectUpdate)
	intel("/draft_project/delete", h.draftProjectDelete)
	intel("/draft_project/copy", h.draftProjectCopy)
	intel("/draft_project/inner_task_list", h.draftProjectInnerTaskList)
	intel("/publish/publish_project", h.publishProject)
	intel("/publish/publish_record_list", h.publishRecordList)
	intel("/publish/connector_list", h.projectPublishConnectorList)
	intel("/publish/check_version_number", h.checkProjectVersionNumber)
	intel("/search/get_draft_intelligence_info", h.getDraftIntelligenceInfo)
	intel("/search/get_draft_intelligence_list", h.getDraftIntelligenceList)
	intel("/search/get_recently_edit_intelligence", h.getRecentlyEditIntelligence)
}

func writeEnvelopeOK(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "msg": "", "data": data})
}

func writeEnvelopeErr(w http.ResponseWriter, err error, status int) {
	if status == 0 {
		status = http.StatusBadRequest
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"code": status, "msg": err.Error()})
}

func readJSON(r *http.Request, dst any) error {
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, dst)
}

func (h *CompatHTTPHandler) draftBotCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		SpaceID     int64  `json:"space_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	agent, err := h.Agent.CreateAgent(r.Context(), &pb.CreateAgentRequest{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{"bot_id": agent.Id})
}

func (h *CompatHTTPHandler) draftBotDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BotID int64 `json:"bot_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	if _, err := h.Agent.DeleteAgent(r.Context(), &pb.DeleteAgentRequest{Id: req.BotID}); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{})
}

func (h *CompatHTTPHandler) draftBotDuplicate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BotID int64  `json:"bot_id"`
		Name  string `json:"name"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	agent, err := h.Agent.CopyAgent(r.Context(), &pb.CopyAgentRequest{
		AgentId: req.BotID,
		Name:    req.Name,
	})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{"bot_id": agent.Id})
}

func (h *CompatHTTPHandler) draftBotPublish(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BotID       int64   `json:"bot_id"`
		ConnectorIds []string `json:"connector_ids"`
		ChangeLog   string  `json:"change_log"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	ver, err := h.Agent.CreateAgentVersion(r.Context(), &pb.CreateAgentVersionRequest{
		AgentId:   req.BotID,
		ChangeLog: req.ChangeLog,
	})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	connectorIDs := parseConnectorIDs(req.ConnectorIds)
	if len(connectorIDs) == 0 {
		connectorIDs = []int64{1024, 999}
	}
	if _, err := h.Agent.PublishAgent(r.Context(), &pb.PublishAgentRequest{
		AgentId:      req.BotID,
		VersionId:    ver.Id,
		ConnectorIds: connectorIDs,
	}); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{"version_id": ver.Id})
}

func parseConnectorIDs(raw []string) []int64 {
	var out []int64
	for _, s := range raw {
		if id, err := strconv.ParseInt(s, 10, 64); err == nil {
			out = append(out, id)
		}
	}
	return out
}

func (h *CompatHTTPHandler) draftBotGetDisplay(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BotID int64 `json:"bot_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	resp, err := h.Playground.GetDraftBotInfo(r.Context(), &pb.GetDraftBotInfoRequest{BotId: req.BotID})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, resp.Data)
}

func (h *CompatHTTPHandler) draftBotUpdateDisplay(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BotID       int64  `json:"bot_id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		IconURI     string `json:"icon_uri"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	info, err := h.Playground.GetDraftBotInfo(r.Context(), &pb.GetDraftBotInfoRequest{BotId: req.BotID})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	d := info.Data
	if d == nil {
		d = &pb.DraftBotInfo{BotId: req.BotID}
	}
	if req.Name != "" {
		d.Name = req.Name
	}
	if req.Description != "" {
		d.Description = req.Description
	}
	if req.IconURI != "" {
		d.IconUri = req.IconURI
	}
	resp, err := h.Playground.UpdateDraftBotInfo(r.Context(), &pb.UpdateDraftBotInfoRequest{BotInfo: d})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, resp.Data)
}

func (h *CompatHTTPHandler) draftBotListHistory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BotID int64 `json:"bot_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	resp, err := h.Agent.ListAgentVersions(r.Context(), &pb.ListAgentVersionsRequest{
		AgentId:  req.BotID,
		Page:     1,
		PageSize: 50,
	})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{"history_list": resp.Items})
}

func (h *CompatHTTPHandler) draftBotPublishConnectorList(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BotID int64 `json:"bot_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	resp, err := h.Agent.GetPublishConnectorList(r.Context(), &pb.GetPublishConnectorListRequest{AgentId: req.BotID})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{"connector_list": resp.Items})
}

func (h *CompatHTTPHandler) draftProjectCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		IconURI     string `json:"icon_uri"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	app, err := h.App.CreateApp(r.Context(), &pb.CreateAppRequest{
		Name:        req.Name,
		Description: req.Description,
		IconUri:     req.IconURI,
	})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{"project_id": app.Id})
}

func (h *CompatHTTPHandler) draftProjectUpdate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProjectID          int64  `json:"project_id"`
		Name               string `json:"name"`
		Description        string `json:"description"`
		IconURI            string `json:"icon_uri"`
		DefaultWorkflowID  int64  `json:"default_workflow_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	up := &pb.UpdateAppRequest{Id: req.ProjectID}
	if req.Name != "" {
		up.Name = &req.Name
	}
	if req.Description != "" {
		up.Description = &req.Description
	}
	if req.IconURI != "" {
		up.IconUri = &req.IconURI
	}
	if req.DefaultWorkflowID > 0 {
		up.DefaultWorkflowId = &req.DefaultWorkflowID
	}
	app, err := h.App.UpdateApp(r.Context(), up)
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{"project_id": app.Id})
}

func (h *CompatHTTPHandler) draftProjectDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProjectID int64 `json:"project_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	if _, err := h.App.DeleteApp(r.Context(), &pb.DeleteAppRequest{Id: req.ProjectID}); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{})
}

func (h *CompatHTTPHandler) draftProjectCopy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProjectID   int64  `json:"project_id"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	app, err := h.App.CopyApp(r.Context(), &pb.CopyAppRequest{
		AppId:       req.ProjectID,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{"project_id": app.Id})
}

func (h *CompatHTTPHandler) draftProjectInnerTaskList(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProjectID int64 `json:"project_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	ctx := r.Context()
	app, err := h.App.GetApp(ctx, &pb.GetAppRequest{Id: req.ProjectID})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	tasks := make([]map[string]any, 0)
	if app.DefaultWorkflowId > 0 {
		tasks = append(tasks, map[string]any{
			"task_id": app.DefaultWorkflowId,
			"id":      app.DefaultWorkflowId,
			"name":    "default_workflow",
			"status":  1,
		})
	}
	if online, oerr := h.Agent.GetOnlineAgentByApp(ctx, &pb.GetOnlineAgentByAppRequest{AppId: req.ProjectID}); oerr == nil && online != nil {
		inner, ierr := h.Agent.GetAgentInnerTaskList(ctx, &pb.GetAgentInnerTaskListRequest{AgentId: online.Id})
		if ierr == nil {
			for _, t := range inner.Items {
				tasks = append(tasks, map[string]any{
					"task_id":     t.Id,
					"id":          t.Id,
					"name":        t.Name,
					"description": t.Description,
					"status":      t.Status,
				})
			}
		}
	}
	writeEnvelopeOK(w, map[string]any{"task_list": tasks})
}

func (h *CompatHTTPHandler) publishProject(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProjectID     int64  `json:"project_id"`
		VersionNumber string `json:"version_number"`
		Description   string `json:"description"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	resp, err := h.App.PublishApp(r.Context(), &pb.PublishAppRequest{
		Id:            req.ProjectID,
		VersionNumber: req.VersionNumber,
		Description:   req.Description,
	})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{"publish_record_id": resp.PublishRecordId})
}

func (h *CompatHTTPHandler) publishRecordList(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProjectID int64 `json:"project_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	resp, err := h.App.ListAppReleases(r.Context(), &pb.ListAppReleasesRequest{
		AppId:    req.ProjectID,
		Page:     1,
		PageSize: 20,
	})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{"record_list": resp.Items})
}

func (h *CompatHTTPHandler) projectPublishConnectorList(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProjectID int64 `json:"project_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	ctx := r.Context()
	online, err := h.Agent.GetOnlineAgentByApp(ctx, &pb.GetOnlineAgentByAppRequest{AppId: req.ProjectID})
	if err != nil || online == nil {
		writeEnvelopeOK(w, map[string]any{"connector_list": []any{}})
		return
	}
	resp, err := h.Agent.GetPublishConnectorList(ctx, &pb.GetPublishConnectorListRequest{AgentId: online.Id})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{"connector_list": resp.Items})
}

func (h *CompatHTTPHandler) draftBotCommitCheck(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BotID int64 `json:"bot_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	ctx := r.Context()
	agent, err := h.Agent.GetAgent(ctx, &pb.GetAgentRequest{Id: req.BotID})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	var reasons []string
	if strings.TrimSpace(agent.Name) == "" {
		reasons = append(reasons, "智能体名称不能为空")
	}
	if strings.TrimSpace(agent.PromptInfo) == "" {
		reasons = append(reasons, "系统提示词未配置")
	}
	commitVer := ""
	if versions, verr := h.Agent.ListAgentVersions(ctx, &pb.ListAgentVersionsRequest{
		AgentId: req.BotID, Page: 1, PageSize: 1,
	}); verr == nil && len(versions.Items) > 0 {
		commitVer = fmt.Sprintf("%d", versions.Items[0].VersionNumber)
	}
	writeEnvelopeOK(w, map[string]any{
		"status":              map[string]any{"code": 0},
		"commit_version":      commitVer,
		"base_commit_version": commitVer,
		"check_not_pass":      len(reasons) > 0,
		"not_pass_reason":     reasons,
	})
}

func (h *CompatHTTPHandler) checkProjectVersionNumber(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProjectID     int64  `json:"project_id"`
		VersionNumber string `json:"version_number"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	ver := strings.TrimSpace(req.VersionNumber)
	if ver == "" {
		writeEnvelopeOK(w, map[string]any{"valid": false, "message": "版本号不能为空"})
		return
	}
	ctx := r.Context()
	releases, err := h.App.ListAppReleases(ctx, &pb.ListAppReleasesRequest{
		AppId: req.ProjectID, Page: 1, PageSize: 100,
	})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	for _, item := range releases.Items {
		if item.Version == ver {
			writeEnvelopeOK(w, map[string]any{"valid": false, "message": "版本号已存在"})
			return
		}
	}
	writeEnvelopeOK(w, map[string]any{"valid": true})
}

func (h *CompatHTTPHandler) getDraftIntelligenceInfo(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IntelligenceID int64 `json:"intelligence_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	app, err := h.App.GetApp(r.Context(), &pb.GetAppRequest{Id: req.IntelligenceID})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	writeEnvelopeOK(w, map[string]any{
		"basic_info": map[string]any{
			"id":                    app.Id,
			"name":                  app.Name,
			"description":           app.Description,
			"icon_uri":              app.IconUri,
			"status":                app.Status,
			"default_workflow_id":   app.DefaultWorkflowId,
			"published_version":     app.PublishedVersion,
		},
		"publish_info": map[string]any{"has_published": app.Status == 2},
	})
}

func (h *CompatHTTPHandler) getDraftIntelligenceList(w http.ResponseWriter, r *http.Request) {
	resp, err := h.App.ListApps(r.Context(), &pb.ListAppsRequest{Page: 1, PageSize: 100})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	list := make([]map[string]any, 0, len(resp.Items))
	for _, a := range resp.Items {
		list = append(list, map[string]any{
			"id":   a.Id,
			"name": a.Name,
			"type": "project",
		})
	}
	writeEnvelopeOK(w, map[string]any{"intelligence_list": list})
}

func (h *CompatHTTPHandler) getRecentlyEditIntelligence(w http.ResponseWriter, r *http.Request) {
	resp, err := h.Agent.GetUserRecentlyEditAgents(r.Context(), &pb.GetUserRecentlyEditAgentsRequest{Limit: 20})
	if err != nil {
		writeEnvelopeErr(w, err, 0)
		return
	}
	list := make([]map[string]any, 0, len(resp.Items))
	for _, a := range resp.Items {
		list = append(list, map[string]any{"id": a.Id, "name": a.Name, "type": "bot"})
	}
	writeEnvelopeOK(w, map[string]any{"intelligence_list": list})
}

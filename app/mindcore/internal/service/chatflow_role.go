package service

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

// ChatflowRoleService handles chatflow role HTTP requests.
type ChatflowRoleService struct {
	uc  *biz.ChatflowRoleUsecase
	log *log.Helper
}

func NewChatflowRoleService(uc *biz.ChatflowRoleUsecase, logger log.Logger) *ChatflowRoleService {
	return &ChatflowRoleService{uc: uc, log: log.NewHelper(logger)}
}

type chatflowRoleRequest struct {
	AvatarURI              string `json:"avatar_uri"`
	OpeningMessage         string `json:"opening_message"`
	SuggestedQuestionsJSON string `json:"suggested_questions_json"`
	BackgroundImageURI     string `json:"background_image_uri"`
	AudioConfigJSON        string `json:"audio_config_json"`
	UserInputConfigJSON    string `json:"user_input_config_json"`
}

type chatflowRoleResponse struct {
	ID                     int64  `json:"id"`
	WorkflowID             int64  `json:"workflow_id"`
	AvatarURI              string `json:"avatar_uri"`
	OpeningMessage         string `json:"opening_message"`
	SuggestedQuestionsJSON string `json:"suggested_questions_json"`
	BackgroundImageURI     string `json:"background_image_uri"`
	AudioConfigJSON        string `json:"audio_config_json"`
	UserInputConfigJSON    string `json:"user_input_config_json"`
	CreatedAt              string `json:"created_at"`
	UpdatedAt              string `json:"updated_at"`
}

func (s *ChatflowRoleService) Handle(w http.ResponseWriter, r *http.Request) {
	// Get workflow_id from query parameter: /v1/workflow/chatflow-role?id=xxx
	workflowIDStr := r.URL.Query().Get("id")
	if workflowIDStr == "" {
		http.Error(w, `{"error":"missing workflow_id"}`, http.StatusBadRequest)
		return
	}
	workflowID, err := strconv.ParseInt(workflowIDStr, 10, 64)
	if err != nil {
		http.Error(w, `{"error":"invalid workflow_id"}`, http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		s.handleGet(w, r, workflowID)
	case http.MethodPost:
		s.handleCreate(w, r, workflowID)
	case http.MethodPut:
		s.handleUpdate(w, r, workflowID)
	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func (s *ChatflowRoleService) handleGet(w http.ResponseWriter, r *http.Request, workflowID int64) {
	role, err := s.uc.Get(r.Context(), workflowID)
	if err != nil {
		if err == biz.ErrResourceNotFound {
			http.Error(w, `{"error":"chatflow role not found"}`, http.StatusNotFound)
			return
		}
		s.log.Errorf("get chatflow role: %v", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	writeJSON(w, s.toResponse(role))
}

func (s *ChatflowRoleService) handleCreate(w http.ResponseWriter, r *http.Request, workflowID int64) {
	var req chatflowRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	role := &ent.ChatFlowRoleConfig{
		ID:                     idgen.NextId(),
		WorkflowID:             workflowID,
		AvatarURI:              req.AvatarURI,
		OpeningMessage:         req.OpeningMessage,
		SuggestedQuestionsJSON: req.SuggestedQuestionsJSON,
		BackgroundImageURI:     req.BackgroundImageURI,
		AudioConfigJSON:        req.AudioConfigJSON,
		UserInputConfigJSON:    req.UserInputConfigJSON,
	}

	created, err := s.uc.Create(r.Context(), role)
	if err != nil {
		s.log.Errorf("create chatflow role: %v", err)
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	writeJSON(w, s.toResponse(created))
}

func (s *ChatflowRoleService) handleUpdate(w http.ResponseWriter, r *http.Request, workflowID int64) {
	var req chatflowRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	role := &ent.ChatFlowRoleConfig{
		WorkflowID:             workflowID,
		AvatarURI:              req.AvatarURI,
		OpeningMessage:         req.OpeningMessage,
		SuggestedQuestionsJSON: req.SuggestedQuestionsJSON,
		BackgroundImageURI:     req.BackgroundImageURI,
		AudioConfigJSON:        req.AudioConfigJSON,
		UserInputConfigJSON:    req.UserInputConfigJSON,
	}

	updated, err := s.uc.Update(r.Context(), role)
	if err != nil {
		s.log.Errorf("update chatflow role: %v", err)
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}
	writeJSON(w, s.toResponse(updated))
}

func (s *ChatflowRoleService) toResponse(role *ent.ChatFlowRoleConfig) chatflowRoleResponse {
	return chatflowRoleResponse{
		ID:                     role.ID,
		WorkflowID:             role.WorkflowID,
		AvatarURI:              role.AvatarURI,
		OpeningMessage:         role.OpeningMessage,
		SuggestedQuestionsJSON: role.SuggestedQuestionsJSON,
		BackgroundImageURI:     role.BackgroundImageURI,
		AudioConfigJSON:        role.AudioConfigJSON,
		UserInputConfigJSON:    role.UserInputConfigJSON,
		CreatedAt:              role.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:              role.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
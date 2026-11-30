package service

import (
	"net/http"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
)

// OAuthCallbackHTTP handles browser redirect from OAuth provider (two-step confirm).
func (s *PluginService) OAuthCallbackHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	confirmCode, err := s.uc.StoreOAuthCallback(r.Context(), code, state)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	target := biz.BuildOAuthConfirmRedirectURL(confirmCode)
	http.Redirect(w, r, target, http.StatusFound)
}

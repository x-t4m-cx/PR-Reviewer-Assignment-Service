package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/avito/pr-reviewer-service/service"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// HandleUserSetIsActive обновляет статус активности пользователя
func (h *UserHandler) HandleUserSetIsActive(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID   string `json:"user_id"`
		IsActive bool   `json:"is_active"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	user, err := h.userService.SetUserActiveStatus(req.UserID, req.IsActive)
	if err != nil {
		if svcErr, ok := err.(*service.ServiceError); ok {
			WriteError(w, http.StatusNotFound, svcErr.Code, svcErr.Message)
			return
		}
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update user")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{"user": user})
}

// HandleUserGetReview получает PR'ы, где пользователь назначен ревьювером
func (h *UserHandler) HandleUserGetReview(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "user_id is required")
		return
	}

	prs, err := h.userService.GetUserReviews(userID)
	if err != nil {
		if svcErr, ok := err.(*service.ServiceError); ok {
			WriteError(w, http.StatusNotFound, svcErr.Code, svcErr.Message)
			return
		}
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "database error")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{
		"user_id":       userID,
		"pull_requests": prs,
	})
}



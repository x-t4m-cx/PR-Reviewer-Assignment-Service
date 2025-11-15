package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/avito/pr-reviewer-service/repository"
	"github.com/avito/pr-reviewer-service/service"
)

type PRHandler struct {
	reviewerService service.ReviewerService
	repo            repository.Repository
}

func NewPRHandler(reviewerService service.ReviewerService, repo repository.Repository) *PRHandler {
	return &PRHandler{
		reviewerService: reviewerService,
		repo:            repo,
	}
}

// HandlePRCreate создает PR и назначает ревьюверов
func (h *PRHandler) HandlePRCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID   string `json:"pull_request_id"`
		PullRequestName string `json:"pull_request_name"`
		AuthorID        string `json:"author_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	// Проверка существования PR
	existingPR, err := h.repo.GetPRByID(req.PullRequestID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "database error")
		return
	}
	if existingPR != nil {
		WriteError(w, http.StatusConflict, "PR_EXISTS", "PR id already exists")
		return
	}

	pr, err := h.reviewerService.CreatePR(req.PullRequestID, req.PullRequestName, req.AuthorID)
	if err != nil {
		if svcErr, ok := err.(*service.ServiceError); ok {
			statusCode := http.StatusNotFound
			if svcErr.Code == "PR_EXISTS" {
				statusCode = http.StatusConflict
			}
			WriteError(w, statusCode, svcErr.Code, svcErr.Message)
			return
		}
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create PR")
		return
	}

	WriteJSON(w, http.StatusCreated, map[string]interface{}{"pr": pr})
}

// HandlePRMerge помечает PR как MERGED (идемпотентная операция)
func (h *PRHandler) HandlePRMerge(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID string `json:"pull_request_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	pr, err := h.reviewerService.MergePR(req.PullRequestID)
	if err != nil {
		if svcErr, ok := err.(*service.ServiceError); ok {
			WriteError(w, http.StatusNotFound, svcErr.Code, svcErr.Message)
			return
		}
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to merge PR")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{"pr": pr})
}

// HandlePRReassign переназначает ревьювера
func (h *PRHandler) HandlePRReassign(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID string `json:"pull_request_id"`
		OldUserID     string `json:"old_reviewer_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	newReviewerID, err := h.reviewerService.ReassignReviewer(req.PullRequestID, req.OldUserID)
	if err != nil {
		if svcErr, ok := err.(*service.ServiceError); ok {
			statusCode := http.StatusNotFound
			if svcErr.Code == "PR_MERGED" || svcErr.Code == "NOT_ASSIGNED" || svcErr.Code == "NO_CANDIDATE" {
				statusCode = http.StatusConflict
			}
			WriteError(w, statusCode, svcErr.Code, svcErr.Message)
			return
		}
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to reassign reviewer")
		return
	}

	// Получение обновленного PR
	pr, err := h.repo.GetPRByID(req.PullRequestID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "database error")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{
		"pr":          pr,
		"replaced_by": newReviewerID,
	})
}

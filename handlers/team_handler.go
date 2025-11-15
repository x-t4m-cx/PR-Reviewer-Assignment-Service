package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/avito/pr-reviewer-service/models"
	"github.com/avito/pr-reviewer-service/service"
)

type TeamHandler struct {
	teamService service.TeamService
}

func NewTeamHandler(teamService service.TeamService) *TeamHandler {
	return &TeamHandler{teamService: teamService}
}

// HandleTeamAdd создает или обновляет команду с участниками
func (h *TeamHandler) HandleTeamAdd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TeamName string              `json:"team_name"`
		Members  []models.TeamMember `json:"members"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	if err := h.teamService.CreateTeam(req.TeamName, req.Members); err != nil {
		if svcErr, ok := err.(*service.ServiceError); ok {
			WriteError(w, http.StatusBadRequest, svcErr.Code, svcErr.Message)
			return
		}
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create team")
		return
	}

	team := &models.Team{
		TeamName: req.TeamName,
		Members:  req.Members,
	}

	WriteJSON(w, http.StatusCreated, map[string]interface{}{"team": team})
}

// HandleTeamGet получает команду с её участниками
func (h *TeamHandler) HandleTeamGet(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "team_name is required")
		return
	}

	team, err := h.teamService.GetTeam(teamName)
	if err != nil {
		if svcErr, ok := err.(*service.ServiceError); ok {
			statusCode := http.StatusNotFound
			if svcErr.Code == "TEAM_EXISTS" {
				statusCode = http.StatusBadRequest
			}
			WriteError(w, statusCode, svcErr.Code, svcErr.Message)
			return
		}
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "database error")
		return
	}

	WriteJSON(w, http.StatusOK, team)
}



package handlers

import (
	"net/http"

	"github.com/avito/pr-reviewer-service/service"
)

type StatsHandler struct {
	statsService service.StatsService
}

func NewStatsHandler(statsService service.StatsService) *StatsHandler {
	return &StatsHandler{statsService: statsService}
}

// HandleGetStatistics получает статистику по PR и ревьюверам
func (h *StatsHandler) HandleGetStatistics(w http.ResponseWriter, r *http.Request) {
	stats, err := h.statsService.GetStatistics()
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to get statistics")
		return
	}

	WriteJSON(w, http.StatusOK, stats)
}


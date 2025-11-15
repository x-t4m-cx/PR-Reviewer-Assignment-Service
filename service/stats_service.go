package service

import (
	"github.com/avito/pr-reviewer-service/models"
	"github.com/avito/pr-reviewer-service/repository"
)

// statsService реализует интерфейс StatsService
type statsService struct {
	repo repository.Repository
}

// NewStatsService создает новый сервис для работы со статистикой
func NewStatsService(repo repository.Repository) StatsService {
	return &statsService{repo: repo}
}

// GetStatistics получает статистику по PR и ревьюверам
func (s *statsService) GetStatistics() (*models.Statistics, error) {
	return s.repo.GetStatistics()
}


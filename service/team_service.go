package service

import (
	"github.com/avito/pr-reviewer-service/models"
	"github.com/avito/pr-reviewer-service/repository"
)

// teamService реализует интерфейс TeamService
type teamService struct {
	repo repository.Repository
}

// NewTeamService создает новый сервис для работы с командами
func NewTeamService(repo repository.Repository) TeamService {
	return &teamService{repo: repo}
}

// CreateTeam создает команду с участниками
func (s *teamService) CreateTeam(teamName string, members []models.TeamMember) error {
	// Проверка существования команды
	exists, err := s.repo.TeamExists(teamName)
	if err != nil {
		return err
	}
	if exists {
		return ErrTeamExists
	}

	// Создание команды
	if err := s.repo.CreateTeam(teamName); err != nil {
		return err
	}

	// Создание/обновление пользователей
	for _, member := range members {
		if err := s.repo.CreateOrUpdateUser(member.UserID, member.Username, teamName, member.IsActive); err != nil {
			return err
		}
	}

	return nil
}

// GetTeam получает команду с её участниками
func (s *teamService) GetTeam(teamName string) (*models.Team, error) {
	team, err := s.repo.GetTeamByName(teamName)
	if err != nil {
		return nil, err
	}
	if team == nil || len(team.Members) == 0 {
		return nil, ErrUserNotFound // Используется тот же код ошибки для согласованности
	}
	return team, nil
}

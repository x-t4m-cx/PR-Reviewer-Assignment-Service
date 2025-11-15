package service

import (
	"github.com/avito/pr-reviewer-service/models"
)

// TeamService определяет интерфейс для работы с командами
type TeamService interface {
	CreateTeam(teamName string, members []models.TeamMember) error
	GetTeam(teamName string) (*models.Team, error)
}

// UserService определяет интерфейс для работы с пользователями
type UserService interface {
	SetUserActiveStatus(userID string, isActive bool) (*models.User, error)
	GetUserReviews(userID string) ([]models.PullRequestShort, error)
}

// ReviewerService определяет интерфейс для работы с ревьюверами и PR
type ReviewerService interface {
	SelectRandomReviewers(candidates []string, n int) []string
	AssignReviewersToPR(prID, authorID string) error
	ReassignReviewer(prID, oldReviewerID string) (string, error)
	CreatePR(prID, prName, authorID string) (*models.PullRequest, error)
	MergePR(prID string) (*models.PullRequest, error)
}

// StatsService определяет интерфейс для работы со статистикой
type StatsService interface {
	GetStatistics() (*models.Statistics, error)
}


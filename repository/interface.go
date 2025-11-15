package repository

import (
	"database/sql"
	"time"

	"github.com/avito/pr-reviewer-service/models"
)

// Repository определяет интерфейс для работы с данными
type Repository interface {
	// Пользователи
	GetUserByID(userID string) (*models.User, error)
	UpdateUserActiveStatus(userID string, isActive bool) error

	// Команды
	GetTeamByName(teamName string) (*models.Team, error)
	TeamExists(teamName string) (bool, error)
	CreateTeam(teamName string) error
	CreateOrUpdateUser(userID, username, teamName string, isActive bool) error
	GetActiveTeamMembers(teamName string, excludeUserID string) ([]string, error)

	// Pull Requests
	GetPRByID(prID string) (*models.PullRequest, error)
	CreatePR(prID, prName, authorID string, createdAt time.Time) error
	MergePR(prID string, mergedAt time.Time) error
	GetPRsByReviewer(userID string) ([]models.PullRequestShort, error)

	// Ревьюверы
	AssignReviewer(prID, userID string) error
	RemoveReviewer(prID, userID string) error

	// Статистика
	GetStatistics() (*models.Statistics, error)

	// Транзакции
	BeginTx() (*sql.Tx, error)
}

package service

import (
	"github.com/avito/pr-reviewer-service/models"
	"github.com/avito/pr-reviewer-service/repository"
)

// userService реализует интерфейс UserService
type userService struct {
	repo repository.Repository
}

// NewUserService создает новый сервис для работы с пользователями
func NewUserService(repo repository.Repository) UserService {
	return &userService{repo: repo}
}

// SetUserActiveStatus обновляет статус активности пользователя
func (s *userService) SetUserActiveStatus(userID string, isActive bool) (*models.User, error) {
	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	if err := s.repo.UpdateUserActiveStatus(userID, isActive); err != nil {
		return nil, err
	}

	user.IsActive = isActive
	return user, nil
}

// GetUserReviews получает PR'ы, где пользователь назначен ревьювером
func (s *userService) GetUserReviews(userID string) ([]models.PullRequestShort, error) {
	// Проверка существования пользователя
	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	return s.repo.GetPRsByReviewer(userID)
}



package service

import (
	"math/rand"
	"time"

	"github.com/avito/pr-reviewer-service/models"
	"github.com/avito/pr-reviewer-service/repository"
)

// reviewerService реализует интерфейс ReviewerService
type reviewerService struct {
	repo repository.Repository
}

// NewReviewerService создает новый сервис для работы с ревьюверами
func NewReviewerService(repo repository.Repository) ReviewerService {
	return &reviewerService{repo: repo}
}

// SelectRandomReviewers выбирает до n случайных ревьюверов из кандидатов
func (s *reviewerService) SelectRandomReviewers(candidates []string, n int) []string {
	if len(candidates) == 0 {
		return []string{}
	}

	if len(candidates) <= n {
		return candidates
	}

	selected := make([]string, 0, n)
	used := make(map[int]bool)

	for len(selected) < n && len(selected) < len(candidates) {
		idx := rand.Intn(len(candidates))
		if !used[idx] {
			selected = append(selected, candidates[idx])
			used[idx] = true
		}
	}

	return selected
}

// AssignReviewersToPR назначает до 2 активных ревьюверов из команды автора
func (s *reviewerService) AssignReviewersToPR(prID, authorID string) error {
	author, err := s.repo.GetUserByID(authorID)
	if err != nil {
		return err
	}
	if author == nil {
		return ErrUserNotFound
	}

	candidates, err := s.repo.GetActiveTeamMembers(author.TeamName, authorID)
	if err != nil {
		return err
	}

	selectedReviewers := s.SelectRandomReviewers(candidates, 2)

	for _, reviewerID := range selectedReviewers {
		if err := s.repo.AssignReviewer(prID, reviewerID); err != nil {
			return err
		}
	}

	return nil
}

// ReassignReviewer заменяет одного ревьювера на другого из той же команды
func (s *reviewerService) ReassignReviewer(prID, oldReviewerID string) (string, error) {
	pr, err := s.repo.GetPRByID(prID)
	if err != nil {
		return "", err
	}
	if pr == nil {
		return "", ErrPRNotFound
	}

	if pr.Status == "MERGED" {
		return "", ErrPRMerged
	}

	// Проверка назначения старого ревьювера
	found := false
	for _, reviewerID := range pr.AssignedReviewers {
		if reviewerID == oldReviewerID {
			found = true
			break
		}
	}
	if !found {
		return "", ErrReviewerNotAssigned
	}

	// Получение команды старого ревьювера
	oldReviewer, err := s.repo.GetUserByID(oldReviewerID)
	if err != nil {
		return "", err
	}
	if oldReviewer == nil {
		return "", ErrUserNotFound
	}

	// Получение кандидатов из команды старого ревьювера
	candidates, err := s.repo.GetActiveTeamMembers(oldReviewer.TeamName, oldReviewerID)
	if err != nil {
		return "", err
	}

	if len(candidates) == 0 {
		return "", ErrNoCandidate
	}

	// Выбор случайного кандидата
	newReviewerID := candidates[rand.Intn(len(candidates))]

	// Удаление старого ревьювера и добавление нового
	if err := s.repo.RemoveReviewer(prID, oldReviewerID); err != nil {
		return "", err
	}

	if err := s.repo.AssignReviewer(prID, newReviewerID); err != nil {
		return "", err
	}

	return newReviewerID, nil
}

// CreatePR создает PR и назначает ревьюверов
func (s *reviewerService) CreatePR(prID, prName, authorID string) (*models.PullRequest, error) {
	author, err := s.repo.GetUserByID(authorID)
	if err != nil {
		return nil, err
	}
	if author == nil {
		return nil, ErrUserNotFound
	}

	// Получение кандидатов
	candidates, err := s.repo.GetActiveTeamMembers(author.TeamName, authorID)
	if err != nil {
		return nil, err
	}

	selectedReviewers := s.SelectRandomReviewers(candidates, 2)

	// Создание PR и назначение ревьюверов
	now := time.Now()
	if err := s.repo.CreatePR(prID, prName, authorID, now); err != nil {
		return nil, err
	}

	// Назначение ревьюверов
	for _, reviewerID := range selectedReviewers {
		if err := s.repo.AssignReviewer(prID, reviewerID); err != nil {
			return nil, err
		}
	}

	pr := &models.PullRequest{
		PullRequestID:     prID,
		PullRequestName:   prName,
		AuthorID:          authorID,
		Status:            "OPEN",
		AssignedReviewers: selectedReviewers,
		CreatedAt:         &now,
	}

	return pr, nil
}

// MergePR помечает PR как объединенный (идемпотентная операция)
func (s *reviewerService) MergePR(prID string) (*models.PullRequest, error) {
	pr, err := s.repo.GetPRByID(prID)
	if err != nil {
		return nil, err
	}
	if pr == nil {
		return nil, ErrPRNotFound
	}

	// Если уже объединен, возвращаем текущее состояние (идемпотентность)
	if pr.Status == "MERGED" {
		return pr, nil
	}

	now := time.Now()
	if err := s.repo.MergePR(prID, now); err != nil {
		return nil, err
	}

	pr.Status = "MERGED"
	pr.MergedAt = &now
	return pr, nil
}

// Ошибки
var (
	ErrUserNotFound        = &ServiceError{Code: "NOT_FOUND", Message: "resource not found"}
	ErrPRNotFound          = &ServiceError{Code: "NOT_FOUND", Message: "resource not found"}
	ErrPRMerged            = &ServiceError{Code: "PR_MERGED", Message: "cannot reassign on merged PR"}
	ErrReviewerNotAssigned = &ServiceError{Code: "NOT_ASSIGNED", Message: "reviewer is not assigned to this PR"}
	ErrNoCandidate         = &ServiceError{Code: "NO_CANDIDATE", Message: "no active replacement candidate in team"}
	ErrTeamExists          = &ServiceError{Code: "TEAM_EXISTS", Message: "team_name already exists"}
	ErrPRExists            = &ServiceError{Code: "PR_EXISTS", Message: "PR id already exists"}
)

type ServiceError struct {
	Code    string
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}


package repository

import (
	"database/sql"
	"time"

	"github.com/avito/pr-reviewer-service/models"
)

// PostgresRepository реализует интерфейс Repository для PostgreSQL
type PostgresRepository struct {
	DB *sql.DB
}

// NewRepository создает новую реализацию репозитория для PostgreSQL
func NewRepository(db *sql.DB) Repository {
	return &PostgresRepository{DB: db}
}

func (r *PostgresRepository) GetUserByID(userID string) (*models.User, error) {
	var user models.User
	err := r.DB.QueryRow(
		"SELECT user_id, username, team_name, is_active FROM users WHERE user_id = $1",
		userID,
	).Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *PostgresRepository) GetTeamByName(teamName string) (*models.Team, error) {
	rows, err := r.DB.Query(
		"SELECT user_id, username, is_active FROM users WHERE team_name = $1 ORDER BY user_id",
		teamName,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	team := &models.Team{TeamName: teamName, Members: []models.TeamMember{}}
	for rows.Next() {
		var member models.TeamMember
		if err := rows.Scan(&member.UserID, &member.Username, &member.IsActive); err != nil {
			return nil, err
		}
		team.Members = append(team.Members, member)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return team, nil
}

func (r *PostgresRepository) TeamExists(teamName string) (bool, error) {
	var exists bool
	err := r.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)", teamName).Scan(&exists)
	return exists, err
}

func (r *PostgresRepository) CreateTeam(teamName string) error {
	_, err := r.DB.Exec("INSERT INTO teams (team_name) VALUES ($1)", teamName)
	return err
}

func (r *PostgresRepository) CreateOrUpdateUser(userID, username, teamName string, isActive bool) error {
	_, err := r.DB.Exec(
		`INSERT INTO users (user_id, username, team_name, is_active)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id) DO UPDATE SET
		 username = EXCLUDED.username,
		 team_name = EXCLUDED.team_name,
		 is_active = EXCLUDED.is_active`,
		userID, username, teamName, isActive,
	)
	return err
}

func (r *PostgresRepository) UpdateUserActiveStatus(userID string, isActive bool) error {
	_, err := r.DB.Exec(
		"UPDATE users SET is_active = $1 WHERE user_id = $2",
		isActive, userID,
	)
	return err
}

func (r *PostgresRepository) GetPRByID(prID string) (*models.PullRequest, error) {
	var pr models.PullRequest
	var createdAt, mergedAt sql.NullTime

	err := r.DB.QueryRow(
		`SELECT pull_request_id, pull_request_name, author_id, status, created_at, merged_at
		 FROM pull_requests WHERE pull_request_id = $1`,
		prID,
	).Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, &createdAt, &mergedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if createdAt.Valid {
		pr.CreatedAt = &createdAt.Time
	}
	if mergedAt.Valid {
		pr.MergedAt = &mergedAt.Time
	}

	// Получение назначенных ревьюверов
	reviewerRows, err := r.DB.Query(
		"SELECT user_id FROM pr_reviewers WHERE pull_request_id = $1 ORDER BY user_id",
		prID,
	)
	if err != nil {
		return nil, err
	}
	defer reviewerRows.Close()

	pr.AssignedReviewers = []string{}
	for reviewerRows.Next() {
		var reviewerID string
		if err := reviewerRows.Scan(&reviewerID); err != nil {
			return nil, err
		}
		pr.AssignedReviewers = append(pr.AssignedReviewers, reviewerID)
	}

	return &pr, nil
}

func (r *PostgresRepository) CreatePR(prID, prName, authorID string, createdAt time.Time) error {
	_, err := r.DB.Exec(
		`INSERT INTO pull_requests (pull_request_id, pull_request_name, author_id, status, created_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		prID, prName, authorID, "OPEN", createdAt,
	)
	return err
}

func (r *PostgresRepository) AssignReviewer(prID, userID string) error {
	_, err := r.DB.Exec(
		"INSERT INTO pr_reviewers (pull_request_id, user_id) VALUES ($1, $2)",
		prID, userID,
	)
	return err
}

func (r *PostgresRepository) MergePR(prID string, mergedAt time.Time) error {
	_, err := r.DB.Exec(
		"UPDATE pull_requests SET status = $1, merged_at = $2 WHERE pull_request_id = $3",
		"MERGED", mergedAt, prID,
	)
	return err
}

func (r *PostgresRepository) RemoveReviewer(prID, userID string) error {
	_, err := r.DB.Exec(
		"DELETE FROM pr_reviewers WHERE pull_request_id = $1 AND user_id = $2",
		prID, userID,
	)
	return err
}

func (r *PostgresRepository) GetActiveTeamMembers(teamName string, excludeUserID string) ([]string, error) {
	rows, err := r.DB.Query(
		"SELECT user_id FROM users WHERE team_name = $1 AND user_id != $2 AND is_active = true",
		teamName, excludeUserID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []string
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}
		members = append(members, userID)
	}

	return members, nil
}

func (r *PostgresRepository) GetPRsByReviewer(userID string) ([]models.PullRequestShort, error) {
	rows, err := r.DB.Query(
		`SELECT pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status
		 FROM pull_requests pr
		 INNER JOIN pr_reviewers prr ON pr.pull_request_id = prr.pull_request_id
		 WHERE prr.user_id = $1
		 ORDER BY pr.pull_request_id`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []models.PullRequestShort
	for rows.Next() {
		var pr models.PullRequestShort
		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status); err != nil {
			return nil, err
		}
		prs = append(prs, pr)
	}

	return prs, nil
}

func (r *PostgresRepository) BeginTx() (*sql.Tx, error) {
	return r.DB.Begin()
}

// GetStatistics получает статистику по PR и ревьюверам
func (r *PostgresRepository) GetStatistics() (*models.Statistics, error) {
	stats := &models.Statistics{}

	// Общее количество PR
	err := r.DB.QueryRow("SELECT COUNT(*) FROM pull_requests").Scan(&stats.TotalPRs)
	if err != nil {
		return nil, err
	}

	// Количество открытых PR
	err = r.DB.QueryRow("SELECT COUNT(*) FROM pull_requests WHERE status = 'OPEN'").Scan(&stats.OpenPRs)
	if err != nil {
		return nil, err
	}

	// Количество объединенных PR
	err = r.DB.QueryRow("SELECT COUNT(*) FROM pull_requests WHERE status = 'MERGED'").Scan(&stats.MergedPRs)
	if err != nil {
		return nil, err
	}

	// Количество уникальных ревьюверов
	err = r.DB.QueryRow("SELECT COUNT(DISTINCT user_id) FROM pr_reviewers").Scan(&stats.TotalReviewers)
	if err != nil {
		return nil, err
	}

	// Топ ревьюверов по количеству назначений
	rows, err := r.DB.Query(`
		SELECT u.user_id, u.username, COUNT(prr.user_id) as review_count
		FROM pr_reviewers prr
		INNER JOIN users u ON prr.user_id = u.user_id
		GROUP BY u.user_id, u.username
		ORDER BY review_count DESC
		LIMIT 10
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats.TopReviewers = []models.ReviewerStats{}
	for rows.Next() {
		var reviewer models.ReviewerStats
		if err := rows.Scan(&reviewer.UserID, &reviewer.Username, &reviewer.ReviewCount); err != nil {
			return nil, err
		}
		stats.TopReviewers = append(stats.TopReviewers, reviewer)
	}

	return stats, nil
}

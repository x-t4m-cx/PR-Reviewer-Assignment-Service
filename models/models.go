package models

import "time"

type User struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	TeamName string `json:"team_name"`
	IsActive bool   `json:"is_active"`
}

type TeamMember struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}

type Team struct {
	TeamName string       `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

type PullRequest struct {
	PullRequestID     string     `json:"pull_request_id"`
	PullRequestName   string     `json:"pull_request_name"`
	AuthorID          string     `json:"author_id"`
	Status            string     `json:"status"`
	AssignedReviewers []string   `json:"assigned_reviewers"`
	CreatedAt         *time.Time `json:"createdAt,omitempty"`
	MergedAt          *time.Time `json:"mergedAt,omitempty"`
}

type PullRequestShort struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
	Status          string `json:"status"`
}

type ReviewerStats struct {
	UserID           string `json:"user_id"`
	Username         string `json:"username"`
	ReviewCount      int    `json:"review_count"`
}

type Statistics struct {
	TotalPRs           int             `json:"total_prs"`
	OpenPRs            int             `json:"open_prs"`
	MergedPRs          int             `json:"merged_prs"`
	TotalReviewers     int             `json:"total_reviewers"`
	TopReviewers       []ReviewerStats `json:"top_reviewers"`
}



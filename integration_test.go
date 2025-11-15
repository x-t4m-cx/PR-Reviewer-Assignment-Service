package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/avito/pr-reviewer-service/handlers"
	"github.com/avito/pr-reviewer-service/models"
	"github.com/avito/pr-reviewer-service/repository"
	"github.com/avito/pr-reviewer-service/service"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

var testDB *sql.DB
var testRouter *mux.Router

func setupTestDB() (*sql.DB, error) {
	host := os.Getenv("TEST_DB_HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("TEST_DB_PORT")
	if port == "" {
		port = "5432"
	}
	user := os.Getenv("TEST_DB_USER")
	if user == "" {
		user = "postgres"
	}
	password := os.Getenv("TEST_DB_PASSWORD")
	if password == "" {
		password = "postgres"
	}
	dbname := os.Getenv("TEST_DB_NAME")
	if dbname == "" {
		dbname = "pr_reviewer_test"
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

func setupTestRouter(db *sql.DB) *mux.Router {
	repo := repository.NewRepository(db)
	teamService := service.NewTeamService(repo)
	userService := service.NewUserService(repo)
	reviewerService := service.NewReviewerService(repo)
	statsService := service.NewStatsService(repo)

	teamHandler := handlers.NewTeamHandler(teamService)
	userHandler := handlers.NewUserHandler(userService)
	prHandler := handlers.NewPRHandler(reviewerService, repo)
	statsHandler := handlers.NewStatsHandler(statsService)

	r := mux.NewRouter()
	r.HandleFunc("/team/add", teamHandler.HandleTeamAdd).Methods("POST")
	r.HandleFunc("/team/get", teamHandler.HandleTeamGet).Methods("GET")
	r.HandleFunc("/users/setIsActive", userHandler.HandleUserSetIsActive).Methods("POST")
	r.HandleFunc("/users/getReview", userHandler.HandleUserGetReview).Methods("GET")
	r.HandleFunc("/pullRequest/create", prHandler.HandlePRCreate).Methods("POST")
	r.HandleFunc("/pullRequest/merge", prHandler.HandlePRMerge).Methods("POST")
	r.HandleFunc("/pullRequest/reassign", prHandler.HandlePRReassign).Methods("POST")
	r.HandleFunc("/stats", statsHandler.HandleGetStatistics).Methods("GET")

	return r
}

func cleanupDB(db *sql.DB) {
	db.Exec("DELETE FROM pr_reviewers")
	db.Exec("DELETE FROM pull_requests")
	db.Exec("DELETE FROM users")
	db.Exec("DELETE FROM teams")
}

func TestMain(m *testing.M) {
	var err error
	testDB, err = setupTestDB()
	if err != nil {
		fmt.Printf("Failed to connect to test database: %v\n", err)
		fmt.Println("Skipping integration tests. Set TEST_DB_* environment variables to run tests.")
		os.Exit(0)
	}
	defer testDB.Close()

	testRouter = setupTestRouter(testDB)

	code := m.Run()
	os.Exit(code)
}

func TestCreateTeamAndPR(t *testing.T) {
	cleanupDB(testDB)

	// Создание команды
	teamData := map[string]interface{}{
		"team_name": "test-team",
		"members": []map[string]interface{}{
			{"user_id": "u1", "username": "Alice", "is_active": true},
			{"user_id": "u2", "username": "Bob", "is_active": true},
			{"user_id": "u3", "username": "Charlie", "is_active": true},
		},
	}
	body, _ := json.Marshal(teamData)
	req := httptest.NewRequest("POST", "/team/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d. Body: %s", w.Code, w.Body.String())
	}

	// Создание PR
	prData := map[string]string{
		"pull_request_id":   "pr-1",
		"pull_request_name": "Test PR",
		"author_id":         "u1",
	}
	body, _ = json.Marshal(prData)
	req = httptest.NewRequest("POST", "/pullRequest/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d. Body: %s", w.Code, w.Body.String())
	}

	var prResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &prResponse)
	pr := prResponse["pr"].(map[string]interface{})
	reviewers := pr["assigned_reviewers"].([]interface{})

	if len(reviewers) == 0 {
		t.Error("Expected at least one reviewer to be assigned")
	}

	// Проверка, что автор не назначен ревьювером
	for _, reviewer := range reviewers {
		if reviewer.(string) == "u1" {
			t.Error("Author should not be assigned as reviewer")
		}
	}
}

func TestGetUserReviews(t *testing.T) {
	cleanupDB(testDB)

	// Создание команды
	teamData := map[string]interface{}{
		"team_name": "test-team",
		"members": []map[string]interface{}{
			{"user_id": "u1", "username": "Alice", "is_active": true},
			{"user_id": "u2", "username": "Bob", "is_active": true},
		},
	}
	body, _ := json.Marshal(teamData)
	req := httptest.NewRequest("POST", "/team/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	// Создание PR
	prData := map[string]string{
		"pull_request_id":   "pr-1",
		"pull_request_name": "Test PR",
		"author_id":         "u1",
	}
	body, _ = json.Marshal(prData)
	req = httptest.NewRequest("POST", "/pullRequest/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	// Получение PR'ов пользователя u2
	req = httptest.NewRequest("GET", "/users/getReview?user_id=u2", nil)
	w = httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	prs := response["pull_requests"].([]interface{})

	if len(prs) == 0 {
		t.Error("Expected at least one PR for user u2")
	}
}

func TestMergePR(t *testing.T) {
	cleanupDB(testDB)

	// Создание команды
	teamData := map[string]interface{}{
		"team_name": "test-team",
		"members": []map[string]interface{}{
			{"user_id": "u1", "username": "Alice", "is_active": true},
			{"user_id": "u2", "username": "Bob", "is_active": true},
		},
	}
	body, _ := json.Marshal(teamData)
	req := httptest.NewRequest("POST", "/team/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	// Создание PR
	prData := map[string]string{
		"pull_request_id":   "pr-1",
		"pull_request_name": "Test PR",
		"author_id":         "u1",
	}
	body, _ = json.Marshal(prData)
	req = httptest.NewRequest("POST", "/pullRequest/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	// Объединение PR
	mergeData := map[string]string{
		"pull_request_id": "pr-1",
	}
	body, _ = json.Marshal(mergeData)
	req = httptest.NewRequest("POST", "/pullRequest/merge", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var prResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &prResponse)
	pr := prResponse["pr"].(map[string]interface{})

	if pr["status"].(string) != "MERGED" {
		t.Error("Expected PR status to be MERGED")
	}

	// Проверка идемпотентности - повторный merge
	req = httptest.NewRequest("POST", "/pullRequest/merge", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200 on second merge (idempotent), got %d", w.Code)
	}
}

func TestReassignReviewer(t *testing.T) {
	cleanupDB(testDB)

	// Создание команды
	teamData := map[string]interface{}{
		"team_name": "test-team",
		"members": []map[string]interface{}{
			{"user_id": "u1", "username": "Alice", "is_active": true},
			{"user_id": "u2", "username": "Bob", "is_active": true},
			{"user_id": "u3", "username": "Charlie", "is_active": true},
		},
	}
	body, _ := json.Marshal(teamData)
	req := httptest.NewRequest("POST", "/team/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	// Создание PR
	prData := map[string]string{
		"pull_request_id":   "pr-1",
		"pull_request_name": "Test PR",
		"author_id":         "u1",
	}
	body, _ = json.Marshal(prData)
	req = httptest.NewRequest("POST", "/pullRequest/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	// Переназначение ревьювера
	reassignData := map[string]string{
		"pull_request_id": "pr-1",
		"old_reviewer_id": "u2",
	}
	body, _ = json.Marshal(reassignData)
	req = httptest.NewRequest("POST", "/pullRequest/reassign", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	pr := response["pr"].(map[string]interface{})
	reviewers := pr["assigned_reviewers"].([]interface{})

	// Проверка, что u2 больше не в списке ревьюверов
	for _, reviewer := range reviewers {
		if reviewer.(string) == "u2" {
			t.Error("Old reviewer should not be in the list")
		}
	}
}

func TestStatistics(t *testing.T) {
	cleanupDB(testDB)

	// Создание команды
	teamData := map[string]interface{}{
		"team_name": "test-team",
		"members": []map[string]interface{}{
			{"user_id": "u1", "username": "Alice", "is_active": true},
			{"user_id": "u2", "username": "Bob", "is_active": true},
			{"user_id": "u3", "username": "Charlie", "is_active": true},
		},
	}
	body, _ := json.Marshal(teamData)
	req := httptest.NewRequest("POST", "/team/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	// Создание нескольких PR
	for i := 1; i <= 3; i++ {
		prData := map[string]string{
			"pull_request_id":   fmt.Sprintf("pr-%d", i),
			"pull_request_name": fmt.Sprintf("Test PR %d", i),
			"author_id":         "u1",
		}
		body, _ = json.Marshal(prData)
		req = httptest.NewRequest("POST", "/pullRequest/create", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w = httptest.NewRecorder()
		testRouter.ServeHTTP(w, req)
	}

	// Объединение одного PR
	mergeData := map[string]string{
		"pull_request_id": "pr-1",
	}
	body, _ = json.Marshal(mergeData)
	req = httptest.NewRequest("POST", "/pullRequest/merge", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	// Получение статистики
	req = httptest.NewRequest("GET", "/stats", nil)
	w = httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var stats models.Statistics
	json.Unmarshal(w.Body.Bytes(), &stats)

	if stats.TotalPRs != 3 {
		t.Errorf("Expected 3 total PRs, got %d", stats.TotalPRs)
	}

	if stats.OpenPRs != 2 {
		t.Errorf("Expected 2 open PRs, got %d", stats.OpenPRs)
	}

	if stats.MergedPRs != 1 {
		t.Errorf("Expected 1 merged PR, got %d", stats.MergedPRs)
	}

	if stats.TotalReviewers == 0 {
		t.Error("Expected at least one reviewer")
	}

	if len(stats.TopReviewers) == 0 {
		t.Error("Expected at least one top reviewer")
	}
}

func TestInactiveUserNotAssigned(t *testing.T) {
	cleanupDB(testDB)

	// Создание команды с неактивным пользователем
	teamData := map[string]interface{}{
		"team_name": "test-team",
		"members": []map[string]interface{}{
			{"user_id": "u1", "username": "Alice", "is_active": true},
			{"user_id": "u2", "username": "Bob", "is_active": false},
		},
	}
	body, _ := json.Marshal(teamData)
	req := httptest.NewRequest("POST", "/team/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	// Создание PR
	prData := map[string]string{
		"pull_request_id":   "pr-1",
		"pull_request_name": "Test PR",
		"author_id":         "u1",
	}
	body, _ = json.Marshal(prData)
	req = httptest.NewRequest("POST", "/pullRequest/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	var prResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &prResponse)
	pr := prResponse["pr"].(map[string]interface{})
	reviewers := pr["assigned_reviewers"].([]interface{})

	// Проверка, что неактивный пользователь не назначен
	for _, reviewer := range reviewers {
		if reviewer.(string) == "u2" {
			t.Error("Inactive user should not be assigned as reviewer")
		}
	}
}

package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/avito/pr-reviewer-service/handlers"
	"github.com/avito/pr-reviewer-service/repository"
	"github.com/avito/pr-reviewer-service/service"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

func main() {
	db, err := initDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Инициализация слоев
	repo := repository.NewRepository(db)
	teamService := service.NewTeamService(repo)
	userService := service.NewUserService(repo)
	reviewerService := service.NewReviewerService(repo)
	statsService := service.NewStatsService(repo)

	// Инициализация обработчиков
	teamHandler := handlers.NewTeamHandler(teamService)
	userHandler := handlers.NewUserHandler(userService)
	prHandler := handlers.NewPRHandler(reviewerService, repo)
	statsHandler := handlers.NewStatsHandler(statsService)

	// Настройка маршрутов
	r := mux.NewRouter()
	setupRoutes(r, teamHandler, userHandler, prHandler, statsHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func initDB() (*sql.DB, error) {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbname := getEnv("DB_NAME", "pr_reviewer")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	var db *sql.DB
	var err error

	// Ожидание готовности базы данных
	for i := 0; i < 30; i++ {
		db, err = sql.Open("postgres", dsn)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
		}
		time.Sleep(1 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func setupRoutes(r *mux.Router, teamHandler *handlers.TeamHandler, userHandler *handlers.UserHandler, prHandler *handlers.PRHandler, statsHandler *handlers.StatsHandler) {
	// Проверка здоровья сервиса
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}).Methods("GET")

	// Команды
	r.HandleFunc("/team/add", teamHandler.HandleTeamAdd).Methods("POST")
	r.HandleFunc("/team/get", teamHandler.HandleTeamGet).Methods("GET")

	// Пользователи
	r.HandleFunc("/users/setIsActive", userHandler.HandleUserSetIsActive).Methods("POST")
	r.HandleFunc("/users/getReview", userHandler.HandleUserGetReview).Methods("GET")

	// Pull Request'ы
	r.HandleFunc("/pullRequest/create", prHandler.HandlePRCreate).Methods("POST")
	r.HandleFunc("/pullRequest/merge", prHandler.HandlePRMerge).Methods("POST")
	r.HandleFunc("/pullRequest/reassign", prHandler.HandlePRReassign).Methods("POST")

	// Статистика
	r.HandleFunc("/stats", statsHandler.HandleGetStatistics).Methods("GET")
}

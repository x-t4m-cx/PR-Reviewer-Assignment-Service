# PR Reviewer Assignment Service

Микросервис для автоматического назначения ревьюверов на Pull Request'ы. Сервис позволяет управлять командами, пользователями и автоматически назначает ревьюверов из команды автора PR.

## Технологии

- **Язык**: Go 1.21+
- **База данных**: PostgreSQL 15
- **HTTP роутер**: Gorilla Mux
- **Миграции**: golang-migrate
- **Контейнеризация**: Docker & Docker Compose

## Архитектура

Проект организован по слоям:

```
.
├── handlers/          # HTTP контроллеры (обработчики запросов)
│   ├── team_handler.go
│   ├── user_handler.go
│   ├── pr_handler.go
│   └── utils.go
├── service/           # Бизнес-логика
│   ├── team_service.go
│   ├── user_service.go
│   └── reviewer_service.go
├── repository/        # Слой доступа к данным
│   └── repository.go
├── models/            # Модели данных
│   └── models.go
├── migrations/        # SQL миграции
│   ├── 001_initial_schema.up.sql
│   └── 001_initial_schema.down.sql
└── main.go           # Точка входа
```

## Требования

- Go 1.21 или выше
- Docker и Docker Compose (для запуска через Docker)
- PostgreSQL 15+ (для локального запуска)

## Быстрый старт

### Запуск через Docker Compose (рекомендуется)

Самый простой способ запустить сервис:

```bash
# Запустить все сервисы (приложение + PostgreSQL)
docker-compose up

# Или в фоновом режиме
docker-compose up -d

# Просмотр логов
docker-compose logs -f

# Остановка сервисов
docker-compose down
```

Сервис будет доступен на `http://localhost:8080`

Миграции базы данных применяются автоматически при старте контейнера.

### Локальный запуск

1. **Установите зависимости:**

```bash
go mod download
```

2. **Запустите PostgreSQL:**

```bash
# Через Docker
docker run -d \
  --name pr-reviewer-db \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=pr_reviewer \
  -p 5432:5432 \
  postgres:15-alpine
```

3. **Примените миграции:**

```bash
# Установите golang-migrate
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Примените миграции
migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/pr_reviewer?sslmode=disable" up
```

4. **Настройте переменные окружения (опционально):**

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=pr_reviewer
export PORT=8080
```

5. **Запустите приложение:**

```bash
# Запуск напрямую
go run .

# Или соберите и запустите
go build -o pr-reviewer-service .
./pr-reviewer-service
```

## API Endpoints

### Health Check

```http
GET /health
```

### Команды (Teams)

#### Создать команду
```http
POST /team/add
Content-Type: application/json

{
  "team_name": "backend",
  "members": [
    {
      "user_id": "u1",
      "username": "Alice",
      "is_active": true
    },
    {
      "user_id": "u2",
      "username": "Bob",
      "is_active": true
    }
  ]
}
```

#### Получить команду
```http
GET /team/get?team_name=backend
```

### Пользователи (Users)

#### Установить активность пользователя
```http
POST /users/setIsActive
Content-Type: application/json

{
  "user_id": "u2",
  "is_active": false
}
```

#### Получить PR'ы пользователя
```http
GET /users/getReview?user_id=u2
```

### Pull Requests

#### Создать PR
```http
POST /pullRequest/create
Content-Type: application/json

{
  "pull_request_id": "pr-1001",
  "pull_request_name": "Add search",
  "author_id": "u1"
}
```

Автоматически назначаются до 2 активных ревьюверов из команды автора.

#### Объединить PR
```http
POST /pullRequest/merge
Content-Type: application/json

{
  "pull_request_id": "pr-1001"
}
```

Операция идемпотентна - повторный вызов не приводит к ошибке.

#### Переназначить ревьювера
```http
POST /pullRequest/reassign
Content-Type: application/json

{
  "pull_request_id": "pr-1001",
  "old_reviewer_id": "u2"
}
```

### Статистика

#### Получить статистику
```http
GET /stats
```

Возвращает:
- Общее количество PR
- Количество открытых PR
- Количество объединенных PR
- Общее количество уникальных ревьюверов
- Топ-10 ревьюверов по количеству назначений

Пример ответа:
```json
{
  "total_prs": 10,
  "open_prs": 7,
  "merged_prs": 3,
  "total_reviewers": 5,
  "top_reviewers": [
    {
      "user_id": "u2",
      "username": "Bob",
      "review_count": 8
    },
    {
      "user_id": "u3",
      "username": "Charlie",
      "review_count": 5
    }
  ]
}
```

## Примеры использования

### Создание команды и PR

```bash
# 1. Создать команду
curl -X POST http://localhost:8080/team/add \
  -H "Content-Type: application/json" \
  -d '{
    "team_name": "backend",
    "members": [
      {"user_id": "u1", "username": "Alice", "is_active": true},
      {"user_id": "u2", "username": "Bob", "is_active": true},
      {"user_id": "u3", "username": "Charlie", "is_active": true}
    ]
  }'

# 2. Создать PR (автоматически назначатся ревьюверы)
curl -X POST http://localhost:8080/pullRequest/create \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001",
    "pull_request_name": "Add search feature",
    "author_id": "u1"
  }'

# 3. Получить PR'ы пользователя
curl http://localhost:8080/users/getReview?user_id=u2

# 4. Объединить PR
curl -X POST http://localhost:8080/pullRequest/merge \
  -H "Content-Type: application/json" \
  -d '{"pull_request_id": "pr-1001"}'
```

## Бизнес-логика

- При создании PR автоматически назначаются до 2 активных ревьюверов из команды автора (исключая самого автора)
- Если доступных кандидатов меньше двух, назначается доступное количество (0 или 1)
- Пользователи с `is_active = false` не назначаются на ревью
- После объединения PR (MERGED) изменение списка ревьюверов запрещено
- При переназначении новый ревьювер выбирается случайно из команды заменяемого ревьювера
- Операция merge идемпотентна

## Структура базы данных

- `teams` - команды
- `users` - пользователи
- `pull_requests` - Pull Request'ы
- `pr_reviewers` - связь PR и ревьюверов (many-to-many)

## Переменные окружения

| Переменная | Описание | Значение по умолчанию |
|------------|----------|----------------------|
| `PORT` | Порт HTTP сервера | `8080` |
| `DB_HOST` | Хост PostgreSQL | `localhost` |
| `DB_PORT` | Порт PostgreSQL | `5432` |
| `DB_USER` | Пользователь БД | `postgres` |
| `DB_PASSWORD` | Пароль БД | `postgres` |
| `DB_NAME` | Имя базы данных | `pr_reviewer` |

## Разработка

### Форматирование кода

```bash
go fmt ./...
```

### Проверка кода

```bash
go vet ./...
```

### Тестирование

```bash
# Запуск всех тестов
go test -v ./...

# Запуск интеграционных тестов (требуется тестовая БД)
# Настройте переменные окружения:
export TEST_DB_HOST=localhost
export TEST_DB_PORT=5432
export TEST_DB_USER=postgres
export TEST_DB_PASSWORD=postgres
export TEST_DB_NAME=pr_reviewer_test

# Создайте тестовую БД и примените миграции
createdb pr_reviewer_test
migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/pr_reviewer_test?sslmode=disable" up

# Запустите тесты
go test -v ./...
```

**Примечание:** Если тестовая БД недоступна, интеграционные тесты будут пропущены автоматически.

### Очистка

```bash
# Удалить скомпилированные файлы
rm -f pr-reviewer-service pr-reviewer-service.exe

# Полная очистка Docker
docker-compose down -v --rmi all
```

### Полезные команды Docker

```bash
# Собрать Docker образ
docker-compose build

# Запустить сервисы
docker-compose up -d

# Просмотр логов
docker-compose logs -f

# Остановить сервисы
docker-compose down

# Перезапустить сервисы
docker-compose restart
```

## Производительность

- **RPS**: 5 запросов в секунду
- **SLI времени ответа**: 300 мс
- **SLI успешности**: 99.9%
- **Объем данных**: до 20 команд, до 200 пользователей

## Лицензия

Этот проект создан в рамках тестового задания.


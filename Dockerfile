FROM golang:1.21-alpine AS builder

WORKDIR /app

# Установка инструмента migrate (версия, совместимая с Go 1.21+)
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.17.0

# Копирование go mod файлов
COPY go.mod go.sum* ./
RUN go mod download

# Копирование исходного кода
COPY . .

# Сборка приложения
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/pr-reviewer-service .

FROM alpine:latest

RUN apk --no-cache add ca-certificates postgresql-client

WORKDIR /app

# Копирование бинарного файла из builder
COPY --from=builder /app/pr-reviewer-service .
COPY --from=builder /go/bin/migrate /usr/local/bin/migrate
COPY --from=builder /app/migrations ./migrations

# Копирование скрипта миграций
COPY docker-entrypoint.sh .
RUN chmod +x docker-entrypoint.sh

EXPOSE 8080

ENTRYPOINT ["./docker-entrypoint.sh"]
CMD ["./pr-reviewer-service"]


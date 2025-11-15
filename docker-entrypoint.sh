#!/bin/sh

set -e

echo "Waiting for PostgreSQL to be ready..."

# Ожидание готовности PostgreSQL
until pg_isready -h "$DB_HOST" -p "${DB_PORT:-5432}" -U "$DB_USER"; do
  echo "PostgreSQL is unavailable - sleeping"
  sleep 1
done

echo "PostgreSQL is ready!"

# Запуск миграций
echo "Running database migrations..."
migrate -path ./migrations -database "postgres://$DB_USER:$DB_PASSWORD@$DB_HOST:${DB_PORT:-5432}/$DB_NAME?sslmode=disable" up

echo "Migrations completed!"

# Выполнение основной команды
exec "$@"


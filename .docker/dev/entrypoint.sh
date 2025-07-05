#!/bin/sh
set -e

USER=${USER:-1000}
GROUP=${GROUP:-1000}

# Создаём группу, если ещё нет
if ! getent group appgroup >/dev/null 2>&1; then
  addgroup --gid "$GROUP" appgroup
fi

# Создаём пользователя, если ещё нет
if ! id appuser >/dev/null 2>&1; then
  adduser --disabled-password --gecos "" --uid "$USER" --gid "$GROUP" appuser
fi

# Меняем владельца директорий
chown -R appuser:appgroup /app /go/pkg/mod

echo "⏳ Waiting for Postgres ($DB_HOST:$DB_PORT)..."

until PGPASSWORD=$DB_PASSWORD psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c '\q' >/dev/null 2>&1; do
  echo "⏳ Postgres not ready yet. Retrying in 2 seconds..."
  sleep 2
done

echo "✅ Postgres is ready!"

#echo "⏳ Applying migrations..."
#migrate -path db/migrations -database "postgres://$DB_USER:$DB_PASSWORD@$DB_HOST:$DB_PORT/$DB_NAME?sslmode=disable" up
#echo "✅ Migrations applied!"

echo "🚀 Starting application..."
exec "$@"
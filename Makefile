.PHONY: up upd down build

include .env

DB_URL="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable"

ENV_FILES := .env
COMPOSE_SERVICE = api
export GOFLAGS := -buildvcs=false

# Основные команды
up:
	GOFLAGS=$(GOFLAGS) docker compose up --build $(ARGS)

# Псевдоним для запуска в фоновом режиме
upd: ARGS = -d
upd: up

down:
	docker compose down --remove-orphans

build: $(ENV_FILES)
	docker compose build

# Команды миграций (без ожидания Postgres)
migrate-up:
	@echo "Running migrations up..."
	docker compose run --rm $(COMPOSE_SERVICE) migrate -path db/migrations -database "$(DB_URL)" up

migrate-down:
	@echo "Rolling back last migration..."
	docker compose run --rm $(COMPOSE_SERVICE) migrate -path db/migrations -database "$(DB_URL)" down 1

migrate-create:
ifndef NAME
	$(error NAME is not set. Usage: make migrate-create NAME=migration_name)
endif
	@echo "Creating new migration: $(NAME)"
	docker compose run --rm $(COMPOSE_SERVICE) sh -c "migrate create -ext sql -dir db/migrations -seq $(NAME)"

# Автоматическое создание .env файлов
.env: .env.example
	@[ -f $@ ] || cp $< $@ && echo "Created $@ from $<"

services/api/.env: services/api/.env.example
	@[ -f $@ ] || cp $< $@ && echo "Created $@ from $<"
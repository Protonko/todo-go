include .env
export

export PROJECT_ROOT=$(shell pwd)

env-up:
	@docker compose up -d db

env-down:
	@docker compose down db

env-cleanup:
	@read -p "Clear all env files? [y/N]: " answer; \
	if [ "$$answer" = "y" ]; then \
	  docker compose down db port-forwarder && \
	  rm -rf ${PROJECT_ROOT}/out/pgdata && \
	  echo "Env files are cleared"; \
  	else \
  	  echo "Operation is canceled"; \
  	fi

env-port-forward:
	@docker compose up -d port-forwarder

env-port-close:
	@docker compose down port-forwarder

migrate-create:
	@if [ -z "$(seq)" ]; then \
  		echo "seq is required. Example: make migrate-create seq=init"; \
	 	exit 1; \
	fi; \
	docker compose run --rm db-migrate \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(seq)"

migrate-up:
	@make migrate-action action=up

migrate-down:
	@make migrate-action action=down

migrate-action:
	@if [ -z "$(action)" ]; then \
  		echo "action is required. Example: make migrate-action action=up"; \
	 	exit 1; \
	fi; \
	docker compose run --rm db-migrate \
		-path /migrations \
		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@db:5432/${POSTGRES_DB}?sslmode=disable \
		"$(action)"

logs-cleanup:
	@read -p "Clear all log files? [y/N]: " answer; \
	if [ "$$answer" = "y" ]; then \
	  rm -rf ${PROJECT_ROOT}/out/logs && \
	  echo "Log files are cleared"; \
	else \
	  echo "Operation is canceled"; \
	fi

run:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
	export POSTGRES_HOST=localhost && \
	go mod tidy && \
	go run ${PROJECT_ROOT}/cmd/todoapp/main.go

deploy:
	@docker compose up -d --build todoapp

undeploy:
	@docker compose down todoapp

ps:
	@docker compose ps

swagger-gen:
	@docker compose run --rm swagger \
	init \
	-g cmd/todoapp/main.go \
	-o docs \
	--parseInternal \
	--parseDependency
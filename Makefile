include .env
export

DB_URL=postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=$(POSTGRES_SSLMODE)
PG_DIRECTORY=./internal/core/migrations/postgres

run:
	go run ./cmd/app/main.go

migrate-pg-up:
	migrate -path "${PG_DIRECTORY}" -database "$(DB_URL)" up

migrate-pg-down:
	migrate -path "${PG_DIRECTORY}" -database "$(DB_URL)" down 1

migrate-pg-create:
	migrate create -ext sql -dir "${PG_DIRECTORY}" $(name)

migrate-pg-force:
ifndef version
	$(error Please specify version: make migrate-pg-force version=123)
endif
	migrate -path "${PG_DIRECTORY}" -database "$(DB_URL)" force $(version)

#TODO сделать время в названии бэкапа
pg-backup:
	docker exec $(DOCKER_CONTAINER) pg_dumpall -U $(POSTGRES_USER) > backup_all.sql

pg-restore:
	 docker exec -i $(DOCKER_CONTAINER) psql -U $(POSTGRES_USER) -d postgres < backup_all.sql

#pg-restore-windows:
#	Get-Content backup_all.sql | docker exec -i $(DOCKER_CONTAINER) psql -U $(POSTGRES_USER) $(POSTGRES_DB)
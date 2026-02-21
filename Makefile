.PHONY: test migrate run docker-up docker-down

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

test:
	export SPANNER_EMULATOR_HOST=localhost:9010 && \
	export SPANNER_DSN=projects/local-project/instances/local-instance/databases/local-db && \
	go test -v ./...

migrate:
	# Note: In a real scenario, this would use a migration tool. 
	# For this project, we assume the schema is applied to the emulator.
	# We can use a small go script or gcloud if available.
	@echo "Applying migrations to Spanner emulator..."
	@export SPANNER_EMULATOR_HOST=localhost:9010 && \
	go run cmd/migrate/main.go

run:
	export SPANNER_EMULATOR_HOST=localhost:9010 && \
	export SPANNER_DSN=projects/local-project/instances/local-instance/databases/local-db && \
	go run cmd/server/main.go

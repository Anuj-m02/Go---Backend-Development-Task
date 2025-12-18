.PHONY: build run test clean docker-up docker-down migrate

# Build the application
build:
	go build -o server ./cmd/server

# Run the application
run:
	go run cmd/server/main.go

# Run tests
test:
	go test ./...

# Run tests with coverage
test-coverage:
	go test -cover ./...

# Clean build artifacts
clean:
	rm -f server
	rm -f *.out

# Start Docker services
docker-up:
	docker-compose up -d

# Stop Docker services
docker-down:
	docker-compose down

# Stop Docker services and remove volumes
docker-clean:
	docker-compose down -v

# Rebuild and start Docker services
docker-rebuild:
	docker-compose up -d --build

# View logs
docker-logs:
	docker-compose logs -f app

# Run migrations (requires psql)
migrate:
	psql -d userdb -f db/migrations/001_create_users_table.up.sql


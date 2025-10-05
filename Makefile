.PHONY: help build run dev db-up db-down clean

help:
	@echo "Available commands:"
	@echo "  make build     - Build the application"
	@echo "  make run       - Run the application"
	@echo "  make dev       - Run in development mode (watch mode)"
	@echo "  make db-up     - Start the database"
	@echo "  make db-down   - Stop the database"
	@echo "  make clean     - Clean generated files"

build:
	@echo "Generating templ files..."
	@templ generate
	@echo "Building CSS..."
	@npm run build:css
	@echo "Building Go application..."
	@go build -o cmd/app/app cmd/app/main.go

run: build
	@./cmd/app/app

dev:
	@echo "Starting development mode..."
	@docker-compose up -d
	@echo "Waiting for database..."
	@sleep 3
	@templ generate --watch &
	@npm run watch:css &
	@air || go run cmd/app/main.go

db-up:
	@docker-compose up -d
	@echo "Database started. Waiting for it to be ready..."
	@sleep 3

db-down:
	@docker-compose down

clean:
	@rm -f cmd/app/app
	@rm -f templates/*_templ.go
	@rm -f static/css/output.css
	@echo "Cleaned generated files"

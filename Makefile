.PHONY: build run test docker-up docker-down migrate seed clean

build:
	go build -o bin/api ./cmd/api

run:
	go run ./cmd/api

test:
	go test -v -race ./...

test-coverage:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-build:
	docker-compose build

docker-logs:
	docker-compose logs -f api

migrate: docker-up
	@echo "Migrations run automatically on startup"

seed:
	@echo "Add seed script if needed"

clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

lint:
	go vet ./...
	golangci-lint run ./... 2>/dev/null || true

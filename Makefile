.PHONY: run-api run-worker build test compose-up compose-down

run-api:
	go run ./cmd/api

run-asset-worker:
	go run ./cmd/workers/asset

build:
	go build ./...

test:
	go test ./...

compose-up:
	docker compose up -d

compose-down:
	docker compose down
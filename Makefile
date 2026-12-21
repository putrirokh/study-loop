.PHONY: run test vet fmt lint tidy docker-up docker-down

run:
	go run .

test:
	go test -count=1 ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

lint:
	golangci-lint run

tidy:
	go mod tidy

docker-up:
	docker compose up --build

docker-down:
	docker compose down

.PHONY: build run clean test install tidy

build:
	go build -o procman cmd/server/main.go

run: build
	./procman

clean:
	rm -f procman procman.db
	rm -rf logs/

test:
	go test ./...

install:
	go mod tidy
	go mod download

tidy:
	go mod tidy

dev:
	go run cmd/server/main.go

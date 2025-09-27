run:
	go run ./cmd/service

build:
	go build -o bin/service ./cmd/service

tidy:
	go mod tidy



.DEFAULT_GOAL := build

.PHONY: fmt vet build clean run test

fmt:
	go fmt ./...

vet: fmt
	go vet ./...

build: vet
	go build

clean:
	@go clean
	@rm -f main

test:
	go test ./...

run:
	go run . init
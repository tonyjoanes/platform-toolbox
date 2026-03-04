.PHONY: build test clean lint

BINARY_NAME=azure-pipeline
BUILD_DIR=./bin
CMD_DIR=./cmd/azure-pipeline

build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)

test:
	go test ./...

lint:
	golangci-lint run ./...

clean:
	rm -rf $(BUILD_DIR)

tidy:
	go mod tidy

.DEFAULT_GOAL := build

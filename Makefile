# ===============================
# Makefile for Go project
# ===============================

# --- Variables ---
APP_NAME := myapp
PKG := ./...
BUILD_DIR := bin
MAIN_FILE := ./main.go
GOFILES := $(shell find . -name '*.go' -not -path "./vendor/*")
VERSION := $(shell git describe --tags --always --dirty)
BUILD_TIME := $(shell date +%Y-%m-%dT%H:%M:%S%z)
#LDFLAGS := -X 'main.Version=$(VERSION)' -X 'main.BuildTime=$(BUILD_TIME)'

# --- Default target ---
.PHONY: all
all: tidy lint test build

# --- Build the binary ---
.PHONY: build
build:
	@echo "🚧 Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_FILE)
	@echo "✅ Build done: $(BUILD_DIR)/$(APP_NAME)"

# --- Run the app ---
.PHONY: run
run:
	@echo "🏃 Running $(APP_NAME)..."
	go run $(MAIN_FILE)

# --- Run all tests ---
.PHONY: test
test:
	@echo "🧪 Running tests..."
	go test -v $(PKG)

# --- Run tests with coverage ---
.PHONY: cover
cover:

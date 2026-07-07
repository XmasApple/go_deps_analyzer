.PHONY: build run clean test

APP_NAME := go_deps_analyzer

ifeq ($(OS),Windows_NT)
	EXT := .exe
	RM := del /Q /F
else
	EXT :=
	RM := rm -f
endif

build:
	go build -o $(APP_NAME)$(EXT) ./cmd/...

run:
	go run ./cmd/... $(ARGS)

test:
	go test -v ./...

clean:
	$(RM) $(APP_NAME)$(EXT)
	go clean -cache

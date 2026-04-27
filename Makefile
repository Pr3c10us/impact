prebuild:
	@echo Environment configured.

dev: prebuild
	@air

build:
	@go build -o bin/main ./cmd

run: build
	@bin/main
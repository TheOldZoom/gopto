.PHONY: build
PLATFORMS = linux/amd64 linux/arm64 darwin/amd64 darwin/arm64
VERSION := $(shell grep 'Version = ' internal/version.go | sed 's/.*"\(.*\)".*/\1/')

build:
	@bash scripts/license.sh
	@go build -o build/gopto .
	@for p in $(PLATFORMS); do \
		os=$$(echo $$p | cut -d/ -f1); \
		arch=$$(echo $$p | cut -d/ -f2); \
		echo "Building for $$os/$$arch"; \
		mkdir -p build/$(VERSION); \
		GOOS=$$os GOARCH=$$arch go build -o build/$(VERSION)/gopto-$$os-$$arch .; \
	done

build-os:
	@bash scripts/license.sh
	@go build -o build/gopto .

install: build-os
	sudo install -m 755 build/gopto /usr/local/bin/gopto
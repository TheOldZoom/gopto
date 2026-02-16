.PHONY: build install

build:
	@bash scripts/license.sh
	@go build -o build/gopto .

install: build
	@sudo install -m 755 build/gopto /usr/local/bin/gopto
	@echo "Installed gopto to /usr/local/bin/gopto"
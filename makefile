.PHONY: build license
license:
	@bash scripts/license.sh
build: license
	go build -o build/gopto .
install: build/gopto
	install -m 755 build/gopto /usr/local/bin/gopto
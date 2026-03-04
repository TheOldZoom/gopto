.PHONY: build install build-all build-linux-amd64 build-linux-arm64 build-darwin-amd64 build-darwin-arm64 build-windows-amd64 build-windows-arm64 clean

BUILD_DIR := build

build:
	@bash scripts/license.sh
	@mkdir -p $(BUILD_DIR) && go build -o $(BUILD_DIR)/gopto .

install: build
	@sudo install -m 755 $(BUILD_DIR)/gopto /usr/local/bin/gopto
	@echo "Installed gopto to /usr/local/bin/gopto"

build-linux-amd64:
	@mkdir -p $(BUILD_DIR) && GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/gopto-linux-amd64 .
build-linux-arm64:
	@mkdir -p $(BUILD_DIR) && GOOS=linux GOARCH=arm64 go build -o $(BUILD_DIR)/gopto-linux-arm64 .

build-darwin-amd64:
	@mkdir -p $(BUILD_DIR) && GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/gopto-darwin-amd64 .
build-darwin-arm64:
	@mkdir -p $(BUILD_DIR) && GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/gopto-darwin-arm64 .

build-windows-amd64:
	@mkdir -p $(BUILD_DIR) && GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/gopto-windows-amd64.exe .
build-windows-arm64:
	@mkdir -p $(BUILD_DIR) && GOOS=windows GOARCH=arm64 go build -o $(BUILD_DIR)/gopto-windows-arm64.exe .



build-all: build-linux-amd64 build-linux-arm64 build-darwin-amd64 build-darwin-arm64 build-windows-amd64 build-windows-arm64
	@mkdir -p $(BUILD_DIR)
	@echo "Built all platforms in $(BUILD_DIR)/"

clean:
	@rm -rf $(BUILD_DIR)
	@echo "Removed $(BUILD_DIR)/"
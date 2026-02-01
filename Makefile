# AirRelay Makefile
# 用于构建跨平台的 AirRelay 应用

.PHONY: all build clean test fmt vet lint docker-build help

# 项目变量
BINARY_NAME=airrelay
GO_FILES=$(shell find . -name "*.go" -not -path "./vendor/*")
BUILD_DIR=build
VERSION ?= $(shell git describe --tags --always --dirty="-dev")
COMMIT_HASH ?= $(shell git rev-parse --short HEAD)
BUILD_TIME ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# Go 编译参数
LDFLAGS=-ldflags "-X main.version=$(VERSION) -X main.commitHash=$(COMMIT_HASH) -X main.buildTime=$(BUILD_TIME)"

# 默认目标
all: build

# 显示帮助信息
help:
	@echo "AirRelay Makefile"
	@echo ""
	@echo "可用目标:"
	@echo "  all            - 构建所有平台的二进制文件"
	@echo "  build          - 构建当前平台的二进制文件"
	@echo "  build-all      - 构建所有平台的二进制文件"
	@echo "  build-linux    - 构建 Linux 平台的二进制文件"
	@echo "  build-darwin   - 构建 macOS 平台的二进制文件"
	@echo "  build-windows  - 构建 Windows 平台的二进制文件"
	@echo "  test           - 运行测试"
	@echo "  fmt            - 格式化 Go 代码"
	@echo "  vet            - 运行 Go vet 检查"
	@echo "  lint           - 运行代码检查"
	@echo "  clean          - 清理构建产物"
	@echo "  install        - 安装二进制文件到 $GOPATH/bin"
	@echo "  docker-build   - 构建 Docker 镜像"
	@echo "  ffi-build      - 构建用于 Flutter FFI 的共享库"
	@echo "  help           - 显示此帮助信息"

# 构建当前平台
build:
	@echo "构建当前平台的二进制文件..."
	@mkdir -p $(BUILD_DIR)
	@cd air_relay_core && go build $(LDFLAGS) -o ../$(BUILD_DIR)/$(BINARY_NAME) cmd/main.go
	@echo "构建完成: $(BUILD_DIR)/$(BINARY_NAME)"

# 构建 Linux 平台
build-linux:
	@echo "构建 Linux 平台的二进制文件..."
	@mkdir -p $(BUILD_DIR)
	@cd air_relay_core && GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o ../$(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 cmd/main.go
	@echo "构建完成: $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64"

# 构建 macOS 平台
build-darwin:
	@echo "构建 macOS 平台的二进制文件..."
	@mkdir -p $(BUILD_DIR)
	@cd air_relay_core && GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o ../$(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 cmd/main.go
	@cd air_relay_core && GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o ../$(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 cmd/main.go
	@echo "构建完成: $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64"
	@echo "构建完成: $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64"

# 构建 Windows 平台
build-windows:
	@echo "构建 Windows 平台的二进制文件..."
	@mkdir -p $(BUILD_DIR)
	@cd air_relay_core && GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o ../$(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe cmd/main.go
	@cd air_relay_core && GOOS=windows GOARCH=386 go build $(LDFLAGS) -o ../$(BUILD_DIR)/$(BINARY_NAME)-windows-386.exe cmd/main.go
	@echo "构建完成: $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe"
	@echo "构建完成: $(BUILD_DIR)/$(BINARY_NAME)-windows-386.exe"

# 构建所有平台
build-all: build-linux build-darwin build-windows
	@echo "所有平台构建完成"

# 清理构建产物
clean:
	@echo "清理构建产物..."
	@rm -rf $(BUILD_DIR)
	@echo "清理完成"

# 运行测试
test:
	@echo "运行测试..."
	@cd air_relay_core && go test -v ./...
	@echo "测试完成"

# 格式化 Go 代码
fmt:
	@echo "格式化 Go 代码..."
	@cd air_relay_core && go fmt ./...
	@echo "格式化完成"

# 运行 Go vet 检查
vet:
	@echo "运行 Go vet 检查..."
	@cd air_relay_core && go vet ./...
	@echo "vet 检查完成"

# 安装到 $GOPATH/bin
install:
	@echo "安装到 $$GOPATH/bin..."
	@cd air_relay_core && go install $(LDFLAGS) cmd/main.go
	@echo "安装完成"

# 运行 lint 检查 (如果已安装 golangci-lint)
lint:
	@echo "运行代码检查..."
	@if command -v golangci-lint > /dev/null; then \
		cd air_relay_core && golangci-lint run ./...; \
	else \
		echo "golangci-lint 未安装，请先安装: https://golangci-lint.run/usage/install/"; \
	fi

# 构建 Docker 镜像
docker-build:
	@echo "构建 Docker 镜像..."
	@cd air_relay_core && docker build -t airrelay:$(VERSION) .
	@echo "Docker 镜像构建完成"

# 构建用于 Flutter FFI 的共享库
ffi-build:
	@echo "构建用于 Flutter FFI 的共享库..."
	@mkdir -p air_relay_app/native
	@cd air_relay_core && go build -buildmode=c-shared -o ../air_relay_app/native/libairrelay.so $(LDFLAGS) bridge/bridge.go
	@echo "FFI 共享库构建完成: air_relay_app/native/libairrelay.so"
	@echo "头文件生成: air_relay_app/native/libairrelay.h"

# 构建 iOS 和 Android 平台的库
ffi-build-ios:
	@echo "构建 iOS 平台的库..."
	@mkdir -p air_relay_app/native
	@cd air_relay_core && go build -buildmode=c-archive -o ../air_relay_app/native/libairrelay.a $(LDFLAGS) bridge/bridge.go
	@echo "iOS 库构建完成: air_relay_app/native/libairrelay.a"

ffi-build-android:
	@echo "构建 Android 平台的库..."
	@mkdir -p air_relay_app/native/android
	@cd air_relay_core && CGO_ENABLED=1 GOOS=android GOARCH=arm64 CC=aarch64-linux-android21-clang go build -buildmode=c-shared -o ../air_relay_app/native/android/libairrelay_arm64.so $(LDFLAGS) bridge/bridge.go
	@cd air_relay_core && CGO_ENABLED=1 GOOS=android GOARCH=arm   CC=armv7a-linux-androideabi21-clang go build -buildmode=c-shared -o ../air_relay_app/native/android/libairrelay_arm.so $(LDFLAGS) bridge/bridge.go
	@cd air_relay_core && CGO_ENABLED=1 GOOS=android GOARCH=amd64 CC=x86_64-linux-android21-clang go build -buildmode=c-shared -o ../air_relay_app/native/android/libairrelay_amd64.so $(LDFLAGS) bridge/bridge.go
	@cd air_relay_core && CGO_ENABLED=1 GOOS=android GOARCH=386   CC=i686-linux-android21-clang go build -buildmode=c-shared -o ../air_relay_app/native/android/libairrelay_386.so $(LDFLAGS) bridge/bridge.go
	@echo "Android 库构建完成: air_relay_app/native/android/"

ffi-build-mobile: ffi-build-ios ffi-build-android
	@echo "移动平台库构建完成"

# 验证环境是否准备好
check-env:
	@echo "检查构建环境..."
	@which go || (echo "Go 未安装" && exit 1)
	@go version
	@echo "环境检查完成"
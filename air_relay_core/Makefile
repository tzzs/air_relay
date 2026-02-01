# Makefile for AirRelay Core cross-compilation

.PHONY: android ios desktop clean test build-all build-ios build-android build-desktop help

# 显示帮助信息
help:
	@echo "AirRelay Core Makefile"
	@echo ""
	@echo "可用目标:"
	@echo "  android        - 构建 Android 平台的绑定库"
	@echo "  ios            - 构建 iOS 平台的绑定库"
	@echo "  desktop        - 构建桌面平台的共享库"
	@echo "  build-all      - 构建所有平台的库文件"
	@echo "  build-ios      - 构建 iOS 平台的库"
	@echo "  build-android  - 构建 Android 平台的库"
	@echo "  build-desktop  - 构建桌面平台的共享库"
	@echo "  test           - 运行 Go 测试"
	@echo "  clean          - 清理构建产物"
	@echo "  help           - 显示此帮助信息"

# Build for Android
android:
	@echo "构建 Android 平台绑定库..."
	gomobile bind -v -target=android -o ../air_relay_app/android/airrelay.aar .

# Build for iOS
ios:
	@echo "构建 iOS 平台绑定库..."
	gomobile bind -v -target=ios -o ../air_relay_app/ios/AirRelay.framework .

# Build for Desktop platforms
desktop build-desktop:
	@echo "构建桌面平台共享库..."
	# Build the shared library from bridge package
	CGO_ENABLED=1 go build -buildmode=c-shared -o ../air_relay_app/native/libairrelay.so ./bridge
	@echo "Shared library built: ../air_relay_app/native/libairrelay.so"

	# Build for Linux
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -buildmode=c-shared -o ../air_relay_app/native/libairrelay_linux_amd64.so ./bridge
	@echo "Linux AMD64 库构建完成: ../air_relay_app/native/libairrelay_linux_amd64.so"

	# Build for macOS AMD64
	CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 go build -buildmode=c-shared -o ../air_relay_app/native/libairrelay_darwin_amd64.dylib ./bridge
	@echo "macOS AMD64 库构建完成: ../air_relay_app/native/libairrelay_darwin_amd64.dylib"

	# Build for macOS ARM64
	CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 go build -buildmode=c-shared -o ../air_relay_app/native/libairrelay_darwin_arm64.dylib ./bridge
	@echo "macOS ARM64 库构建完成: ../air_relay_app/native/libairrelay_darwin_arm64.dylib"

	# Build for Windows AMD64
	CGO_ENABLED=1 GOOS=windows GOARCH=amd64 go build -buildmode=c-shared -o ../air_relay_app/native/libairrelay_windows_amd64.dll ./bridge
	@echo "Windows AMD64 库构建完成: ../air_relay_app/native/libairrelay_windows_amd64.dll"

# 构建 iOS 平台库
build-ios: ios

# 构建 Android 平台库
build-android: android

# 构建所有平台
build-all: build-android build-ios build-desktop
	@echo "所有平台库构建完成"

# Clean build artifacts
clean:
	@echo "清理构建产物..."
	rm -f ../air_relay_app/native/*.so ../air_relay_app/native/*.dylib ../air_relay_app/native/*.dll
	rm -f *.so *.dylib *.dll *.h *.aar *.framework
	rm -f ../air_relay_app/android/airrelay.aar
	rm -f ../air_relay_app/ios/AirRelay.framework
	@echo "清理完成"

# Run tests
test:
	@echo "运行 Go 测试..."
	go test -v ./...
	@echo "测试完成"
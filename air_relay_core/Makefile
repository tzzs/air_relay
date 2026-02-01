# Makefile for AirRelay Core cross-compilation

.PHONY: android ios desktop clean

# Build for Android
android:
	gomobile bind -v -target=android .

# Build for iOS
ios:
	gomobile bind -v -target=ios .

# Build for Desktop platforms
desktop:
	# Build for Linux
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -buildmode=c-shared -o air_relay_linux_amd64.so ./cmd
	# Build for macOS
	CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 go build -buildmode=c-shared -o air_relay_darwin_amd64.dylib ./cmd
	CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 go build -buildmode=c-shared -o air_relay_darwin_arm64.dylib ./cmd
	# Build for Windows
	CGO_ENABLED=1 GOOS=windows GOARCH=amd64 go build -buildmode=c-shared -o air_relay_windows_amd64.dll ./cmd

# Clean build artifacts
clean:
	rm -f *.so *.dylib *.dll *.aar *.framework
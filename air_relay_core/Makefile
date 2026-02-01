# Makefile for AirRelay Core cross-compilation

.PHONY: android ios desktop clean

# Build for Android
android:
	gomobile bind -v -target=android ./air_relay_core

# Build for iOS
ios:
	gomobile bind -v -target=ios ./air_relay_core

# Build for Desktop platforms
desktop:
	# Build for Linux
	GOOS=linux GOARCH=amd64 go build -buildmode=c-shared -o air_relay_linux_amd64.so ./air_relay_core/cmd
	# Build for macOS
	GOOS=darwin GOARCH=amd64 go build -buildmode=c-shared -o air_relay_darwin_amd64.dylib ./air_relay_core/cmd
	GOOS=darwin GOARCH=arm64 go build -buildmode=c-shared -o air_relay_darwin_arm64.dylib ./air_relay_core/cmd
	# Build for Windows
	GOOS=windows GOARCH=amd64 go build -buildmode=c-shared -o air_relay_windows_amd64.dll ./air_relay_core/cmd

# Clean build artifacts
clean:
	rm -f *.so *.dylib *.dll *.aar *.framework
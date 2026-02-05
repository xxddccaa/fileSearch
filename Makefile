.PHONY: dev build build-all clean install release package

# Development
dev:
	export PATH=$$PATH:~/go/bin && wails dev

# Build application (current platform)
build:
	export PATH=$$PATH:~/go/bin && wails build

# Build for macOS (Apple Silicon)
build-darwin-arm64:
	export PATH=$$PATH:~/go/bin && wails build -platform darwin/arm64

# Build for macOS (Intel)
build-darwin-amd64:
	export PATH=$$PATH:~/go/bin && wails build -platform darwin/amd64

# Build for Windows
build-windows:
	export PATH=$$PATH:~/go/bin && wails build -platform windows/amd64

# Build for Linux
build-linux:
	export PATH=$$PATH:~/go/bin && wails build -platform linux/amd64

# Build for all platforms
build-all: build-darwin-arm64 build-darwin-amd64 build-windows build-linux
	@echo "Build complete for all platforms!"

# Package release files
package:
	@echo "Packaging release files..."
	@mkdir -p release
	@cd build/bin && \
	if [ -d fileSearch.app ]; then \
		zip -r ../../release/fileSearch-macos-arm64.zip fileSearch.app && \
		echo "✓ macOS package created"; \
	fi
	@cd build/bin && \
	if [ -f fileSearch.exe ]; then \
		zip ../../release/fileSearch-windows-amd64.zip fileSearch.exe && \
		echo "✓ Windows package created"; \
	fi
	@cd build/bin && \
	if [ -f fileSearch ] && [ ! -d fileSearch.app ]; then \
		tar -czf ../../release/fileSearch-linux-amd64.tar.gz fileSearch && \
		echo "✓ Linux package created"; \
	fi
	@echo "Packaging complete! Files are in release/ directory."

# Build and package for release
release: build-all package
	@echo "Release build complete!"

# Clean build artifacts
clean:
	rm -rf build/bin
	rm -rf frontend/dist
	rm -rf release

# Install dependencies
install:
	go mod download
	cd frontend && npm install

# Run tests
test:
	go test ./...

# Format code
fmt:
	go fmt ./...
	cd frontend && npm run format || true

# Lint code
lint:
	golangci-lint run || true
	cd frontend && npm run lint || true

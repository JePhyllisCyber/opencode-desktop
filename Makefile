.PHONY: all dev build build-win build-mac installer-win installer-mac clean frontend-deps

# Frontend dependency installation
frontend-deps:
	cd frontend && npm install

# Development mode (hot reload via Wails)
dev: frontend-deps
	wails dev

# Build Windows desktop app
build-win: frontend-deps
	wails build -clean -platform windows/amd64

# Build macOS desktop app (universal binary, requires macOS + Xcode)
build-mac: frontend-deps
	wails build -clean -platform darwin/universal

# Windows installer (requires Inno Setup)
installer-win: build-win
	"C:\Program Files (x86)\Inno Setup 6\ISCC.exe" installer/windows/setup.iss

# macOS DMG (requires create-dmg, macOS only)
installer-mac: build-mac
	bash installer/macos/create-dmg.sh

# Build all platforms
all: build-win build-mac

# Clean build artifacts
clean:
	rm -rf build/bin
	rm -rf frontend/dist
	rm -rf frontend/node_modules/.vite

# Build CLI version (original TUI, no Wails)
cli:
	go build -o autoagent-cli ./cmd/cli/

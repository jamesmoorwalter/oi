# Install 'oi' and setup shell integration
install:
	@chmod +x scripts/install.sh
	@bash scripts/install.sh

# Build binary
build:
	go build -ldflags "-X main.Version=$(git describe --tags --always --dirty 2>/dev/null || echo dev)" -o bin/oi main.go

# Run development mode
dev:
	go run main.go

# Clean install: Reset DB, Config and Re-install
clean-install:
	@echo "Cleaning up..."
	rm -rf ~/.local/share/oi
	rm -rf ~/.config/oi
	rm -f bin/oi
	@echo "Starting fresh installation..."
	just install

# Run tests
test:
	go test ./...

# Tidy dependencies (prep for release)
tidy:
	go mod tidy

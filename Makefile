.PHONY: build cli api test clean

# Build the main binary
build:
	go build -o bin/cssd-evacuate .

# Build CLI
cli:
	go build -o bin/cssd-evacuate-cli ./cmd/cli

# Build API server
api:
	go build -o bin/cssd-evacuate-api ./cmd/api

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f cssd-evacuate.exe

# Run the application
run:
	go run main.go

# Format code
fmt:
	go fmt ./...

# Vet code
vet:
	go vet ./...
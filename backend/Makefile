.PHONY: test test-coverage build run clean

# Run tests
test:
	go test ./internal/...

# Run tests with coverage and generate HTML report
test-coverage:
	go test -coverprofile=coverage_report ./internal/...
	go tool cover -html=coverage_report -o coverage.html

# Build the application
build:
	go build -o bin/server cmd/server/main.go

# Run the application
run:
	go run cmd/server/main.go

# Clean build artifacts and coverage files
clean:
	rm -rf bin/
	rm -f coverage_report coverage.html

# Install dependencies
deps:
	go mod download
	go mod tidy

# Variables
BINARY_NAME=Gofs
GO_FILES=$(shell find . -name "*.go")
TEST_SCRIPT=tests/test_unionfs.sh

.PHONY: all build clean test

# Default target
all: build

# Build the Go binary 
build: $(GO_FILES)
	@echo "Building $(BINARY_NAME)..."
	go build -o $(BINARY_NAME) ./cmd/Gofs/main.go

# Run the automated test suite provided in the spec [cite: 85, 86]
test: build
	@echo "Running test suite..."
	chmod +x $(TEST_SCRIPT)
	./$(TEST_SCRIPT)

# Remove the binary and any test artifacts 
clean:
	@echo "Cleaning up..."
	rm -f $(BINARY_NAME)
	rm -rf ./unionfs_test_env
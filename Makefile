# Variables
BINARY_NAME=Gofs
GO_FILES=$(shell find . -name "*.go")
TEST_SCRIPT=tests/test_script.sh
DOCKER_IMAGE_NAME=gofs

.PHONY: all build clean test test-docker

# Default target
all: build

# Build the Go binary 
build: $(GO_FILES)
	@echo "Building $(BINARY_NAME)..."
	go build -o $(BINARY_NAME) ./main.go

# Run the automated test suite provided in the 
test: build
	@echo "Running test suite..."
	chmod +x $(TEST_SCRIPT)
	./$(TEST_SCRIPT)

# Build the docker image and run the test suite inside the container
test-docker:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE_NAME) .
	@echo "Running test suite in Docker..."
	docker run --privileged --rm -it $(DOCKER_IMAGE_NAME) /app/tests/test_script.sh

# Remove the binary and any test artifacts 
clean:
	@echo "Cleaning up..."
	rm -f $(BINARY_NAME)
	rm -rf ./test_output
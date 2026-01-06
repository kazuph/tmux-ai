.PHONY: build install clean run test

BINARY_NAME=tmux-ai
INSTALL_PATH=$(HOME)/bin

build:
	go build -o $(BINARY_NAME) ./cmd/tmux-ai

install: build
	@mkdir -p $(INSTALL_PATH)
	cp $(BINARY_NAME) $(INSTALL_PATH)/
	@echo "Installed to $(INSTALL_PATH)/$(BINARY_NAME)"

clean:
	rm -f $(BINARY_NAME)
	go clean

run: build
	./$(BINARY_NAME)

test:
	go test -v ./...

# Build for multiple platforms
build-all:
	GOOS=darwin GOARCH=arm64 go build -o $(BINARY_NAME)-darwin-arm64 ./cmd/tmux-ai
	GOOS=darwin GOARCH=amd64 go build -o $(BINARY_NAME)-darwin-amd64 ./cmd/tmux-ai
	GOOS=linux GOARCH=amd64 go build -o $(BINARY_NAME)-linux-amd64 ./cmd/tmux-ai
	GOOS=linux GOARCH=arm64 go build -o $(BINARY_NAME)-linux-arm64 ./cmd/tmux-ai

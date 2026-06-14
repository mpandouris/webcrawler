
APP_NAME := webcrawler

all: build

.PHONY: build
build: ## build the binary from scratch and it ensures the bin folder is created
	@mkdir -p bin
	@echo "building $(APP_NAME)..."
	go build -o bin/$(APP_NAME) .


ROOT_URL=https://crawlme.monzo.com/
WORKERS=30
TIMEOUT=10s
VERBOSITY=-4 # slog's debug level

.PHONY: run
run: build ## build and run the binary with predefined args - 
	@echo "running $(APP_NAME)..."
	@./bin/$(APP_NAME) \
		-rootURL=$(ROOT_URL) \
		-workers=$(WORKERS) \
		-timeout=$(TIMEOUT) \
		-verbosity=$(VERBOSITY)

.PHONY: test
test: ## run all tests
	@echo "running tests..."
	@go test -race ./... -v

.PHONY: cover
cover: ## run tests and write a coverage profile to .cover
	@echo "generating coverage profile..."
	@go test ./... -coverprofile=.cover
	@go tool cover -func=.cover | tail -1
	@echo "wrote .cover (run 'make cover-html' to view it)"

.PHONY: cover-html
cover-html: cover ## render the coverage profile to cover.html and open it in a browser
	@go tool cover -html=.cover -o cover.html
	@echo "wrote cover.html"
	@xdg-open cover.html >/dev/null 2>&1 || open cover.html >/dev/null 2>&1 || echo "could not auto-open; open cover.html manually"

.PHONY: clean
clean: ## clean bin folder, test coverage files etc...
	@echo "cleaning project..."
	@rm -rf bin .cover cover.html

.PHONY: help
help: ## List Makefile targets
	@echo
	@printf "\033[32m[ Makefile Targets ]\033[0m\n"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'
	@echo

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show the targets.
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "} {printf "  %-10s %s\n", $$1, $$2}'

.PHONY: build
build: ## Build the command into bin/agentab.
	go build -trimpath -o bin/agentab ./cmd/agentab

.PHONY: test
test: ## Run all tests with the race detector.
	go test -race -count=1 ./...

.PHONY: lint
lint: ## Run the linters. This also fails when the format is wrong.
	golangci-lint run

.PHONY: fmt
fmt: ## Format the code.
	golangci-lint fmt

.PHONY: prove
prove: ## Run all cells of the simulation tests, print the rates of each cell, and compare the summary with the recorded output.
	sh validation/simulation/prove.sh

.PHONY: validate
validate: ## Run all checks on real data and compare the outputs with the recorded outputs. The first run needs the network.
	sh validation/validate.sh

.PHONY: example
example: build ## Test the two examples with the binary.
	sh examples/ci/test.sh
	sh examples/quickstart/test.sh

.PHONY: check
check: lint test build example ## Run all gates. This must pass before each commit. CI runs the same gates.

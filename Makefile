###
# Params.
###

PROJECT_FULL_NAME := validation
GOLANGCI_LINT ?= mise exec -- golangci-lint
LINT_FLAGS ?=

HAS_GODOC := $(shell command -v godoc;)
HAS_DOCKER_COMPOSE := $(shell command -v docker-compose;)

default: ci

###
# Entries.
###

ci: lint test
	@$(MAKE) coverage

coverage:
	@go tool cover -func=coverage.out && echo "Coverage OK"

deps:
	@go install golang.org/x/tools/cmd/godoc@latest
	@mise install golangci-lint@2.15.0

doc:
ifndef HAS_GODOC
	@echo "Could not find godoc, installing it and any other missing tool(s)"
	@make deps
endif
	@echo "Open localhost:6060/pkg/github.com/thalesfsp/$(PROJECT_FULL_NAME)/ in your browser\n"
	@godoc -http :6060

lint:
	@$(GOLANGCI_LINT) config verify -c .golangci.yml
	@$(GOLANGCI_LINT) fmt --diff -c .golangci.yml
	@$(GOLANGCI_LINT) run -v -c .golangci.yml $(LINT_FLAGS) && echo "Lint OK"

test:
	@ENVIRONMENT="testing" go test -timeout 30s -short -v -race -cover -coverprofile=coverage.out ./... && echo "Test OK"

.PHONY: ci \
	ci-integration \
	coverage \
	deps \
	doc \
	lint \
	test

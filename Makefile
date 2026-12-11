.PHONY: audit fmt lint pre-commit test tidy update-deps

.DEFAULT: help
help:
	@echo "make audit"
	@echo "    conduct quality checks"
	@echo "make fmt"
	@echo "    fix code format issues"
	@echo "make lint"
	@echo "    run lint checks"
	@echo "make pre-commit"
	@echo "    run pre-commit hooks"
	@echo "make test"
	@echo "    run all tests"
	@echo "make tidy"
	@echo "    clean and tidy dependencies"
	@echo "make update-deps"
	@echo "    update dependencies"

GOTESTSUM := go run gotest.tools/gotestsum@v1.13.0 -f testname -- -race -count=1
TESTFLAGS := -shuffle=on
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0

check-pre-commit:
ifeq (, $(shell which pre-commit))
	$(error "pre-commit not in $(PATH), pre-commit (https://pre-commit.com) is required")
endif

audit:
	$(GOVULNCHECK) ./...

fmt:
	$(GOLANGCI_LINT) fmt

lint:
	$(GOLANGCI_LINT) run

pre-commit: check-pre-commit
	pre-commit run --all-files

test:
	$(GOTESTSUM) $(TESTFLAGS) ./...

tidy:
	go mod tidy -v

update-deps: tidy
	go get -u -t ./...

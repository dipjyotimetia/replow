SHELL := /bin/sh
PYTHON ?= python3
GO ?= go
export GOTOOLCHAIN := local

.DEFAULT_GOAL := help
.PHONY: help validate-docs status gate toolchain fmt-check vet test race build check
help:
	@printf '%s\n' 'make validate-docs | status | gate TASK=M1-A | check | build' 'Bootstrap only: no product acceptance or infrastructure lifecycle.'
validate-docs:
	$(PYTHON) scripts/validate.py
status:
	$(PYTHON) scripts/task_queue.py status
gate:
	$(PYTHON) scripts/task_queue.py gate "$(TASK)"
toolchain:
	@want="go$$(cat .go-version)"; got="$$($(GO) env GOVERSION)"; [ "$$want" = "$$got" ] || { printf 'Expected toolchain %s, got %s\n' "$$want" "$$got" >&2; exit 1; }
fmt-check: toolchain
	@dirs="$$( $(GO) list -f '{{.Dir}}' ./... )" || exit 1; bad="$$(printf '%s\n' "$$dirs" | while IFS= read -r dir; do gofmt -l "$$dir"/*.go || exit 1; done )" || exit 1; [ -z "$$bad" ] || { printf 'Unformatted files:\n%s\n' "$$bad"; exit 1; }
vet: toolchain
	$(GO) vet ./...
test: toolchain
	$(GO) test -count=1 ./...
race: toolchain
	$(GO) test -race -count=1 ./...
build: toolchain
	mkdir -p bin
	$(GO) build -trimpath -o bin/replow ./cmd/replow
check: validate-docs fmt-check vet test race build

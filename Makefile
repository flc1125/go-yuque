GO = go
GOLANGCI_LINT = $(GO) tool -modfile=internal/tools/go.mod golangci-lint

.PHONY: go-mod-tidy
go-mod-tidy:
	$(GO) mod tidy -compat=1.26.0
	$(GO) -C internal/tools mod tidy -compat=1.26.0

.PHONY: lint
lint: go-mod-tidy
	@echo "Starting linting..." && \
		$(GOLANGCI_LINT) run --concurrency=4 --allow-serial-runners $(ARGS)

.PHONY: lint-fix
lint-fix: ARGS=--fix
lint-fix: lint
	@echo "✅ Lint fixing completed"

.PHONY: test
test:
	go test ./... -race
	@echo "✅ Testing completed"

.PHONY: check-clean-work
check-clean-work:
	@if ! git diff --quiet; then \
	  echo; \
	  echo 'Working tree is not clean, did you forget to run "git stash" or "git commit"?'; \
	  echo; \
	  git status; \
	  exit 1; \
	fi

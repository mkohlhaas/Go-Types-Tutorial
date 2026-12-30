GO ?= go
LESSONS := $(sort $(notdir $(wildcard lessons/*)))

.DEFAULT_GOAL := help
.PHONY: help build vet fmt check run lessons generate tidy
.PHONY: $(foreach lesson,$(LESSONS),run-$(lesson))

help: ## List available targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  make %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo
	@echo "Lessons: $(LESSONS)"
	@echo "Usage: make run-01-load-package   # or: make run LESSON=01-load-package"

build: ## Compile all packages
	$(GO) build ./...

vet: ## Run go vet on all packages
	$(GO) vet ./...

fmt: ## Format all Go sources in place with gofmt
	gofmt -w .

check: ## Verify formatting, compilation and vetting
	@files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then echo "gofmt needed for:"; echo "$$files"; exit 1; fi
	$(GO) build ./...
	$(GO) vet ./...

run: ## Run one lesson: make run LESSON=01-load-package (or make run-01-load-package)
	@test -n "$(LESSON)" || { echo "usage: make run LESSON=<name>"; echo "lessons: $(LESSONS)"; exit 1; }
	@test -d "lessons/$(LESSON)" || { echo "no such lesson: $(LESSON)"; echo "lessons: $(LESSONS)"; exit 1; }
	$(GO) run ./lessons/$(LESSON)

lessons: ## Run every lesson in order (output discarded)
	@for lesson in $(LESSONS); do \
		echo "==> $$lesson"; \
		$(GO) run ./lessons/$$lesson > /dev/null || exit 1; \
	done
	@echo "all lessons ran"

generate: ## Regenerate sample/zz_generated_string.go via lesson 10
	$(GO) run ./lessons/10-codegen > /dev/null

tidy: ## Tidy go.mod and go.sum
	$(GO) mod tidy

# Convenience target per lesson: make run-01-load-package
$(foreach lesson,$(LESSONS),$(eval run-$(lesson): ; $(GO) run ./lessons/$(lesson)))

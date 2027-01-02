GO ?= go
LESSONS := $(sort $(notdir $(wildcard lessons/*)))
EXERCISE_TARGETS := $(addprefix exercise-,$(LESSONS))

.DEFAULT_GOAL := help
.PHONY: help build vet fmt check test lessons generate tidy exercises
.PHONY: $(foreach lesson,$(LESSONS),run-$(lesson) exercise-$(lesson))

help: ## List available targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  make %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo
	@echo "Lessons: $(LESSONS)"
	@echo "Usage: make run-01-load-package"
	@echo "       make exercise-01-load-package"

build: ## Compile all packages
	$(GO) build ./...

vet: ## Run go vet on all packages
	$(GO) vet ./...

fmt: ## Format all Go sources in place with gofmt
	gofmt -w .

check: ## Verify formatting, compilation, vetting and tests
	@files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then echo "gofmt needed for:"; echo "$$files"; exit 1; fi
	$(GO) build ./...
	$(GO) vet ./...
	$(GO) test ./...

test: ## Run the test suite
	$(GO) test ./...

lessons: ## Run every lesson in order (output discarded)
	@for lesson in $(LESSONS); do \
		echo "==> $$lesson"; \
		$(GO) run ./lessons/$$lesson > /dev/null || exit 1; \
	done
	@echo "all lessons ran"

exercises: ## Run every exercise test and print a pass/fail summary
	@failed=""; \
	for lesson in $(LESSONS); do \
		echo "==> $$lesson"; \
		if $(GO) test -tags exercise ./lessons/$$lesson; then \
			echo "PASS $$lesson"; \
		else \
			echo "FAIL $$lesson"; \
			failed="$$failed $$lesson"; \
		fi; \
	done; \
	if [ -n "$$failed" ]; then \
		echo; \
		echo "unsolved exercises:$$failed"; \
		exit 1; \
	fi; \
	echo; \
	echo "all exercises passed"

generate: ## Regenerate sample/zz_generated_string.go via lesson 10
	$(GO) run ./lessons/10-codegen > /dev/null

tidy: ## Tidy go.mod and go.sum
	$(GO) mod tidy

# Convenience targets per lesson: make run-01-load-package / make exercise-01-load-package
$(foreach lesson,$(LESSONS),$(eval run-$(lesson): ; $(GO) run ./lessons/$(lesson)))
$(foreach lesson,$(LESSONS),$(eval exercise-$(lesson): ; $(GO) test -tags exercise ./lessons/$(lesson)))

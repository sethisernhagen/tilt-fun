.PHONY: up ci cold test measure touch-leaf touch-shared touch-broad

# This native-only demo must not load the developer's Kubernetes contexts.
export KUBECONFIG := /dev/null

# Run everything with file watching. Exit with Ctrl+C; that stops every service.
up:
	tilt up

# One-shot: start everything, exit 0 once all resources are ready, then shut down.
ci:
	tilt ci

# Cold start with an empty, throwaway Go build cache (your normal cache is untouched).
cold:
	rm -rf bin
	time GOCACHE=$$(mktemp -d) tilt ci

test:
	go test ./...

# Time the leaf, shared and broad edits. Options: RUNS=5 PARALLEL=2 make measure
measure:
	./scripts/measure.sh

# Simulated edits (use while `make up` is running). Each changes one marker
# comment; undo with `git restore <file>`.
touch-leaf:
	./scripts/touch.sh cmd/inventory/main.go

touch-shared:
	./scripts/touch.sh internal/pricing/pricing.go

touch-broad:
	./scripts/touch.sh internal/config/config.go


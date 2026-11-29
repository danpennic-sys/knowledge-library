# Hardened static build for sidecar production
# CGO_ENABLED=0 for pure static binary. -s -w strips debug info for smaller size.

.PHONY: build clean test

build:
	CGO_ENABLED=0 go build -ldflags="-s -w -X main.version=$(shell git describe --tags --always 2>/dev/null || echo 0.1.0-mvp)" -o kl .

clean:
	rm -f kl kl-store.json

test:
	go test -count=1 ./

# Sidecar usage: run as companion process; invoke via CLI or exec from parent.
# Binary is static and small after strip.

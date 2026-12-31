VERSION ?= 0.1.0
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w \
	-X github.com/Weizl-bc/easy-devops/internal/version.Version=$(VERSION) \
	-X github.com/Weizl-bc/easy-devops/internal/version.Commit=$(COMMIT) \
	-X github.com/Weizl-bc/easy-devops/internal/version.BuildTime=$(BUILD_TIME)

PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64

.PHONY: web-build build build-all test clean

web-build:
	cd web && pnpm run build

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/easy-devops ./cmd/easy-devops
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/easy-devops-agent ./cmd/easy-devops-agent

build-all:
	mkdir -p bin
	@for plat in $(PLATFORMS); do \
		os=$${plat%/*}; \
		arch=$${plat#*/}; \
		ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		echo "Building $$os/$$arch ..."; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags "$(LDFLAGS)" -o bin/easy-devops-$$os-$$arch$$ext ./cmd/easy-devops; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags "$(LDFLAGS)" -o bin/easy-devops-agent-$$os-$$arch$$ext ./cmd/easy-devops-agent; \
	done

test:
	go test -v -race ./...

clean:
	rm -rf bin

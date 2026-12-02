BINARY_SERVER=inletd
BINARY_CLIENT=inlet
DEV_CONFIG_DIR ?= $(CURDIR)/.dev

VERSION ?= $(shell git describe --tags --abbrev=0 2>/dev/null)
COMMIT ?= $(shell git rev-parse --short=7 HEAD 2>/dev/null || echo unknown)
DEFAULT_SERVER_URL ?= wss://inletd.onrender.com
LDFLAGS := -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.defaultServerURL=$(DEFAULT_SERVER_URL)

ifeq ($(strip $(VERSION)),)
$(error no version tag found; create a release tag such as v0.0.1)
endif

build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY_SERVER) ./cmd/inletd
	go build -ldflags "$(LDFLAGS)" -o $(BINARY_CLIENT) ./cmd/inlet

build-all:
	mkdir -p dist
	GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w $(LDFLAGS)" -o dist/$(BINARY_SERVER)-linux-amd64 ./cmd/inletd
	GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w $(LDFLAGS)" -o dist/$(BINARY_CLIENT)-linux-amd64 ./cmd/inlet
	GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w $(LDFLAGS)" -o dist/$(BINARY_SERVER)-darwin-arm64 ./cmd/inletd
	GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w $(LDFLAGS)" -o dist/$(BINARY_CLIENT)-darwin-arm64 ./cmd/inlet

run-server:
	INLET_CONFIG_DIR=$(DEV_CONFIG_DIR) go run ./cmd/inletd

run-client:
	INLET_CONFIG_DIR=$(DEV_CONFIG_DIR) go run ./cmd/inlet http 3000

run-demo-server:
	go run ./scripts/demo-server

test:
	go test -race ./...
	go vet ./...

clean:
	rm -f $(BINARY_SERVER) $(BINARY_CLIENT) inlet-admin server
	rm -rf dist



dev:
	@scripts/dev.sh start

dev-stop:
	@scripts/dev.sh stop

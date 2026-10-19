BINDIR := bin
WAILS  ?= $(shell command -v wails 2>/dev/null || echo $(shell go env GOPATH)/bin/wails)

.PHONY: all cli app dev ptyd check test vet clean

all: cli app

PTYD_BIN := internal/sbx/ptydbin/agentctl-ptyd-linux-arm64

## ptyd: build the in-sandbox PTY daemon that cli and app embed
ptyd:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o $(PTYD_BIN) ./cmd/agentctl-ptyd

## cli: build the agentctl CLI into ./bin/
cli: ptyd
	@mkdir -p $(BINDIR)
	go build -o $(BINDIR)/agentctl ./cmd/agentctl

## app: build build/bin/agentctl.app
app: ptyd
	$(WAILS) build

## dev: run the app with hot reload
dev: ptyd
	$(WAILS) dev

## check: run vet and tests (CI gate)
check: vet test

test:
	go test -race -count=1 ./...

vet:
	go vet ./...

clean:
	rm -rf $(BINDIR) build/bin $(PTYD_BIN)

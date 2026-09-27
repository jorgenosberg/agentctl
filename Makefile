BINDIR := bin
WAILS  ?= $(shell command -v wails 2>/dev/null || echo $(shell go env GOPATH)/bin/wails)

.PHONY: all cli app dev test vet clean

all: cli app

## cli: build the agentctl CLI into ./bin/
cli:
	@mkdir -p $(BINDIR)
	go build -o $(BINDIR)/agentctl ./cmd/agentctl

## app: build build/bin/agentctl.app
app:
	$(WAILS) build

## dev: run the app with hot reload
dev:
	$(WAILS) dev

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -rf $(BINDIR) build/bin

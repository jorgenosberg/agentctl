BINDIR := bin
WAILS  ?= $(shell command -v wails3 2>/dev/null || echo $(shell go env GOPATH)/bin/wails3)
APP    := build/bin/agentctl.app

.PHONY: all cli app dev dev-build bindings ptyd check test vet clean

all: cli app

PTYD_BIN := internal/sbx/ptydbin/agentctl-ptyd-linux-arm64

## ptyd: build the in-sandbox PTY daemon that cli and app embed
ptyd:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o $(PTYD_BIN) ./cmd/agentctl-ptyd

## cli: build the agentctl CLI into ./bin/
cli: ptyd
	@mkdir -p $(BINDIR)
	go build -o $(BINDIR)/agentctl ./cmd/agentctl

frontend/node_modules: frontend/package-lock.json
	npm ci --prefix frontend
	@touch $@

## bindings: generate the TypeScript for the methods on App
bindings:
	$(WAILS) generate bindings -ts -noevents .

# The oldest macOS that Wails v3 supports. Also in build/darwin/Info.plist.
app dev-build: export MACOSX_DEPLOYMENT_TARGET := 12.0
app dev-build: export CGO_CFLAGS := -mmacosx-version-min=12.0
app dev-build: export CGO_LDFLAGS := -mmacosx-version-min=12.0

## app: build build/bin/agentctl.app
app: ptyd bindings frontend/node_modules
	npm run build --prefix frontend
	@mkdir -p $(APP)/Contents/MacOS $(APP)/Contents/Resources
	go build -tags production -trimpath -ldflags="-w -s" -o $(APP)/Contents/MacOS/agentctl .
	cp build/darwin/Info.plist $(APP)/Contents/
	$(WAILS) generate icons -input build/appicon.png -macfilename $(APP)/Contents/Resources/iconfile.icns -windowsfilename ""
	xattr -cr $(APP)
	codesign --force --deep --sign - $(APP)
	codesign --verify --deep --strict $(APP)

## dev: run the app with hot reload
dev: frontend/node_modules
	$(WAILS) dev

# Run by `wails3 dev` at launch and after each Go change.
dev-build: ptyd bindings
	go build -o build/bin/agentctl-dev .

## check: run vet and tests (CI gate)
check: vet test

test:
	go test -race -count=1 ./...

vet:
	go vet ./...

clean:
	rm -rf $(BINDIR) build/bin $(PTYD_BIN)

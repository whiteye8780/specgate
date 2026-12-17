GO ?= go
VERSION ?= dev
LDFLAGS := -s -w -X github.com/whiteye8780/specgate/internal/cli.Version=$(VERSION)
DIST_DIR := dist
INSTALL_DIR ?= $(HOME)/.local/bin

.PHONY: all test vet build install package clean

all: test vet build

test:
	$(GO) test -count=1 ./...

vet:
	$(GO) vet ./...

build:
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/specgate ./cmd/specgate

install: build
	mkdir -p $(INSTALL_DIR)
	install -m 0755 bin/specgate $(INSTALL_DIR)/specgate

package:
	@mkdir -p $(DIST_DIR)
	@for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do \
		goos=$${target%/*}; \
		goarch=$${target#*/}; \
		ext=""; \
		if [ "$$goos" = "windows" ]; then ext=".exe"; fi; \
		stage="$(DIST_DIR)/specgate_$(VERSION)_$${goos}_$${goarch}"; \
		mkdir -p "$$stage"; \
		CGO_ENABLED=0 GOOS="$$goos" GOARCH="$$goarch" $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o "$$stage/specgate$$ext" ./cmd/specgate; \
		cp README.md LICENSE THIRD_PARTY_LICENSES "$$stage/"; \
		tar -C $(DIST_DIR) -czf "$(DIST_DIR)/specgate_$(VERSION)_$${goos}_$${goarch}.tar.gz" "specgate_$(VERSION)_$${goos}_$${goarch}"; \
		rm -rf "$$stage"; \
	done
	@cd $(DIST_DIR) && sha256sum *.tar.gz > checksums.txt
	@echo "Packages created in $(DIST_DIR)/"

clean:
	rm -rf bin $(DIST_DIR)

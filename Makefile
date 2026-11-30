# Serviço web. O binário é estático: CGO_ENABLED=0.
BINARY_NAME=hs-adm
SRC_PATH=./cmd/hs-adm
OUT_DIR=./build
TAILWIND_VERSION=v4.3.3
TAILWIND_BIN=./bin/tailwindcss
TW_INPUT=./ui/input.css
TW_OUTPUT=./ui/static/css/styles.css

UNAME_S := $(shell uname -s)
UNAME_M := $(shell uname -m)
ifeq ($(UNAME_S),Darwin)
  ifeq ($(UNAME_M),arm64)
    TW_ASSET=tailwindcss-macos-arm64
  else
    TW_ASSET=tailwindcss-macos-x64
  endif
else
  TW_ASSET=tailwindcss-linux-x64
endif

.PHONY: build test test-store tidy clean tailwind-install tailwind-build tailwind-watch server-linux server-windows server-darwin

build: tailwind-build
	@mkdir -p $(OUT_DIR)
	CGO_ENABLED=0 go build -o $(OUT_DIR)/$(BINARY_NAME) $(SRC_PATH)

test:
	CGO_ENABLED=0 go test ./...

# Integração store contra Postgres isolado (TEST_DATABASE_URL).
test-store:
	CGO_ENABLED=0 go test ./internal/store/ -count=1 -timeout 120s

tidy:
	go mod tidy

tailwind-install: $(TAILWIND_BIN)

$(TAILWIND_BIN):
	@mkdir -p bin
	curl -fsSL -o $(TAILWIND_BIN) https://github.com/tailwindlabs/tailwindcss/releases/download/$(TAILWIND_VERSION)/$(TW_ASSET)
	chmod +x $(TAILWIND_BIN)

tailwind-build: $(TAILWIND_BIN)
	@echo "Gerando CSS com Tailwind $(TAILWIND_VERSION)..."
	$(TAILWIND_BIN) -i $(TW_INPUT) -o $(TW_OUTPUT) --minify

tailwind-watch: $(TAILWIND_BIN)
	$(TAILWIND_BIN) -i $(TW_INPUT) -o $(TW_OUTPUT) --watch

server-linux: tailwind-build
	@mkdir -p $(OUT_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $(OUT_DIR)/$(BINARY_NAME)-linux $(SRC_PATH)

server-windows: tailwind-build
	@mkdir -p $(OUT_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o $(OUT_DIR)/$(BINARY_NAME)-windows.exe $(SRC_PATH)

server-darwin: tailwind-build
	@mkdir -p $(OUT_DIR)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o $(OUT_DIR)/$(BINARY_NAME)-darwin $(SRC_PATH)

clean:
	rm -rf $(OUT_DIR)
	rm -f $(TW_OUTPUT)

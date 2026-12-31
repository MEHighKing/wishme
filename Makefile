NAME      := wishme
VERSION   ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
PREFIX    ?= $(HOME)/.local
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64

# Static, stripped and reproducible.
export CGO_ENABLED := 0
GOBUILD := go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)"

.PHONY: build test release install uninstall clean $(PLATFORMS)

build:
	$(GOBUILD) -o $(NAME) .

test:
	@test -z "$$(gofmt -l .)" || { echo "run gofmt on:"; gofmt -l .; exit 1; }
	go vet ./...
	go test ./...

release: $(PLATFORMS)
	cd dist && { command -v sha256sum >/dev/null && sha256sum $(NAME)-* || shasum -a 256 $(NAME)-*; } > SHA256SUMS

$(PLATFORMS):
	GOOS=$(@D) GOARCH=$(@F) $(GOBUILD) \
		-o dist/$(NAME)-$(subst darwin,macos,$(@D))-$(@F)$(if $(findstring windows,$@),.exe) .

install: build
	install -d $(DESTDIR)$(PREFIX)/bin
	install -m755 $(NAME) $(DESTDIR)$(PREFIX)/bin/$(NAME)

uninstall:
	rm -f $(DESTDIR)$(PREFIX)/bin/$(NAME)

clean:
	rm -rf $(NAME) dist

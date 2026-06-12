.PHONY: build dist test lint clean

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "0.1.0-dev")
LDFLAGS = -s -w -X github.com/asaje379/gox/internal/cli.Version=$(VERSION)

build:
	go build -ldflags="$(LDFLAGS)" -o gox ./cmd/gox

test:
	go test ./...

lint:
	go vet ./...

dist:
	GOOS=darwin  GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o dist/gox_$(VERSION)_darwin_amd64    ./cmd/gox
	GOOS=darwin  GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o dist/gox_$(VERSION)_darwin_arm64    ./cmd/gox
	GOOS=linux   GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o dist/gox_$(VERSION)_linux_amd64     ./cmd/gox
	GOOS=linux   GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o dist/gox_$(VERSION)_linux_arm64     ./cmd/gox
	GOOS=windows GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o dist/gox_$(VERSION)_windows_amd64.exe ./cmd/gox

clean:
	rm -f gox
	rm -rf dist

.PHONY: test build build-all demo clean version

MODULE := goreport
VERSION := $(shell date +%Y.%m.%d)
BUILD_DATE := $(shell date +%Y-%m-%dT%H:%M:%S%z)
GIT_COMMIT := $(shell git rev-parse --short=12 HEAD 2>/dev/null || true)
LDFLAGS := -s -w -X 'goreport/reportengine.Version=$(VERSION)' -X 'goreport/reportengine.BuildDate=$(BUILD_DATE)' -X 'goreport/reportengine.GitCommit=$(GIT_COMMIT)'

version:
	@echo $(VERSION)
	@echo "Git commit: $(if $(GIT_COMMIT),$(GIT_COMMIT),none)"

test:
	go test ./...
	go vet ./...

build:
	mkdir -p bin
	go build -trimpath -ldflags="$(LDFLAGS)" -o bin/goreport$(shell go env GOEXE) ./cmd/goreport

build-all:
	mkdir -p dist
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-linux-amd64 ./cmd/goreport
	cp dist/goreport-linux-amd64 dist/goreport
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-linux-arm64 ./cmd/goreport
	GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-linux-arm32 ./cmd/goreport
	GOOS=linux GOARCH=arm GOARM=6 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-linux-armv6 ./cmd/goreport
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-windows-amd64.exe ./cmd/goreport
	cp dist/goreport-windows-amd64.exe dist/goreport.exe
	GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-windows-arm64.exe ./cmd/goreport
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-darwin-amd64 ./cmd/goreport
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-darwin-arm64 ./cmd/goreport

# Build for the machine executing make; output name is goreport (goreport.exe on Windows).
build-host:
	mkdir -p bin
	go build -trimpath -ldflags="$(LDFLAGS)" -o bin/goreport$(shell go env GOEXE) ./cmd/goreport

demo: build
	./bin/goreport -in ./testdata/allure-results -out ./demo-report

clean:
	rm -rf bin dist demo-report allure-report

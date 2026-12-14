.PHONY: test build build-all demo clean

test:
	go test ./...

build:
	go build -trimpath -ldflags="-s -w" -o bin/gouia-report ./cmd/gouia-report

build-all:
	mkdir -p dist
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/gouia-report-linux-amd64 ./cmd/gouia-report
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/gouia-report-linux-arm64 ./cmd/gouia-report
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/gouia-report-windows-amd64.exe ./cmd/gouia-report
	GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/gouia-report-windows-arm64.exe ./cmd/gouia-report
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/gouia-report-darwin-amd64 ./cmd/gouia-report
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/gouia-report-darwin-arm64 ./cmd/gouia-report

clean:
	rm -rf bin dist allure-report

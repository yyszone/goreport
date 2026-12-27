.PHONY: test build build-host build-all build-platform upload upload-all demo clean version uploader

# ============================================================
# 基础配置
# ============================================================

MODULE := goreport

# 精确到秒，避免同一天多次发布版本号重复
VERSION := $(shell date +%Y%m%d-%H%M%S)
BUILD_DATE := $(shell date +%Y-%m-%dT%H:%M:%S%z)
GIT_COMMIT := $(shell git rev-parse --short=12 HEAD 2>/dev/null || true)

LDFLAGS := -s -w \
	-X 'goreport/reportengine.Version=$(VERSION)' \
	-X 'goreport/reportengine.BuildDate=$(BUILD_DATE)' \
	-X 'goreport/reportengine.GitCommit=$(GIT_COMMIT)'

# ============================================================
# Gouia 项目配置
# 后期迁移 Gouia，只需要修改这里
# ============================================================

GOUIA_DIR ?= $(HOME)/gouia

# 组件上传器
COMPONENT_UPLOADER ?= $(GOUIA_DIR)/bin/component-upload

# ============================================================
# 对象存储配置
# 优先级：
# 1. 手动指定 ENV_FILE
# 2. Gouia/.env.storage
# 3. 当前项目/.env.storage
# ============================================================

GOUIA_STORAGE_ENV := $(wildcard $(GOUIA_DIR)/.env.storage)
PROJECT_STORAGE_ENV := $(wildcard $(CURDIR)/.env.storage)

ifeq ($(strip $(ENV_FILE)),)
	ifneq ($(strip $(GOUIA_STORAGE_ENV)),)
		STORAGE_ENV := $(GOUIA_STORAGE_ENV)
	else ifneq ($(strip $(PROJECT_STORAGE_ENV)),)
		STORAGE_ENV := $(PROJECT_STORAGE_ENV)
	else
		STORAGE_ENV :=
	endif
else
	STORAGE_ENV := $(ENV_FILE)
endif

# ============================================================
# 平台配置
# ============================================================

PLATFORM ?= linux-amd64

ifeq ($(filter windows-%,$(PLATFORM)), $(PLATFORM))
PLATFORM_FILE := dist/goreport-$(PLATFORM).exe
else
PLATFORM_FILE := dist/goreport-$(PLATFORM)
endif

# ============================================================
# 版本信息
# ============================================================

version:
	@echo "Version: $(VERSION)"
	@echo "Build date: $(BUILD_DATE)"
	@echo "Git commit: $(if $(GIT_COMMIT),$(GIT_COMMIT),none)"

# ============================================================
# 测试
# ============================================================

test:
	go test ./...
	go vet ./...

# ============================================================
# 本机编译
# ============================================================

build:
	@mkdir -p bin
	go build -trimpath -ldflags="$(LDFLAGS)" \
		-o bin/goreport$(shell go env GOEXE) \
		./cmd/goreport

build-host: build

# ============================================================
# 全平台编译
# ============================================================

build-all:
	@mkdir -p dist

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

# ============================================================
# 指定平台编译
# 平台命名与 Gouia runtime.GOOS/runtime.GOARCH 保持一致
# ============================================================

build-platform:
	@mkdir -p dist
	@echo "[Goreport] Building platform: $(PLATFORM)"

	@case "$(PLATFORM)" in \
	  linux-amd64) \
	    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-linux-amd64 ./cmd/goreport ;; \
	  linux-arm64) \
	    GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-linux-arm64 ./cmd/goreport ;; \
	  linux-arm|linux-arm32) \
	    GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-linux-arm ./cmd/goreport ;; \
	  linux-armv6) \
	    GOOS=linux GOARCH=arm GOARM=6 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-linux-armv6 ./cmd/goreport ;; \
	  windows-amd64) \
	    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-windows-amd64.exe ./cmd/goreport ;; \
	  windows-arm64) \
	    GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-windows-arm64.exe ./cmd/goreport ;; \
	  darwin-amd64) \
	    GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-darwin-amd64 ./cmd/goreport ;; \
	  darwin-arm64) \
	    GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/goreport-darwin-arm64 ./cmd/goreport ;; \
	  *) \
	    echo "不支持的平台: $(PLATFORM)"; exit 2 ;; \
	esac

	@echo "[Goreport] Build complete: $(PLATFORM_FILE)"

# ============================================================
# 编译 Gouia 组件上传器
# ============================================================

uploader:
	@test -d "$(GOUIA_DIR)" || (echo "找不到 Gouia 目录: $(GOUIA_DIR)"; exit 1)
	@mkdir -p "$(GOUIA_DIR)/bin"
	@echo "[Goreport] Building component uploader..."
	cd "$(GOUIA_DIR)" && go build -trimpath -o bin/component-upload ./tools/component-upload
	@test -x "$(COMPONENT_UPLOADER)" || (echo "上传器编译失败: $(COMPONENT_UPLOADER)"; exit 1)
	@echo "[Goreport] Component uploader ready."

# ============================================================
# 上传指定平台
# ============================================================

upload: build-platform
	@test -x "$(COMPONENT_UPLOADER)" || (echo "找不到上传器：$(COMPONENT_UPLOADER)，请先执行 make uploader"; exit 1)

	@if [ -z "$(STORAGE_ENV)" ]; then \
		echo "找不到对象存储配置："; \
		echo "  Gouia: $(GOUIA_DIR)/.env.storage"; \
		echo "  当前项目: $(CURDIR)/.env.storage"; \
		echo "  也可以使用: make upload ENV_FILE=/path/to/.env.storage"; \
		exit 1; \
	fi

	@test -f "$(STORAGE_ENV)" || (echo "对象存储配置文件不存在: $(STORAGE_ENV)"; exit 1)

	@test -f "$(PLATFORM_FILE)" || (echo "找不到构建产物: $(PLATFORM_FILE)"; exit 1)

	@echo "=========================================="
	@echo "[Upload] Component : goreport"
	@echo "[Upload] Platform  : $(PLATFORM)"
	@echo "[Upload] Version   : $(VERSION)"
	@echo "[Upload] Storage   : $(STORAGE_ENV)"
	@echo "=========================================="

	"$(COMPONENT_UPLOADER)" \
		--env "$(STORAGE_ENV)" \
		--component goreport \
		--platform "$(PLATFORM)" \
		--kind binary \
		--file "$(PLATFORM_FILE)" \
		--version "$(VERSION)"

	@echo "[Upload] Complete."

# ============================================================
# 上传全部平台
# 注意：Darwin 平台交叉编译需要对应工具链支持
# ============================================================

upload-all:
	@for p in linux-amd64 linux-arm64 linux-arm linux-armv6 windows-amd64 windows-arm64 darwin-amd64 darwin-arm64; do \
		echo ""; \
		echo "========== Upload $$p =========="; \
		$(MAKE) upload PLATFORM=$$p || exit $$?; \
	done

# ============================================================
# Demo
# ============================================================

demo: build
	./bin/goreport -in ./testdata/allure-results -out ./demo-report

# ============================================================
# 清理
# ============================================================

clean:
	rm -rf bin dist demo-report allure-report


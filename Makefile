# ============================================================
# BugManager Makefile
# 用法: make <target>   (make help 查看全部命令)
# ============================================================

# ---- 可配置变量(可用环境变量覆盖) ----
# IMAGE_PREFIX: 镜像名前缀
# REGISTRY: 可选镜像仓库,如 registry.example.com/team
# TAG: 镜像标签
# PLATFORM: 交叉构建平台
DOCKER        ?= docker
IMAGE_PREFIX  ?= bugmanager
REGISTRY      ?=
TAG           ?= latest
PLATFORM      ?= linux/amd64

# 加上仓库前缀(若配置)
ifeq ($(strip $(REGISTRY)),)
  IMAGE_NAME := $(IMAGE_PREFIX)
else
  IMAGE_NAME := $(REGISTRY)/$(IMAGE_PREFIX)
endif

SERVER_IMAGE := $(IMAGE_NAME)-server
WEB_IMAGE    := $(IMAGE_NAME)-web

# Node 路径(nvm 环境下 make 可能找不到 npm)
NPM := $(shell command -v npm 2>/dev/null || echo $(HOME)/.nvm/versions/node/v23.11.0/bin/npm)

.DEFAULT_GOAL := help
.PHONY: help build build-amd64 build-server build-web \
        build-server-amd64 build-web-amd64 push push-amd64 save save-amd64 \
        compose-up compose-down compose-logs compose-rebuild \
        test test-backend test-frontend fmt vet clean

# -------------------- 帮助 --------------------
help: ## 显示所有可用命令
	@echo "BugManager 构建命令:"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_-]+:.*##/ { printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@echo ""
	@echo "常用变量(环境变量覆盖):"
	@echo "  TAG=1.0.0              镜像标签(默认 latest)"
	@echo "  REGISTRY=xxx.com/team   推送到私有仓库"
	@echo "  PLATFORM=linux/arm64    覆盖交叉构建平台"
	@echo ""
	@echo "示例:"
	@echo "  make build                        # 构建当前架构镜像"
	@echo "  make build-amd64                  # 构建 linux/amd64 镜像(服务器部署)"
	@echo "  make build-amd64 TAG=v1.0.0       # 指定版本号"
	@echo "  make save-amd64                   # 导出 tar 包用于离线搬运"
	@echo "  make push-amd64 REGISTRY=my.com  # 推送到镜像仓库"

# -------------------- 镜像构建 --------------------
build: build-server build-web ## 构建全部镜像(当前架构)

build-server: ## 构建后端镜像(当前架构)
	$(DOCKER) build -t $(SERVER_IMAGE):$(TAG) ./backend

build-web: ## 构建前端镜像(当前架构)
	$(DOCKER) build -t $(WEB_IMAGE):$(TAG) ./frontend

build-amd64: build-server-amd64 build-web-amd64 ## 构建 linux/amd64 镜像(部署到 x86 服务器)

build-server-amd64: ## 构建后端 linux/amd64 镜像
	$(DOCKER) buildx build --platform $(PLATFORM) -t $(SERVER_IMAGE):$(TAG) --load ./backend

build-web-amd64: ## 构建前端 linux/amd64 镜像
	$(DOCKER) buildx build --platform $(PLATFORM) -t $(WEB_IMAGE):$(TAG) --load ./frontend

# -------------------- 推送 --------------------
push: ## 推送当前架构镜像到仓库(需 REGISTRY)
	@if [ -z "$(REGISTRY)" ]; then echo "错误: 请指定 REGISTRY,例如 make push REGISTRY=registry.example.com/team"; exit 1; fi
	$(DOCKER) push $(SERVER_IMAGE):$(TAG)
	$(DOCKER) push $(WEB_IMAGE):$(TAG)

push-amd64: build-amd64 ## 构建并推送 linux/amd64 镜像到仓库
	@if [ -z "$(REGISTRY)" ]; then echo "错误: 请指定 REGISTRY,例如 make push-amd64 REGISTRY=registry.example.com/team"; exit 1; fi
	$(DOCKER) push $(SERVER_IMAGE):$(TAG)
	$(DOCKER) push $(WEB_IMAGE):$(TAG)

# -------------------- 导出 tar(离线部署) --------------------
save: ## 导出镜像为 tar 包(当前架构)
	$(DOCKER) save -o bugmanager-server-$(TAG).tar $(SERVER_IMAGE):$(TAG)
	$(DOCKER) save -o bugmanager-web-$(TAG).tar $(WEB_IMAGE):$(TAG)
	@echo "已导出: bugmanager-server-$(TAG).tar / bugmanager-web-$(TAG).tar"

save-amd64: build-amd64 ## 构建并导出 linux/amd64 镜像 tar 包(离线搬运到服务器)
	$(DOCKER) save -o bugmanager-server-$(TAG)-amd64.tar $(SERVER_IMAGE):$(TAG)
	$(DOCKER) save -o bugmanager-web-$(TAG)-amd64.tar $(WEB_IMAGE):$(TAG)
	@echo "已导出: bugmanager-server-$(TAG)-amd64.tar / bugmanager-web-$(TAG)-amd64.tar"
	@echo "服务器加载: docker load -i bugmanager-server-$(TAG)-amd64.tar && docker load -i bugmanager-web-$(TAG)-amd64.tar"

# -------------------- Docker Compose --------------------
compose-up: ## 启动完整系统
	$(DOCKER) compose up -d

compose-down: ## 停止系统
	$(DOCKER) compose down

compose-logs: ## 查看日志
	$(DOCKER) compose logs -f --tail=100

compose-rebuild: ## 重建镜像并重启(改代码后)
	$(DOCKER) compose up -d --build

# -------------------- 测试 --------------------
test: test-backend test-frontend ## 运行全部测试

test-backend: ## 后端测试(vet + test)
	cd backend && go vet ./... && go test ./...

test-frontend: ## 前端类型检查 + 构建
	cd frontend && $(NPM) run build

fmt: ## 格式化 Go 代码
	cd backend && gofmt -w .

vet: ## Go 静态检查
	cd backend && go vet ./...

# -------------------- 清理 --------------------
clean: ## 清理构建产物
	rm -f bugmanager-*.tar
	cd frontend && rm -rf dist
	@echo "清理完成(数据库 data/ 未动)"
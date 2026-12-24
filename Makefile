# Rattler Makefile — 编译与部署打包
# 根目录只保留两类生成物：tmp/（过程数据与编译中间产物）、deploy/（部署物料）

BINARY     := rattler
BUILD_DIR  := tmp/build
OUT_DIR    := tmp/out
DEPLOY_DIR := deploy
DEPLOY_ZIP := $(OUT_DIR)/rattler-deploy-windows-amd64.zip
NSSM_ZIP   := nssm-2.24.zip

LDFLAGS := -ldflags "-s -w"

.PHONY: all build build-windows linux win cross clean pack swagger help

all: build

help:
	@echo "Rattler Makefile"
	@echo "  make          / make build          — 编译当前平台 → $(BUILD_DIR)/"
	@echo "  make linux    — Linux amd64 → $(BUILD_DIR)/$(BINARY)-linux-amd64"
	@echo "  make win      — Windows amd64 → $(BUILD_DIR)/$(BINARY)-windows-amd64.exe"
	@echo "  make cross    — 同时编译 linux + win"
	@echo "  make pack     — 生成 $(DEPLOY_DIR)/ ，zip 放到 $(DEPLOY_ZIP)"
	@echo "  make swagger  — 生成 Swagger → internal/swagger/"
	@echo "  make clean    — 删除 $(BUILD_DIR)/ $(OUT_DIR)/ $(DEPLOY_DIR)/"

build:
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY) .

linux:
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-linux-amd64 .

win:
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-windows-amd64.exe .

build-windows: win

cross: linux win
	@echo "→ $(BUILD_DIR)/"
	@ls -la $(BUILD_DIR)/

swagger:
	swag init -g internal/web/server.go --parseInternal -o internal/swagger

clean:
	rm -rf $(BUILD_DIR) $(OUT_DIR) $(DEPLOY_DIR) build dist

pack: win
	rm -rf $(DEPLOY_DIR) $(DEPLOY_ZIP)
	@mkdir -p $(DEPLOY_DIR) $(OUT_DIR)
	@cp $(BUILD_DIR)/$(BINARY)-windows-amd64.exe $(DEPLOY_DIR)/rattler.exe
	@cp config.yaml $(DEPLOY_DIR)/config.yaml
	@cp README.md $(DEPLOY_DIR)/README.md
	@cp DEPLOY.md $(DEPLOY_DIR)/DEPLOY.md
	@if [ -f config-win-asl.yaml ]; then cp config-win-asl.yaml $(DEPLOY_DIR)/; fi
	@if [ -f config-win-ncc.yaml ]; then cp config-win-ncc.yaml $(DEPLOY_DIR)/; fi
	@if [ -f config-test.yaml ]; then cp config-test.yaml $(DEPLOY_DIR)/; fi
	@if [ -f $(NSSM_ZIP) ]; then \
	  unzip -p $(NSSM_ZIP) nssm-2.24/win64/nssm.exe > $(DEPLOY_DIR)/nssm.exe; \
	else \
	  echo "error: $(NSSM_ZIP) missing, cannot pack nssm.exe"; \
	  exit 1; \
	fi
	@cd . && zip -r $(DEPLOY_ZIP) $(DEPLOY_DIR)
	@echo ""
	@echo "→ 部署目录: $(DEPLOY_DIR)/"
	@echo "→ 部署包:   $(DEPLOY_ZIP)"
	@ls -la $(DEPLOY_DIR)/

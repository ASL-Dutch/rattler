# SoftPak 历史文件压缩归档 Implementation Plan

> **For agentic workers:** Implement task-by-task. User asked to finish the feature in this session; do not commit unless asked.

**Goal:** 在 rattler 同仓增加独立归档进程、zip 查询下载、下载/搜索兼容 `keep-original=false`，以及 `/api` 规范别名。

**Architecture:** 主进程继续监听/MQ/HTTP；`rattler archive` 仅在窗口内把超期文件打成月度 zip。HTTP 查询走主服务。旧路径冻结，新接口与别名走 `/api/...`。

**Tech Stack:** Go 1.26、Cobra、Viper、Echo、logrus、标准库 `archive/zip`。不新增第三方依赖。

## Global Constraints

- 活跃期默认 3 个自然年；2026 年 cutoff = `2024-01-01 00:00:00` 本地时间
- 年龄只看 mtime；双份取更早 mtime
- zip 路径：`<root>/<source-id>/<YYYY>/<YYYY-MM>.zip`
- 窗口默认 `05:00`–`09:00`，到点做完当前月
- 归档日志：`{log.directory}/rattler-archive.log`，格式与主服务相同
- 旧接口路径/成功响应/失败状态码不改；已归档时旧接口正文补充提示
- 不从 zip 抽取单文件；Caddy 不纳入；不加 `/api/v1`
- 不自动归档「目录年月超期但 mtime 仍活跃」的备份文件，只盘点

## File map

| 文件 | 职责 |
|------|------|
| `internal/config/config.go` | `archive` 配置与路径解析 |
| `internal/config/logging.go` | 可切换日志文件（归档进程用） |
| `internal/archive/*.go` | cutoff、扫描配对、盘点、zip、窗口循环 |
| `cmd/archive.go` | `rattler archive` 子命令 |
| `internal/service/tax_bill_service.go` | 下载回退备份与 zip 提示 |
| `internal/service/search_file.go` | 双目录搜索、去重、已归档结果 |
| `internal/service/archive_query.go` | 列 zip、定位 zip、zip 内文件名查找 |
| `internal/web/handler/archive_handler.go` | `/api/archives` |
| `internal/web/server.go` | 新路由与别名 |
| `README.md` `DEPLOY.md` `Makefile` `config.yaml` | 文档与示例配置 |

---

### Task 1: 配置、cutoff、归档日志

**Files:** `internal/config/config.go`, `internal/config/logging.go`, `internal/archive/cutoff.go`, `internal/archive/cutoff_test.go`, `config.yaml`

- [ ] 增加 `ArchiveConfig` 与默认值：`active-years=3`，窗口 `05:00`/`09:00`
- [ ] `Cutoff(now, activeYears)`：`time.Date(year-(activeYears-1), 1, 1, 0,0,0,0, loc)`
- [ ] `InitLog` 保持；归档命令把日志切到 `rattler-archive.log`
- [ ] 测试：2026-12-24 + 3 年 → 2024-01-01；mtime 2023-12-31 应归档，2024-01-01 不归档

Run: `go test ./internal/archive/ -count=1`

### Task 2: 下载与搜索兼容 keep-original=false

**Files:** `internal/service/tax_bill_service.go`, `internal/service/tax_bill_service_test.go`, `internal/service/search_file.go`, `internal/service/search_file_test.go`, `internal/model/softpak_model.go`

- [ ] 测试：原名请求，文件只在 `backup/YYYY/MM/yyyyMM_原名.pdf` 时能找到
- [ ] 测试：原目录与备份都有时下载仍成功
- [ ] 搜索 TAX_BILL 同时扫 original + backup；一侧缺失不失败；去前缀去重，优先备份
- [ ] `SearchFileResult` 增加可选 `archived`、`archiveDownloadPath`

Run: `go test ./internal/service/ -count=1`

### Task 3: 归档工人

**Files:** `internal/archive/scan.go`, `pair.go`, `inventory.go`, `zip.go`, `worker.go`, `*_test.go`, `cmd/archive.go`, `cmd/root.go`

- [ ] 扫描、跳过 zip/staging、配对、超期判断
- [ ] 移动到 `.staging/YYYY-MM/`，打 zip 或追加，校验后删 staging
- [ ] 校验失败不删源/staging
- [ ] 窗口外不搬文件；窗口结束不开下一月
- [ ] 窗口开始只读盘点并写归档日志
- [ ] `rattler archive --config` 不启 HTTP/MQ

Run: `go test ./internal/archive/ -count=1`

### Task 4: 归档查询与已归档提示

**Files:** `internal/service/archive_query.go`, `archive_query_test.go`, `internal/web/handler/archive_handler.go`, `internal/web/handler/file_handler.go`, `tax_bill_handler.go`, `internal/web/server.go`

- [ ] `GET /api/archives?from&to&source`
- [ ] `GET /api/archives/:source/:year/:month/download`
- [ ] 税金单/Export 旧下载找不到时查 zip，正文提示路径
- [ ] 搜索命中 zip 内文件时标记 archived

Run: `go test ./internal/service/ ./internal/archive/ -count=1`

### Task 5: `/api` 别名

**Files:** `internal/web/server.go`, handlers as needed

- [ ] 注册规范别名，共用现有 handler
- [ ] 别名错误用 JSON；旧路径错误形态保持

### Task 6: 文档与打包

**Files:** `README.md`, `DEPLOY.md`, `Makefile`, `config.yaml`, spec status

- [ ] 功能、目录、注意事项、双服务、双日志
- [ ] pack 带 README + DEPLOY，不再把 Caddy 当必装
- [ ] `go test ./...` 与 `go build`

## Spec coverage

配置/双进程/cutoff/zip/窗口/盘点/下载搜索兼容/查询下载/别名/日志/文档均有对应任务。

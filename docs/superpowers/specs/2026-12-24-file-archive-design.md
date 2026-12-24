# SoftPak 历史文件压缩归档设计

日期：2026-12-24  
状态：已确认  
范围：rattler 仓库内实现；不新开独立项目

## 1. 目标

在 SoftPak 服务器上，对税金单与 Export 的历史文件做压缩归档，节省磁盘空间。归档后仍能按时间范围查找月度 zip 并整包下载，供历史查验。

同时保证：

- 现有业务调用方不改 URL、不改请求文件名，仍能下载近 3 年未归档的税金单与 Export。
- `keep-original=false` 后，调用方继续传原始文件名也能下到备份目录中的文件。
- 搜索与下载使用同一套目录真相，避免「能下载、搜不到」或反过来。

## 2. 非目标

- 不从 zip 中抽取单文件给旧下载接口。
- 不恢复或继续依赖 Caddy 静态站点（生产按已下线处理）。
- 不改旧接口的路径和成功响应。失败时保持原状态码，允许在正文中补充「已归档」说明。
- 不给 HTTP API 增加版本号（如 `/api/v1`）。
- 不自动归档「仅剩备份副本、且 mtime 被复制刷新」的可疑文件；只盘点并写进文档，人工确认。
- 不归档 Export / 税金单的**监听目录中仍在投递的活跃文件**；Export 只归档备份目录。税金单原目录中超过活跃期的历史文件要归档。

## 3. 已确认约束

| 项 | 约定 |
|----|------|
| 归档对象 | 税金单原目录、税金单备份目录、Export 备份目录 |
| 活跃期 | 自然年，默认近 3 年。例：2026 年内只归档 mtime `< 2024-01-01 00:00:00`（服务器本地时间）的文件 |
| 年龄依据 | 只用文件修改时间（mtime / LastWriteTime）。不用访问时间 |
| 双份年龄 | 原目录与备份目录视为同一逻辑文件时，取更早的 mtime |
| 未到期文件 | 先不动，包括历史上 `keep-original=true` 留下的双份 |
| zip 归组 | 按用于判断年龄的 mtime 的年、月 |
| zip 位置 | 独立归档根目录，不写回业务备份目录 |
| 查验 | 按时间范围列 zip，下载整包 |
| 已归档后的旧下载 | 返回明确提示，指向对应 zip |
| 执行窗口 | 默认 05:00–09:00；存量 catch-up 也遵守该窗口，接受连续多个清晨才能跑完 |
| 进程模型 | 同一仓库、同一份配置、两个进程：主服务 + `rattler archive` |
| 日志 | 归档进程单独日志文件，格式与主服务一致 |
| Caddy | 已下线，不纳入 |
| `keep-original` | 过渡期结束，上线后关闭；下载/搜索必须兼容关闭后的布局 |
| API | 方案 B：新接口走 `/api/...` 规范，并为现有接口增加规范别名；旧路径保留。暂不加版本段 |

## 4. 架构

```text
                 同一份 config.yaml
                        │
        ┌───────────────┴────────────────┐
        ▼                                ▼
 rattler.exe                      rattler.exe archive
 主服务（现有 NSSM）               归档服务（新 NSSM）
 监听 / MQ / HTTP                  仅窗口内：盘点、移动、打 zip
 现有下载与搜索（行为兼容）
 规范别名 + 归档查询/整包下载
        │                                │
        ▼                                ▼
 业务目录（活跃散文件）            独立归档根目录
 原目录 / 备份目录                 <root>/tax-bill-nl/2023/2023-05.zip
```

- 主服务不扫描、不移动、不压缩归档文件。
- 归档服务不提供 HTTP。
- 两个进程读同一份配置，避免两套目录真相。

建议 Windows 服务名：现有主服务保持现场名称（文档示例为 `RattlerService`）；归档服务为 `RattlerArchive`。

## 5. 配置

在现有 YAML 中新增 `archive` 段。源目录继续引用现有 `storage` / `watchers` 路径，不复制一份路径配置。

```yaml
archive:
  enabled: true
  root-dir: 'C:\RattlerArchive'
  active-years: 3
  window-start: "05:00"
  window-end: "09:00"
  sources:
    - id: tax-bill-nl
      kind: tax-bill
      country: NL
    - id: tax-bill-be
      kind: tax-bill
      country: BE
    - id: export-nl
      kind: export
      country: NL
    - id: export-be
      kind: export
      country: BE
```

路径解析：

- `tax-bill`：`storage.{cc}.tax-bill-original` + `storage.{cc}.tax-bill-backup`（backup 为空时回退旧字段 `tax-bill`）。
- `export`：仅 `storage.{cc}.export`（与 Export 备份目录一致）。

现场必须保证：

- `tax-bill-original` 与 `tax-bill-backup` 指向真实且通常不同的目录。
- 禁止把归档 `root-dir` 配进业务备份目录内部。
- 上线后将对应国家的 `watchers.pdf.*.keep-original` 设为 `false`。

未启用的国家（配置里 `enabled: false` 或路径为空）跳过对应 source。

## 6. 归档规则

### 6.1 扫描

- 递归扫描各 source 的源目录。
- 跳过 `.zip`、归档根目录、`.staging`。
- Export 不扫描监听目录。

### 6.2 逻辑文件配对

- 去掉 basename 上的 `yyyyMM_` 前缀后，按不区分大小写的原名视为同一份。
- zip 内只保留一份：若备份侧存在，保留备份文件名（通常带 `yyyyMM_`）；否则保留原目录文件名。

### 6.3 是否归档

- 计算该逻辑文件的年龄 mtime：多份时取最早者。
- 截止时刻：`当年 1 月 1 日 00:00:00` 再减去 `(active-years - 1)` 年。`active-years=3` 且当前年为 2026 时，截止为 `2024-01-01 00:00:00`，即归档 2023-12-31 及以前。
- 年龄 mtime `>=` 截止时刻：整组不动。

说明：`active-years: 3` 表示保留当前自然年及之前共 3 个自然年。2026 年保留 2024、2025、2026。

### 6.4 月度 zip 路径

```text
<archive.root-dir>/<source-id>/<YYYY>/<YYYY-MM>.zip
```

例：`C:\RattlerArchive\tax-bill-nl\2023\2023-05.zip`

年月取年龄 mtime 的年、月，与业务文件名中的 `yyyyMM_` 或备份目录 `YYYY/MM` 可以不一致。查验以 zip 路径上的年月为准。

### 6.5 单月处理顺序

1. 处理前检查归档盘空闲空间，不足以容纳该月 staging + zip 则记录错误并停止本 source，不删源文件。
2. 将该月候选文件移动到 `<root-dir>/<source-id>/.staging/<YYYY-MM>/`。
3. 写入临时 zip，再替换为正式 `YYYY-MM.zip`；若该月 zip 已存在，将新文件追加进去（已在包内的同名文件跳过）。
4. 打开 zip，核对本批文件均在包内。
5. 校验通过后删除 staging 散文件。
6. 任一步失败：不删除仍在源目录或 staging 中的文件，写错误日志，下一窗口重试。

处理顺序：每个 source 从最老的超期年月做到最近的超期年月。

### 6.6 窗口

- 仅在 `[window-start, window-end)` 内执行归档动作。窗口外进程可驻留，但不扫盘搬移。
- 到达 `window-end` 时：若正在处理某月，做完该月校验后停止，不开下一月。
- 时区：服务器本地时间。

### 6.7 存量 catch-up

与日常增量同一套逻辑，不另做抢业务时间的特殊模式。

归档服务在首次真正移动前先做只读盘点，写入归档日志：

- 各 source 超期文件数、总体积
- 按 mtime 年/月分布
- 原目录与备份重复数
- 「备份路径已是超期 `YYYY/MM`，但 mtime 仍在活跃期内」的文件数（疑似 `CopyFile` 刷新 mtime）

最后一类第一期只报告，不自动归档。

## 7. 下载与搜索兼容

调用方继续使用现有路径和原始文件名。

### 7.1 税金单下载

适用：

- `GET /download/pdf/:origin/:target?dc=`
- `GET /api/tax-bills/:country/download/:filename`
- 规范别名见第 8 节

无 `yyyyMM_` 前缀时：

1. 原目录原名  
2. 备份树 `yyyyMM_原名`  
3. 备份根目录兜底  
4. 仍没有：在对应 `tax-bill-{cc}` 的 zip 文件名中查找。若已进包：旧接口保持原 HTTP 状态（旧 PDF 下载仍为 404），响应正文写明已归档及 zip 下载路径；规范别名返回 JSON 错误体，并带 `archiveDownloadPath`。

有 `yyyyMM_` 前缀时：先备份 `YYYY/MM/` 全名，再按现有去前缀规则查原目录，然后同样回退 zip。

`keep-original=true` 时第 1 步通常即可命中，对外行为与现在一致。  
`keep-original=false` 时新文件第 1 步未命中，第 2 步从备份取得，上层仍拿到 PDF 流。

### 7.2 Export 下载

现有 `GET /download/xml/:dc/:filename` 仍按备份目录 `YYYY/MM/` 取文件。文件已归档时，保持该旧接口原状态码习惯的同时，正文提示 zip 路径。规范别名用 JSON 错误体。

### 7.3 搜索

`POST /search/file` 请求体不变。

- `TAX_BILL`：同时搜索原目录与备份目录。请求带 `year`/`month` 时，备份侧按 `YYYY/MM` 收窄；原目录平铺，按文件名匹配。
- `EXPORT_XML`：搜索 Export 备份目录，年/月行为与现在一致。
- 同一逻辑文件两处都在：按去前缀原名去重，优先保留备份侧记录。
- 磁盘已无、但 zip 中存在：结果中仍返回该文件名，并增加可选字段 `archived=true`、`archiveDownloadPath`。旧字段保持不变。多返回字段，旧调用方忽略即可。

某一侧目录不存在时，搜索另一侧；两侧都不存在才报错。

## 8. HTTP 接口规范

### 8.1 原则

- 旧路径冻结：路径、状态码、响应体不改（第 7 节规定的「已归档提示」只扩展失败正文/JSON 可选字段，不改成功下载的文件流）。
- 新接口与别名：前缀 `/api/`，资源复数名词，国家放路径，JSON 字段 camelCase。
- 新接口错误：HTTP 状态码 + `{ "status": "fail", "errors": ["..."] }`。
- 文件下载成功：直接回文件流。
- 不加 `/v1`。出现必须让新旧调用方并行的破坏性变更时，再引入 `/api/v2`。

### 8.2 新接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/archives` | 查询参数 `from`、`to`（`YYYY-MM`），可选 `source` |
| GET | `/api/archives/:source/:year/:month/download` | 下载 `YYYY-MM.zip` |

列表项字段：`source`、`year`、`month`、`zipName`、`size`、`fileCount`、`downloadPath`。

`from`/`to` 按 zip 归组年月过滤，闭区间。

### 8.3 规范别名（旧路径同时保留）

| 现网路径 | 规范别名 |
|----------|----------|
| `GET /download/pdf/:origin/:target?dc=` | `GET /api/tax-bills/:country/files/:filename` |
| `GET /api/tax-bills/:country/download/:filename` | 保留；可视为已接近规范的现行入口 |
| `GET /download/xml/:dc/:filename` | `GET /api/export-files/:country/files/:filename` |
| `POST /search/file` | `POST /api/files/search` |
| `GET /export/list/:dc` | `GET /api/export-files/:country` |
| `POST /export/remover/:dc` | `POST /api/export-files/:country/resend` |

别名与旧路径进入同一 handler，成功语义相同。别名的错误响应使用 JSON 规范；旧路径错误响应保持原样。

`:filename` 使用调用方当前的原始文件名，不要求带 `yyyyMM_`。若文件名含点号，按 Echo 对 path 参数的现有方式注册，必要时用能匹配带后缀文件名的路由写法，保证 `xxx.pdf` 可下载。

## 9. 日志

主服务：维持现状。

- 目录：`log.directory`
- 文件：可执行文件名 + `.log`，按天滚动，保留 15 天
- 格式：logrus `TextFormatter`，`FullTimestamp`，时间 `2006-01-02 15:04:05.000`，`DisableQuote: true`

归档服务：不写主服务日志文件。

- 文件：`{log.directory}/rattler-archive.log`，同样按天滚动，保留 15 天
- 格式、级别：与主服务相同，级别沿用 `log.level`
- 每条业务日志至少包含能定位的 `source`、`action`、`path`、`mtime`、`zip`、`result` 之一组
- zip 查询/下载走主 HTTP，记主服务日志

示例：

```text
time=2026-12-24 05:00:01.023 level=info msg="archive window open" start=05:00 end=09:00 cutoff=2024-01-01
time=2026-12-24 05:01:12.441 level=info msg="archive file staged" source=tax-bill-nl path=C:/TaxBillBackup/nl/2023/05/202305_xxx.pdf mtime=2023-05-18 09:12:03 zip=C:/RattlerArchive/tax-bill-nl/2023/2023-05.zip
time=2026-12-24 05:08:03.110 level=info msg="archive zip verified" source=tax-bill-nl zip=C:/RattlerArchive/tax-bill-nl/2023/2023-05.zip files=128 result=ok
time=2026-12-24 09:00:02.008 level=info msg="archive window close" reason=end-time current_month_finished=true
```

## 10. 错误处理

- 窗口外不搬文件。
- 空间不足、移动失败、zip 校验失败：不删源文件，记归档错误日志，下一窗口重试。
- 到点做完当前月。
- 未归档且找得到：下载成功行为与现在一致。
- 已归档：提示 zip 路径，不假装文件仍在原目录。
- 查找过程继续打主服务日志，记录原目录、备份目录与每一步结果。

## 11. 文档与部署包

更新并随 Windows 部署包提供：

1. `README.md`：当前完整功能（监听/MQ、下载、搜索、归档、接口、配置）。Caddy 标明已下线。
2. `DEPLOY.md`：两个 Windows 服务；各目录作用（监听、原目录、备份、import、日志、临时、归档根、staging）；活跃期与窗口；只保留一份进 zip；`keep-original=false`；存量需多个清晨；已归档后的下载提示；两个日志文件；不要手工改 staging；不要把归档根配进业务目录。

部署说明写明：调用方继续传原始文件名，不必改成 `yyyyMM_`。旧 URL 继续可用，新接入优先 `/api/...`。

Makefile `pack` 带上更新后的 `README.md` 与 `DEPLOY.md`。Caddy 不再作为必打组件；旧 Caddy 说明改为历史附录，避免现场按旧文档安装。

现场配置文件若含连接口令，文档只写配置项名称，不写秘密值。

## 12. 测试

最小自动化检查：

- 税金单下载：仅原目录有、仅备份有（模拟 `keep-original=false`）、两处都有；请求使用无前缀原名。
- 搜索：两处都扫、去重、带年/月；一侧目录缺失时仍能搜另一侧。
- 归档：未超期不动；超期才动；双份只进 zip 一份；zip 校验失败不删源；窗口截止不开下一月；自然年 cutoff。
- 归档查询：按 `from`/`to`/`source` 列出 zip；下载整包。
- 旧下载路径在文件仍为散文件时，成功响应与现在一致。

## 13. 已知上限

- rattler 现行 `CopyFile` 不保留源 mtime。只剩备份副本时，文件可能显得比真实业务年龄更年轻，从而留在活跃期。盘点会统计这类「目录年月已超期但 mtime 仍活跃」的文件，需人工决定是否补归档。
- 纯 mtime 归组意味着 zip 月份可能不是 SoftPak 业务月份。
- 05:00–09:00 处理 2019 年以来的存量时，完成时间取决于文件量和磁盘速度，可能持续多日。
- 旧 PDF 下载失败仍是文本 404，旧 Export 找不到仍是其原有状态；只有规范别名和新接口使用统一 JSON 错误体。

## 14. 实现顺序建议

1. 配置与目录解析、日志分流  
2. 下载/搜索兼容 `keep-original=false`（先稳住现网）  
3. 归档工人：盘点、窗口、按月 zip  
4. 归档查询下载与旧接口的已归档提示  
5. `/api` 别名  
6. README / DEPLOY / 打包清单  

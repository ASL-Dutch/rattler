# Rattler

Rattler 是 SoftPak 报关中间件：监听 Export XML 与税金单 PDF，经 RabbitMQ 收发；提供 HTTP 下载。超期历史文件由独立进程 `rattler archive` 打成月度 zip。Caddy 已下线，下载走 rattler HTTP。

Windows 生产部署见 [DEPLOY.md](DEPLOY.md)。

---

## 1. 功能

| 功能 | 说明 |
| ---- | ---- |
| Export 发送 | 监听 NL/BE 的 Export XML，文件写稳后发到导出队列，并备份 |
| Import 接收 | 消费导入队列，把 XML 写到 `import.xml-dir` 供 SoftPak 读取 |
| 税金单 | 监听 PDF，备份到 `backup-dir/YYYY/MM/`（文件名可带 `yyyyMM_` 前缀） |
| 下载 / 搜索 | HTTP 按文件名取税金单、Export；可搜索 |
| 历史归档 | `rattler archive` 在窗口内把超期文件打成 zip，并提供按年月查询与整包下载 |

税金单仅文件名含 `DI-18` 的会解析并发布 MQ；其余仍备份。

---

## 2. 工程结构

```text
cmd/                 CLI：主服务、archive、rabbitmq
internal/            业务代码
  archive/           归档扫描、打 zip、窗口循环
  config/            YAML 加载
  web/               HTTP 与 handler
  swagger/           Swagger 生成物（make swagger）
docs/                工程文档（设计、历史 Caddy）
config.yaml          本地示例配置
config-test.yaml     测试环境（本机，不入库）
config-win-*.yaml    Windows 现场配置（本机，不入库）
tmp/                 本地过程数据与编译产物，不入库
deploy/              make pack 生成的部署物料，不入库
Makefile             编译、打包、生成 Swagger
DEPLOY.md            Windows + NSSM 部署
```

---

## 3. 配置

默认读 `.rattler.yaml`，也可用 `--config` 指定。本地示例见 `config.yaml`。

### 3.1 常用段

| 段 | 作用 |
| -- | ---- |
| `port` | HTTP 端口，默认 7003 |
| `log.directory` | 主服务日志目录；归档日志为同目录 `rattler-archive.log` |
| `tmp-dir` | 临时目录 |
| `watchers.export.*` | Export 监听目录与备份目录 |
| `watchers.pdf.*` | 税金单监听、备份；`keep-original` 现应设为 `false` |
| `storage.*.tax-bill-original` | 税金单原目录（平铺历史文件） |
| `storage.*.tax-bill-backup` | 税金单备份根目录，须与 `watchers.pdf.*.backup-dir` 一致 |
| `storage.*.export` | Export 备份目录，下载与归档都用它 |
| `import.xml-dir` | Import XML 落盘 |
| `rabbitmq` | 连接与队列。密码含特殊字符时，整段 `url` 用单引号 |
| `archive` | 归档开关、根目录、活跃年数、时间窗口 |

`storage` 给 Web 下载和归档用，`watchers` 给监听用。税金单原目录、备份目录必须分开配。

### 3.2 归档目录从哪里来

**归档不单独配置原始目录或备份目录。** `archive` 段只配开关、zip 输出根目录、活跃年数和时间窗口。源文件目录一律从 `storage` 读取，不会去读 `watchers` 里的路径。

| 归档扫描 | 读取的配置 | 不读取 |
| -------- | ---------- | ------ |
| 税金单 NL/BE | `storage.{nl\|be}.tax-bill-original` 与 `tax-bill-backup` | `watchers.pdf.*.watch-dir` / `backup-dir` |
| Export NL/BE | 仅 `storage.{nl\|be}.export` | `watchers.export.*.watch-dir` |

因此必须保证：

- `storage.*.tax-bill-original` 与税金单原目录一致（通常等于 `watchers.pdf.*.watch-dir`）
- `storage.*.tax-bill-backup` 与 `watchers.pdf.*.backup-dir` 一致
- `storage.*.export` 与 `watchers.export.*.backup-dir` 一致

若 `storage` 和监听备份路径写成两个不同目录，新文件会进监听备份目录，归档却去扫 `storage`，超期文件不会被打进 zip。

### 3.3 `archive.sources` 怎么用

多数现场**不用写** `sources`。省略后，程序按已启用的监听自动生成来源，再按上表去 `storage` 取目录：

| 自动 id | 生成条件 |
| ------- | -------- |
| `tax-bill-nl` / `tax-bill-be` | 对应国家税金单监听已启用，且 `storage` 里配了原目录或备份目录 |
| `export-nl` / `export-be` | 对应国家 Export 监听已启用，且 `storage.*.export` 非空 |

某国 `watchers.pdf.be.enabled: false` 时，不会生成 `tax-bill-be`。NCC 只开 NL 就会只归档 NL。

只有要**排除**某个来源时才手写，例如只归档荷兰税金单：

```yaml
archive:
  enabled: true
  root-dir: C:/RattlerArchive
  sources:
    - id: tax-bill-nl
      kind: tax-bill
      country: NL
```

`id` 会成为 zip 子目录名，也是 `/api/archives` 里的 `source`。**不要把磁盘路径写进 `sources`。**

活跃期默认近 3 个自然年：2026 年则归档 mtime 早于 `2024-01-01` 的文件。窗口默认 `05:00`–`09:00`。zip 路径：`<root-dir>/<id>/<YYYY>/<YYYY-MM>.zip`。`root-dir` 是 zip 输出位置，不要放进业务备份目录内部。

---

## 4. 接口

详细字段见运行后的 Swagger：`http://localhost:7003/swagger/index.html`。

旧路径保持兼容。新接入优先用右侧别名。

| 功能 | 兼容路径 | 规范路径 |
| ---- | -------- | -------- |
| 税金单下载 | `GET /download/pdf/:origin/:target?dc=NL\|BE` | `GET /api/tax-bills/:country/files/:filename` |
| 税金单下载（旧新） | `GET /api/tax-bills/:country/download/:filename` | 同上 |
| Export 下载 | `GET /download/xml/:dc/:filename` | `GET /api/export-files/:country/files/:filename` |
| 文件搜索 | `POST /search/file` | `POST /api/files/search` |
| Export 列表 | `GET /export/list/:dc` | `GET /api/export-files/:country` |
| Export 重发 | `POST /export/remover/:dc` | `POST /api/export-files/:country/resend` |
| 归档列表 | — | `GET /api/archives?from=YYYY-MM&to=YYYY-MM&source=` |
| 归档下载 | — | `GET /api/archives/:source/:year/:month/download` |

调用方继续传原始文件名，不必改成 `yyyyMM_` 前缀。`keep-original: false` 时，下载会先查原目录，再查备份目录。

税金单查找顺序（简）：带 `yyyyMM_` 的请求先查对应 `backup/YYYY/MM/`；无前缀则先查原目录，再在备份树匹配 `*_原名`。磁盘已归档时，旧下载接口保持原失败状态码，正文提示 zip 下载路径。归档 zip 只整包下载，不抽取单文件。

---

## 5. 运行

```bash
rattler --config config.yaml
rattler archive --config config.yaml
```

主服务：HTTP + MQ + 监听。归档必须另起进程。

```bash
make build          # 当前平台 → tmp/build/
make win            # Windows amd64
make pack           # 生成 deploy/，zip 在 tmp/out/
make swagger        # 生成 internal/swagger/
```

---

## 6. 归档如何执行

归档由独立进程 `rattler archive` 常驻执行，和主服务读同一份配置。它不会替代监听或下载。

### 6.1 什么时候动手

进程大约每 30 秒看一次当前时间（服务器本地时间）：

- **窗口外**（默认 09:00 到次日 05:00）：不扫盘、不搬文件，只休眠。
- **窗口内**（默认 05:00–09:00）：开始一轮归档。
- 到了窗口结束时刻：如果正在处理某个月，会把该月做完并校验，然后停下，不再开下一个月。

所以历史文件很多时，会连续多个清晨处理，属正常。

### 6.2 一轮里做什么

窗口打开后，按下面顺序执行：

1. **盘点（只读）**  
   扫描各来源目录，在 `rattler-archive.log` 里记下：超期文件数、体积、按年月分布、原目录与备份重复数。此时还不移动文件。

2. **确定扫哪里**  
   税金单扫 `storage` 的原目录和备份目录；Export 只扫 `storage.*.export`。不扫 Export 监听目录，也不读 `watchers` 路径。

3. **把同一份文件认成一组**  
   去掉文件名上的 `yyyyMM_` 前缀后，按原名配对。原目录和备份目录各有一份时，视为同一文件。年龄取这组里**最早**的修改时间。打进 zip 时优先保留备份目录那一份（通常带 `yyyyMM_` 前缀）。

4. **判断是否超期**  
   默认保留近 3 个自然年。2026 年的截止时刻是 `2024-01-01 00:00:00`：修改时间早于它的才归档，当天及之后的留下。只看 mtime，不看目录名或文件名里的年月。

5. **按月份打包**  
   超期文件按 mtime 的年、月分组，从最老的月份做到最近的月份。例如：
   `C:/RattlerArchive/tax-bill-nl/2023/2023-05.zip`  
   这里的 `2023-05` 是文件 mtime 的年月，不一定等于备份目录 `YYYY/MM`。

6. **单月处理**  
   对每一个月：
   1. 检查归档盘空间，不够就停，源文件不动。
   2. 把该保留的那一份移到 `<root-dir>/<id>/.staging/<YYYY-MM>/`。
   3. 写入或追加到该月 zip；包内已有同名文件则跳过。
   4. 打开 zip，确认这批文件都在包里。
   5. 校验通过后，删除 staging 散文件，并删除另一侧重复副本。
   6. 任一步失败：不删仍在源目录或 staging 里的文件，写错误日志，下一窗口再试。

### 6.3 归档之后怎么取文件

- 散文件已不在原目录/备份目录。
- 按文件名下载会失败，正文提示对应 zip 路径。
- 查验用 `GET /api/archives?from=YYYY-MM&to=YYYY-MM` 列出 zip，再整包下载。不提供从 zip 抽出单个文件。

日志看 `{log.directory}/rattler-archive.log`。出现 `inventory` 表示在盘点，`archive file staged` 表示开始搬文件，`archive zip verified` 表示该月 zip 已校验通过。

---

## 7. 归档重要事项

1. **归档不另配源目录。** 税金单扫 `storage` 的原目录+备份目录；Export 只扫 `storage.*.export`。`archive.root-dir` 只放生成的 zip。
2. **`storage` 必须和监听备份路径一致。** 归档不读 `watchers` 路径；两边不一致时，文件会留在监听备份目录里，归档扫不到。
3. **主服务和归档服务必须同时运行，且共用同一份配置。** 只启 `rattler` 不会打 zip。
4. **只按文件修改时间判断是否超期。** 默认保留近 3 个自然年；目录名里的年月不作为归档依据。
5. **同一文件在原目录和备份目录各有一份时，zip 里只留一份。**
6. **已归档后不能再按单文件下载。** 旧下载接口保持原失败状态码，正文提示 zip 路径；查验用 `/api/archives` 整包下载。
7. **不要手工改 `<root-dir>/<id>/.staging`。** 那是打 zip 的暂存区。
8. **历史存量会连续多个清晨处理。** 窗口仍是 05:00–09:00，属预期。
9. **目录年月已超期、但 mtime 仍在活跃期的文件，第一期只盘点、不自动归档。**
10. 上线后 `keep-original` 设为 `false`。调用方继续传原始文件名。

其他注意：`tax-bill-original` 与 `tax-bill-backup` 必须分开；Windows 路径含反斜杠时给 YAML 值加引号。

# Rattler 部署文档（Windows + NSSM）

主服务与归档服务都要用 NSSM 装成 Windows 服务。配置项含义见 [README.md](README.md)。

---

## 1. 准备

- Windows 10/11 或 Windows Server 64 位
- RabbitMQ 已可用，账号有对应交换机和队列权限
- 本机执行 `make pack`，得到 `deploy/`（或 `tmp/out/rattler-deploy-windows-amd64.zip`）

`deploy/` 内含：`rattler.exe`、`nssm.exe`、`config.yaml` 模板、现场配置（若打包机上有）、`README.md`、本文件。

把这些文件放到例如 `C:\Rattler\`。`nssm.exe` 与 `rattler.exe` 放同一目录即可，不必加入 PATH。

现场目录示例：

| 用途 | 示例 |
| ---- | ---- |
| 程序与配置 | `C:\Rattler\` |
| 日志 / 临时 | `C:\RattlerTmp\log\`、`C:\RattlerTmp\tmp\` |
| 税金单备份 | 与 `watchers.pdf.*.backup-dir`、`storage.*.tax-bill-backup` 一致 |
| 归档 zip 根目录 | `C:\RattlerArchive`（独立目录，不要放进备份目录内部） |

先建好日志、临时、监听、备份、import、归档根目录。

---

## 2. 配置

用现场配置覆盖 `C:\Rattler\config.yaml`。注意：

- 路径含 `\` 时给值加引号，或改用 `/`
- `storage.*.tax-bill-original` 与 `tax-bill-backup` 必须分开，且 backup 与监听备份目录一致
- `storage.*.export` 必须与 `watchers.export.*.backup-dir` 一致
- `keep-original: false`
- `archive.enabled: true`，`archive.root-dir` 指向独立归档目录
- **归档不另配源目录。** 扫描路径只取自 `storage`，不取自 `watchers` 里的目录
- **不必写 `archive.sources`**。省略后按已启用的 NL/BE 监听自动生成。只有要排除某个来源时才手写，且不要把磁盘路径写进 `sources`

前台试跑：

```cmd
cd C:\Rattler
rattler.exe --config C:\Rattler\config.yaml
```

确认能连 RabbitMQ、监听目录和端口正常后，再装服务。试跑时先停掉，避免和即将安装的服务抢端口。

---

## 3. 用 NSSM 安装主服务

以下命令均需**管理员** CMD 或 PowerShell。

### 3.1 安装

```cmd
cd C:\Rattler
.\nssm.exe install RattlerService "C:\Rattler\rattler.exe" --config "C:\Rattler\config.yaml"
.\nssm.exe set RattlerService AppDirectory "C:\Rattler"
.\nssm.exe start RattlerService
```

- `RattlerService`：服务名，可自拟；升级时沿用现场已有名称
- 第一个路径：`rattler.exe` 完整路径
- `--config`：配置文件完整路径

也可用 GUI：`.\nssm.exe install RattlerService`，在 Application 中填写 Path、Startup directory、Arguments（`--config "C:\Rattler\config.yaml"`）。

### 3.2 常用命令

| 操作 | 命令 |
| ---- | ---- |
| 启动 | `.\nssm.exe start RattlerService` |
| 停止 | `.\nssm.exe stop RattlerService` |
| 重启 | `.\nssm.exe restart RattlerService` |
| 状态 | `.\nssm.exe status RattlerService` |
| 修改 | `.\nssm.exe edit RattlerService` |
| 删除 | `.\nssm.exe remove RattlerService confirm` |

也可用 `net start` / `net stop` / `sc query`。开机自启：NSSM 默认自动，可在 `services.msc` 中确认。

---

## 4. 用 NSSM 安装归档服务

归档必须另装一个服务，避免打 zip 占用主进程。主服务和归档服务必须使用**同一份** `config.yaml`。

归档如何执行：

1. `RattlerArchive` 常驻。窗口外（默认 09:00–次日 05:00）不搬文件。
2. 进入 05:00–09:00 后，先只读盘点并写 `rattler-archive.log`，再开始搬文件。
3. 税金单扫 `storage` 原目录+备份目录；Export 只扫 `storage.*.export`。不要在 `archive` 下另配源目录。
4. 同一文件两处都有时只打一份进 zip。是否超期只看 mtime，默认保留近 3 个自然年。
5. 按 mtime 年月生成 `<root-dir>/<source>/<YYYY>/<YYYY-MM>.zip`。先移到 `.staging`，写入 zip 并校验，通过后才删散文件。
6. 到 09:00 时做完当前月就停，剩余文件次日清晨继续。
7. 归档后不能再按单文件下载，查验走 `/api/archives` 整包下载。

现场注意：`storage` 必须与监听备份路径一致；不要改 `.staging`；`archive.root-dir` 不要放进业务备份目录。

```cmd
cd C:\Rattler
.\nssm.exe install RattlerArchive "C:\Rattler\rattler.exe" archive --config "C:\Rattler\config.yaml"
.\nssm.exe set RattlerArchive AppDirectory "C:\Rattler"
.\nssm.exe start RattlerArchive
```

Arguments 必须是：`archive --config "C:\Rattler\config.yaml"`。

归档日志：`{log.directory}\rattler-archive.log`。只在 `05:00`–`09:00` 搬文件。窗口外进程仍在，但不会归档。

管理命令与主服务相同，把服务名换成 `RattlerArchive`。

---

## 5. 升级

1. `.\nssm.exe stop RattlerService` 与 `.\nssm.exe stop RattlerArchive`
2. 替换 `rattler.exe`（配置文件按需更新，保留现场路径和账号）
3. 再启动两个服务
4. 看主服务日志和 `rattler-archive.log`

---

## 6. 检查清单

1. RabbitMQ 可连，队列权限正确
2. 目录已创建；`storage` 原目录/备份目录分离，且与监听备份路径一致；`keep-original: false`；`archive.root-dir` 独立
3. 前台试跑通过
4. `RattlerService` 为 Running，HTTP 下载可用
5. `RattlerArchive` 为 Running
6. 窗口内 `rattler-archive.log` 有盘点或归档记录

---

## 7. 常见问题

- **服务起不来**：核对 exe、config 完整路径；看 NSSM I/O 或 `log.directory`
- **连不上 RabbitMQ**：核对 `rabbitmq.url`、防火墙；密码含特殊字符时用单引号
- **税金单 404**：用原始文件名；核对 original/backup 目录。正文若提示 zip 路径，到 `/api/archives` 下整包
- **归档不搬文件**：是否在窗口内、`archive.enabled` 是否为 true、监听国家是否启用；并核对 `storage` 是否指向真实备份目录（归档不读 `watchers` 路径）。看 `rattler-archive.log`
- **找不到 nssm**：在 `C:\Rattler` 下用 `.\nssm.exe`

Caddy 已下线。旧说明见 [docs/history/caddy/](docs/history/caddy/README.md)。

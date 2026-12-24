# Caddy 历史材料（已下线，保留备查）

本目录保存 rattler 曾经配套使用的 Caddy 静态税金单服务材料。  
**不是现行部署组件。** 当前下载入口是 rattler HTTP API。

保留原因：Caddy 可能仍残留在某台 SoftPak 服务器上，只是日常检查时被忽略。排障或下线前先核对这些文件，避免遗漏。

## 目录内文件

| 文件 | 原位置 | 说明 |
| ---- | ------ | ---- |
| `Caddyfile` | 仓库根 | 开发用双根静态配置，路径仍写着当时的 `out/` |
| `Caddyfile-win` | 仓库根（曾被 gitignore） | Windows / NCC 风格路径示例 |
| `Caddyfile-dev` | 仓库根 | 另一份开发配置 |
| `CADDY_README.md` | 仓库根 | 当时的使用说明 |
| `DEPLOY-windows.md` | `DEPLOY.md` 旧章节 | Windows 安装、NSSM 服务名 `CaddyTax` |

## 现场核对（防止漏记仍在用）

在 SoftPak Windows 服务器上检查：

```powershell
Get-Service | Where-Object { $_.Name -match 'caddy|CaddyTax' -or $_.DisplayName -match 'caddy' }
Get-Process | Where-Object { $_.ProcessName -match 'caddy' }
```

若服务或进程仍在，先确认是否还有调用方使用 `nl.tax.local` / `be.tax.local` 这类静态 URL，再决定停服。不要按本目录材料重新安装。

## 与现行目录的关系

本地开发过程数据已从 `out/` 迁到 `tmp/`。本目录中的 Caddyfile 仍保留当年路径，作为历史记录，不再跟随现行 `config.yaml` 修改。

# 历史文档：Windows 上用 Caddy 发布税金单（已下线）

本文从 `DEPLOY.md` 移出，仅用于记录曾经的部署方式。新部署不要再安装 Caddy。若现场仍发现 `CaddyTax` 服务或 `nl.tax.local` / `be.tax.local` 访问，先核对该文档再决定是否下线。

## 四（旧）、使用 Caddy 将税金单目录部署为静态文件服务

Rattler 自带 HTTP 接口可下载税金单；若需要**固定 URL、域名或外网访问**，可将税金单所在目录用 **Caddy** 以静态站点方式对外提供，由 Caddy 直接读文件，减轻 Rattler 压力。

### 4.1 税金单目录与双根逻辑（按日期 + 不按日期）

**业务背景（ASL 等）**：存在大量历史税金文件在**原路径**（平铺目录），无法一次性全部迁移到按年月的备份路径。因此 Caddy 需**同时支持**两种访问方式：

| 访问方式     | URL 示例          | 文件实际位置                        |
| ------------ | ----------------- | ----------------------------------- |
| **按日期**   | `/202505_xxx.pdf` | `backup-dir/2025/05/202505_xxx.pdf` |
| **不按日期** | `/old_file.pdf`   | 原路径根目录下的 `old_file.pdf`     |

- **按日期根**：对应 config 中 `watchers.pdf.*.backup-dir`，Rattler 将新税单按 `YYYY/MM/YYYYMM_xxx.pdf` 归档到此。
- **不按日期根（原路径）**：对应 config 中 `storage.*.tax-bill` 或 `watchers.pdf.*.watch-dir`，历史平铺文件及（当 `keep-original: true` 时）新文件均在此目录。

**keep-original 与 Caddy 原路径**（config 中 `watchers.pdf.nl/be.keep-original`）：

- `keep-original: true`：新税单在监听目录**保留原文件**，并复制到 backup-dir。原路径（watch-dir / storage.tax-bill）既有历史文件也有新文件，适合作为 Caddy 的「不按日期」根目录。
- `keep-original: false`：新税单**移动**到 backup-dir，原路径仅剩历史文件。若将原路径配置为 Caddy 默认根，则历史文件仍可通过「不按日期」URL 访问，新文件通过「按日期」URL 在 backup 下访问。

配置 Caddy 时，**默认根**应填 config 中对外提供税金单的**原路径**（即 `storage.*.tax-bill`，通常与 watch-dir 一致或为业务指定目录），**按日期**请求仍从 backup-dir 提供。

### 4.2 安装 Caddy（Windows）

1. **下载**
   - 打开 Caddy 官方 GitHub Releases：[https://github.com/caddyserver/caddy/releases](https://github.com/caddyserver/caddy/releases)。
   - 选择**最新稳定版本**（页面中标记为 **Latest** 的 release，如 v2.10.2），下载 Windows 64 位对应资产（如 `caddy_2.10.2_windows_amd64.zip`）。
2. **解压并放置**
   - 解压后将 `caddy.exe` 放到固定目录（如 `C:\Caddy\` 或与 Caddyfile 同目录），可按需加入系统 PATH 便于命令行调用。

### 4.3 Caddyfile 示例（Windows 路径，双根）

项目内 **Caddyfile-win** 已实现「按日期 + 不按日期」双根，路径需按本机 config 中 `storage.*.tax-bill`、`watchers.pdf.*.backup-dir` 等修改。

下面示例中：

- **按日期根**：NL/BE 均为 `C:/RattlerSoftpak/backup/pdf/nl`、`be`（backup-dir）。
- **不按日期根（原路径）**：NL 为 `C:/SP/cust/NCC/pdf`，BE 为 `C:/RattlerSoftpak/interface/taxbill`，与 config 中 `storage.tax-bill` / watch-dir 对应，供历史平铺文件及（当 keep-original 为 true 时）新文件访问。

```caddyfile
{
	admin off
}

# NL：按日期 → backup；不按日期 → 原路径
nl.tax.local:80 {
	log {
		output file C:/RattlerSoftpak/log/caddy/nl-access.log
		format json
		level INFO
	}
	@dated_files {
		path_regexp dated_pattern ^/(20[0-9]{2})(0[1-9]|1[0-2])_(.*)$
	}
	handle @dated_files {
		root * C:/RattlerSoftpak/backup/pdf/nl
		rewrite * /{http.regexp.dated_pattern.1}/{http.regexp.dated_pattern.2}/{http.regexp.dated_pattern.1}{http.regexp.dated_pattern.2}_{http.regexp.dated_pattern.3}
		file_server
	}
	handle {
		root * C:/SP/cust/NCC/pdf
		file_server
	}
	header -Server
}

# BE：按日期 → backup；不按日期 → 原路径
be.tax.local:80 {
	log {
		output file C:/RattlerSoftpak/log/caddy/be-access.log
		format json
		level INFO
	}
	@dated_files {
		path_regexp dated_pattern ^/(20[0-9]{2})(0[1-9]|1[0-2])_(.*)$
	}
	handle @dated_files {
		root * C:/RattlerSoftpak/backup/pdf/be
		rewrite * /{http.regexp.dated_pattern.1}/{http.regexp.dated_pattern.2}/{http.regexp.dated_pattern.1}{http.regexp.dated_pattern.2}_{http.regexp.dated_pattern.3}
		file_server
	}
	handle {
		root * C:/RattlerSoftpak/interface/taxbill
		file_server
	}
	header -Server
}
```

说明：

- 域名/端口：在本机 hosts 或内网 DNS 将 `nl.tax.local`、`be.tax.local` 指到本机，或改用 `:8080` 等端口。
- **按日期**：`/202505_xxx.pdf` 在对应站点的 backup 根下查找 `2025/05/202505_xxx.pdf`。
- **不按日期**：`/任意文件名.pdf` 在对应站点的**原路径根**下直接查找，与 config 中 `storage.*.tax-bill` 一致，便于 ASL 历史文件访问。

### 4.4 运行 Caddy

前台测试：

```cmd
cd C:\Caddy
caddy run --config Caddyfile
```

或使用项目中的 **Caddyfile-win**（先修改其中路径）：

```cmd
caddy run --config "C:\Rattler\Caddyfile-win"
```

确认能访问 `http://nl.tax.local/YYYYMM_xxx.pdf` 等后再部署为服务。

### 4.5 将 Caddy 安装为 Windows 服务（NSSM）

与 Rattler 类似，用 NSSM 将 Caddy 注册为服务，便于开机自启和统一管理：

```cmd
nssm install CaddyTax "C:\Caddy\caddy.exe" run --config "C:\Caddy\Caddyfile"
nssm set CaddyTax AppDirectory "C:\Caddy"
nssm start CaddyTax
```

管理命令：

| 操作     | 命令                           |
| -------- | ------------------------------ |
| 启动     | `nssm start CaddyTax`          |
| 停止     | `nssm stop CaddyTax`           |
| 重启     | `nssm restart CaddyTax`        |
| 删除服务 | `nssm remove CaddyTax confirm` |

---


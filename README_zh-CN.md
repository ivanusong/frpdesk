[English](README.md) | 简体中文

<img src="build/appicon.png" width="72" height="72" alt="">

# Frpdesk

Frpdesk 是 [frp](https://github.com/fatedier/frp) 的桌面客户端，通过图形界面将本地网站、API 和 TCP/UDP 服务开放到公网，无需手写客户端配置文件或单独运行 frpc。

![screenshot](./assets/screenshot.png)

## 功能

- HTTP、TCP、UDP 隧道
- 多 FRPS 服务器配置
- 服务状态、日志与 HTTP 请求统计
- macOS 菜单栏后台常驻
- 内置 HTTP 代理，支持 CORS 与 Host 改写
- 中英文界面与应用内更新（桌面版）
- Linux 服务器无头网页管理：`frpdesk serve`

## 安装

前往 [GitHub Releases](https://github.com/ivanusong/frpdesk/releases/latest)，下载适合你设备的安装包：

| 平台 | 安装包 | 安装方式 |
| --- | --- | --- |
| macOS 12+（Apple Silicon） | `darwin-arm64.zip` | 解压后将应用拖入「应用程序」 |
| macOS 12+（Intel） | `darwin-amd64.zip` | 解压后将应用拖入「应用程序」 |
| Windows（x64） | `windows-amd64.exe` | 下载后直接运行 |
| Windows（ARM64） | `windows-arm64.exe` | 下载后直接运行 |
| Linux（x64） | `linux-amd64.tar.gz` | 解压后运行 `./frpdesk` |
| Linux（ARM64） | `linux-arm64.tar.gz` | 解压后运行 `./frpdesk` |
| Linux 服务器无头版（x64） | `frpdesk-cli-<版本>-linux-amd64.tar.gz` | 解压后运行 `./frpdesk serve` |
| Linux 服务器无头版（ARM64） | `frpdesk-cli-<版本>-linux-arm64.tar.gz` | 解压后运行 `./frpdesk serve` |

完整文件名会在上述平台后缀前包含应用名称和版本号。安装后可在桌面版应用内检查更新。

Linux 桌面包面向 Ubuntu 24.04 或兼容系统，需要 GTK 4 与 WebKitGTK 6.0；Ubuntu 可执行 `sudo apt install libgtk-4-1 libwebkitgtk-6.0-4` 安装。Windows 和 Linux 的许可文档可下载发布页中单独的 `licenses.zip` 附件。

`frpdesk-cli-*` 是面向 Linux 服务器的独立无头构建：不依赖 GTK、WebKitGTK，可用 `frpdesk update` 升级，用 `frpdesk service install` 设置自启（普通用户随登录启动，root 随系统启动）。它通过 `frpdesk serve` 提供同一套网页界面（默认 `http://127.0.0.1:9888`）。网页管理界面没有鉴权，请保持在本机或可信网络，或使用 SSH 端口转发访问；桌面版与 `serve` 不要同时使用同一配置目录。参数、配置路径、退出方式与服务管理命令见 [无头服务端（`frpdesk serve`）](docs/cli-server_zh-CN.md)。

## 服务端准备（FRPS）

Frpdesk 只是客户端，仍需一台可用的 [frps](https://github.com/fatedier/frp) 服务器。Frpdesk 内置的 frp 客户端为 v0.71.0，服务端版本应不低于该版本。

如果你有自己的服务器和域名，直接使用 [`server/`](server) 目录里现成的 Docker Compose 方案：单个 frps 容器的 Compose 栈，只需改一个 `.env` 文件，然后执行 `docker compose up -d`。该栈只提供明文 HTTP，需要 `https://` 时请在它前面自备反向代理终结 TLS（详见部署文档）。详细步骤见 [用 Docker Compose 部署服务端](docs/server_zh-CN.md)。也可以交给 AI 编码助手，一句话：「读取 [skills/frps-setup/SKILL.md](skills/frps-setup/SKILL.md)，帮我部署 Frpdesk 服务端。」

如果 frps 地址是别人给你的，跳过本节，直接看下面的「快速使用」。

想自己跑 frps 而不用 Docker 时，最小配置只需四项。把 `vhostHTTPPort` 设成与 `bindPort` 相同，一个端口即可同时服务客户端控制连接与 HTTP 入口：

```toml
# frps.toml
bindAddr = "0.0.0.0"
bindPort = 7000                       # 对应应用中的「服务器端口」

auth.method = "token"
auth.token = "a-long-random-secret"   # 对应应用中的「鉴权 Token」

# 仅 HTTP 隧道需要；只用 TCP/UDP 服务时这两行可以去掉
vhostHTTPPort = 7000                  # 与 bindPort 相同
subDomainHost = "example.com"         # 对应应用中的「根域名」，不带 "*."
```

防火墙放通 `bindPort` 与每个 TCP/UDP 服务的远程端口，并把泛域名 `*.example.com` 解析到服务器公网 IP。这样只提供 `http://` 访问；frps 自身无法为 HTTP 隧道终结 TLS，需要 `https://` 请在 HTTP 入口前自备反向代理，见 [用 Docker Compose 部署服务端](docs/server_zh-CN.md)。

## 快速使用

使用前需要准备一台可连接的 **FRPS 服务器**，以及服务器地址、端口和鉴权 Token（如已启用）。

1. 打开 Frpdesk，在「配置」中添加 FRPS 服务器信息，字段含义见上文的「服务端准备」。
2. 新增 HTTP、TCP 或 UDP 服务，选择目标服务器，填写本地 IP 和端口，例如 `127.0.0.1:3000`。
3. HTTP 服务填写子域名前缀；TCP/UDP 服务填写远程端口。使用 HTTP 前，需要先在服务端配置 HTTP 域名入口和泛域名解析，再在应用的服务器配置中启用「支持 HTTP 域名」并填写对应的公开入口信息。
4. 启用服务器和服务，通过界面显示的访问地址连接本地服务。连接失败时可在应用内查看状态与日志。

## 许可证

[Apache-2.0](LICENSE)。第三方声明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

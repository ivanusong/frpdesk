[English](cli-server.md) | 简体中文

# 无头服务端（`frpdesk serve`）

CLI 包在 Linux 服务器上提供与桌面版相同的 Frpdesk 网页界面，不创建窗口、菜单栏，
也不需要桌面会话。CLI 独立构建，无需 GTK 或 WebKitGTK，可通过 `frpdesk update` 升级。

## 安装

从 [GitHub Releases](https://github.com/ivanusong/frpdesk/releases/latest) 下载
`frpdesk-cli-<版本>-linux-amd64.tar.gz`（x64）或
`frpdesk-cli-<版本>-linux-arm64.tar.gz`（ARM64），然后：

```bash
tar -xzf frpdesk-cli-<版本>-linux-amd64.tar.gz
sudo install -m 0755 frpdesk /usr/local/bin/frpdesk
frpdesk --version
```

压缩包内只有一个名为 `frpdesk` 的可执行文件，除标准 Linux 用户态外不需要额外的
桌面环境或共享库。

## 启动

```bash
frpdesk serve
```

默认监听 `127.0.0.1:9888`，并打印管理地址：

```
[serve] config: /home/you/.config/frpdesk/config.json
[serve] listening on: 127.0.0.1:9888
[serve] admin UI: http://127.0.0.1:9888
[serve] press Ctrl+C or send SIGTERM to stop
```

在浏览器中打开该地址即可。与桌面版一样，服务启动后会自动连接全部已启用的隧道。

### 参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--host` | `127.0.0.1` | 监听地址。只应在可信网络使用 `0.0.0.0`。 |
| `--port` | `9888` | 监听端口，1–65535。 |
| `--config-dir` | 系统用户配置目录 | 存放 `config.json` 的目录。 |
| `--help` | | 打印帮助后退出。 |
| `--version` | | 打印版本后退出。 |

Linux 默认配置路径为 `$XDG_CONFIG_HOME/frpdesk/config.json`；未设置
`XDG_CONFIG_HOME` 时为 `~/.config/frpdesk/config.json`。`--config-dir` 会在需要时
创建目录，并在启动日志中打印最终路径。配置目录和 `config.json` 会保持 `0700` /
`0600` 权限，因为配置可能包含明文 frp token。

退出码：`0` 正常退出，`1` 运行时失败（配置错误、端口被占用等），`2` 命令或参数
非法。端口冲突会立即以非零退出。

## 访问与安全

网页管理界面**没有鉴权**。任何能访问该端口的人都可以管理隧道、查看日志和修改配置。

- 保持默认的 `127.0.0.1`；服务器本身没有浏览器。
- 需要远程访问时，用 SSH 端口转发，然后在本机打开 `http://127.0.0.1:9888`：

  ```bash
  ssh -N -L 9888:127.0.0.1:9888 you@your-server
  ```

- 只有在有防火墙限制、可信的局域网中才考虑 `--host 0.0.0.0`；不要把端口直接暴露到
  公网。
- 网页没有退出按钮（也没有登录自启动、桌面更新入口），停止进程即停止服务。

## 配置与生命周期

CLI 使用与桌面版相同的 `config.json` 格式。可以把已有配置文件复制到服务器的配置
目录，但**不要**让桌面版与 `serve` 同时使用同一目录：并发写配置不受支持。

`Ctrl+C` 或 `SIGTERM` 会优雅退出：HTTP 服务停止接受新连接，全部隧道关闭后进程才结束。

## 用户服务（无需 sudo）

在解压后的程序目录运行：

```bash
install -Dm755 frpdesk ~/.local/bin/frpdesk
export PATH="$HOME/.local/bin:$PATH"
frpdesk service install
frpdesk service status
journalctl --user -u frpdesk -f
```

安装后服务立即启动，之后随用户登录自启，沿用 `frpdesk serve` 的用户配置。所有服务命令默认按执行身份选择范围：普通用户管理自己的服务，root（包括使用 `sudo`）管理系统服务。需要指定范围时，可在动作前后加 `--user` 或 `--system`。升级时执行 `frpdesk update`，再用 `frpdesk service restart` 重启。

如需开机即启动、退出登录后继续运行，可在主机策略允许时用 `loginctl enable-linger "$USER"` 为当前用户启用 lingering。

## 系统服务（开机自启）

将程序安装到系统服务可访问的固定路径（例如 `/usr/local/bin/frpdesk`），然后运行：

```bash
sudo frpdesk service install
frpdesk service status --system
journalctl -u frpdesk -f
```

安装后会立即启动并启用开机自启。可在 `service install` 后传入 `--host` 和 `--port` 自定义监听地址与端口。服务以 systemd 分配的非特权用户运行，配置文件位于 `/var/lib/frpdesk/config.json`。如需沿用前台运行时的配置，先停掉前台进程，再复制配置文件，并将文件的所有者和权限设置为服务用户可读写。

用 `sudo frpdesk service start`、`stop`、`restart` 控制服务。要更改安装参数，可执行 `sudo frpdesk service uninstall` 后重新安装。卸载会停止服务、取消自启，保留已有配置。

## 升级

```bash
sudo frpdesk update
sudo frpdesk service restart
```

更新命令检查 GitHub 上的最新稳定版，下载当前 CPU 架构的 CLI 包，校验 SHA-256 后替换可执行文件。执行者需要对安装目录有写权限。若直接运行 `frpdesk serve`，更新后重启前台进程即可。

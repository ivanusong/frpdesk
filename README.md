English | [简体中文](README_zh-CN.md)

<img src="build/appicon.png" width="72" height="72" alt="">

# Frpdesk

Frpdesk is a desktop client for [frp](https://github.com/fatedier/frp). Expose local websites, APIs, and TCP/UDP services through a graphical interface, without writing client configuration files or running frpc separately.

![screenshot](./assets/screenshot.png)

## Features

- HTTP, TCP, and UDP tunnels
- Multiple FRPS server configurations
- Service status, logs, and HTTP request statistics
- Menu-bar background running on macOS
- Built-in HTTP proxy with CORS and Host rewriting
- Chinese and English interface, with in-app updates (desktop builds)
- Headless web admin on Linux servers via `frpdesk serve`

## Install

Download the matching package from [GitHub Releases](https://github.com/ivanusong/frpdesk/releases/latest):

| Platform | Package | Installation |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `darwin-arm64.zip` | Extract and move the app to Applications |
| macOS 12+ (Intel) | `darwin-amd64.zip` | Extract and move the app to Applications |
| Windows (x64) | `windows-amd64.exe` | Download and run |
| Windows (ARM64) | `windows-arm64.exe` | Download and run |
| Linux (x64) | `linux-amd64.tar.gz` | Extract and run `./frpdesk` |
| Linux (ARM64) | `linux-arm64.tar.gz` | Extract and run `./frpdesk` |
| Linux server, headless (x64) | `frpdesk-cli-<version>-linux-amd64.tar.gz` | Extract and run `./frpdesk serve` |
| Linux server, headless (ARM64) | `frpdesk-cli-<version>-linux-arm64.tar.gz` | Extract and run `./frpdesk serve` |

Package names include the app name and version before the platform suffix shown above. You can check for updates inside the desktop app after installation.

Linux desktop packages target Ubuntu 24.04 or compatible systems and require GTK 4 and WebKitGTK 6.0. On Ubuntu, install them with `sudo apt install libgtk-4-1 libwebkitgtk-6.0-4`. License documents for Windows and Linux are available in the separate `licenses.zip` release asset.

The `frpdesk-cli-*` package is a separate headless build for Linux servers. Use `frpdesk update` to upgrade and `frpdesk service install` for systemd autostart (at login for ordinary users, at boot for root). It serves the same web interface through `frpdesk serve` (default `http://127.0.0.1:9888`). The web UI has no authentication, so keep it on localhost or a trusted network, or use an SSH port forward. Do not run the desktop app and `serve` against the same config directory at the same time. See [Headless Server (`frpdesk serve`)](docs/cli-server.md) for options, configuration paths, shutdown, and service management.

## Server Setup (FRPS)

Frpdesk is a client only; you still need a running [frps](https://github.com/fatedier/frp) server. Frpdesk embeds frp v0.71.0 as its client, so the server should be that version or newer.

If you have your own server and domain, deploy the ready-made Docker Compose stack in [`server/`](server): a single-container frps stack where you edit a single `.env` file and run `docker compose up -d`. It serves plain HTTP only; for `https://`, terminate TLS with your own reverse proxy in front of it (see the deployment guide). Step-by-step instructions are in [Server Deployment with Docker Compose](docs/server.md). For AI-assisted setup, ask your coding agent: "Read [skills/frps-setup/SKILL.md](skills/frps-setup/SKILL.md) and help me deploy the Frpdesk server."

If someone else gave you the frps address, skip this section and go straight to the Quick Start below.

To run frps yourself without Docker, the minimum is four settings. Setting `vhostHTTPPort` equal to `bindPort` lets one port serve both the client control connection and the HTTP entry:

```toml
# frps.toml
bindAddr = "0.0.0.0"
bindPort = 7000                       # Server port in Frpdesk

auth.method = "token"
auth.token = "a-long-random-secret"   # Auth token in Frpdesk

# HTTP tunnels only; drop both lines for TCP/UDP-only setups
vhostHTTPPort = 7000                  # same as bindPort
subDomainHost = "example.com"         # Base domain in Frpdesk (no "*." prefix)
```

Open `bindPort` in the firewall, plus the remote port of each TCP/UDP service, and point a wildcard DNS record `*.example.com` at the server IP. This setup serves `http://` only; frps cannot terminate TLS for HTTP tunnels itself, so for `https://` put your own reverse proxy in front of the HTTP entry. See [Server Deployment with Docker Compose](docs/server.md).

## Quick Start

You need access to a running **FRPS server**, including its address, port, and authentication token if enabled.

1. Open Frpdesk, go to **Servers**, and add your FRPS server details; the field meanings are described in Server Setup above.
2. Add an HTTP, TCP, or UDP service, choose the target server, and enter the local IP and port (for example, `127.0.0.1:3000`).
3. For HTTP, enter a subdomain prefix; for TCP/UDP, enter a remote port. HTTP requires the server's HTTP domain settings and wildcard DNS to be configured first; enable **HTTP domains** in the server configuration and fill in the public entry details to match.
4. Enable the server and service, then use the displayed address to access your local service. Check status and logs in the app if the connection fails.

## License

[Apache-2.0](LICENSE). Third-party notices are in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

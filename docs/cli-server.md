English | [简体中文](cli-server_zh-CN.md)

# Headless Server (`frpdesk serve`)

The CLI package runs the same Frpdesk web interface on a Linux server, without a
window, menu bar, or desktop session. It is a separate build from the desktop app:
it needs no GTK or WebKitGTK. Use `frpdesk update` to install a new CLI release.

## Install

Download `frpdesk-cli-<version>-linux-amd64.tar.gz` (x64) or
`frpdesk-cli-<version>-linux-arm64.tar.gz` (ARM64) from
[GitHub Releases](https://github.com/ivanusong/frpdesk/releases/latest), then:

```bash
tar -xzf frpdesk-cli-<version>-linux-amd64.tar.gz
sudo install -m 0755 frpdesk /usr/local/bin/frpdesk
frpdesk --version
```

The archive contains exactly one executable named `frpdesk`; it does not need a
desktop environment or any shared libraries beyond a standard Linux userland.

## Start

```bash
frpdesk serve
```

By default it listens on `127.0.0.1:9888` and prints the admin URL:

```
[serve] config: /home/you/.config/frpdesk/config.json
[serve] listening on: 127.0.0.1:9888
[serve] admin UI: http://127.0.0.1:9888
[serve] press Ctrl+C or send SIGTERM to stop
```

Open that URL in a browser. All enabled tunnels are connected automatically at
startup, just like the desktop app.

### Options

| Option | Default | Description |
| --- | --- | --- |
| `--host` | `127.0.0.1` | Listen address. Use `0.0.0.0` only on a trusted network. |
| `--port` | `9888` | Listen port, 1–65535. |
| `--config-dir` | system user config directory | Directory containing `config.json`. |
| `--help` | | Show usage and exit. |
| `--version` | | Print the version and exit. |

On Linux the default config path is `$XDG_CONFIG_HOME/frpdesk/config.json`, or
`~/.config/frpdesk/config.json` when `XDG_CONFIG_HOME` is unset. `--config-dir`
creates the directory if needed and prints the resolved path at startup. The
config directory and `config.json` are kept at `0700` / `0600` because the
configuration can contain plaintext frp tokens.

Exit codes: `0` normal shutdown, `1` runtime failure (bad config, port in use),
`2` invalid command or arguments. A port conflict fails immediately with a
non-zero exit.

## Access and security

The web interface has **no authentication**. Anyone who can reach the port can
manage tunnels, read logs, and change configuration.

- Keep the default `127.0.0.1` binding; the server itself has no browser.
- For remote access, forward the port over SSH and open `http://127.0.0.1:9888`
  on your own machine:

  ```bash
  ssh -N -L 9888:127.0.0.1:9888 you@your-server
  ```

- `--host 0.0.0.0` is appropriate only on a trusted LAN with firewall rules that
  limit who can reach the port. Do not expose it directly to the public internet.
- The UI has no logout and no quit button; stop the process to shut it down.

## Configuration and lifecycle

The CLI uses the same `config.json` format as the desktop app. You can copy an
existing file into the server's config directory, but do **not** run the desktop
app and `serve` against the same directory at the same time: concurrent writers
are not supported.

`Ctrl+C` or `SIGTERM` shuts down gracefully: the HTTP server stops accepting
connections and all tunnels are closed before the process exits.

## User service (no sudo required)

From the directory containing the extracted binary:

```bash
install -Dm755 frpdesk ~/.local/bin/frpdesk
export PATH="$HOME/.local/bin:$PATH"
frpdesk service install
frpdesk service status
journalctl --user -u frpdesk -f
```

The service starts immediately and at login, using the same configuration as `frpdesk serve`. All service commands select the user service for ordinary users and the system service for root (including `sudo`). You can override this with `--user` or `--system` before or after the action. To update, run `frpdesk update` followed by `frpdesk service restart`.

To start the user manager at boot and keep it running after logout, enable lingering with `loginctl enable-linger "$USER"` if permitted by the host.

## System service (at boot)

Install the binary in a permanent, system-accessible location such as `/usr/local/bin/frpdesk`, then run:

```bash
sudo frpdesk service install
frpdesk service status --system
journalctl -u frpdesk -f
```

Installation starts the service immediately and enables it at boot. To choose a different listen address or port, pass `--host` and `--port` to `service install`. The service runs as an unprivileged systemd user and stores its configuration in `/var/lib/frpdesk/config.json`. To reuse a configuration from a foreground server, stop it first and copy its configuration into the service state directory with ownership and permissions suitable for the service user.

Use `sudo frpdesk service start`, `stop`, or `restart` to control it. To change the installed options, run `sudo frpdesk service uninstall` and install again. Uninstall stops and disables the service and retains its configuration.

## Upgrade

```bash
sudo frpdesk update
sudo frpdesk service restart
```

The update command checks the latest stable GitHub release, downloads the CLI archive for this CPU and verifies its SHA-256 before replacing the executable. Run it with write access to the installation directory. If you run `frpdesk serve` directly, restart the foreground process after updating.

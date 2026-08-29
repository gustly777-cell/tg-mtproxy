# tg-mtproxy

Self-contained MTProto proxy server for Telegram.
Single binary — no dependencies, no Docker, no setup scripts.

Supports **obfuscated2** (`dd`) and **fake-TLS** (`ee`) secrets.
Auto-installs as a system service on Windows and Linux.

---

## Quick start

### Windows

Run from cmd/PowerShell `tg-mtproxy_windows_amd64.exe`:

```bat
tg-mtproxy_windows_amd64.exe
```

On first run it generates a random secret, saves the config, and prints your Telegram link.

### Linux

```bash
chmod +x tg-mtproxy_linux_amd64
./tg-mtproxy_linux_amd64
```

> Port 443 requires root. Use `sudo` or pick a port above 1024 with `--port`.

---

## Commands

```
tg-mtproxy                      Start proxy (foreground, default port 1420)
tg-mtproxy run                  Same as above
tg-mtproxy run --log            Start with connection event logging enabled
tg-mtproxy run --port 8443      Use a custom port
tg-mtproxy run --secret <hex>   Use a specific 32-char hex secret

tg-mtproxy install              Install + start as system service (requires admin/root)
tg-mtproxy uninstall            Stop + remove the service

tg-mtproxy status               Show config path, secret, and Telegram link
tg-mtproxy gen-secret           Generate a new random secret and save it
tg-mtproxy check                Verify the proxy port is open and reachable

# Live monitoring (while proxy is running)
tg-mtproxy count                Show number of active connections
tg-mtproxy connections          List connected IPs with DC and connection time
tg-mtproxy disconnect <ip>      Close all connections from an IP
tg-mtproxy ban <ip>             Ban an IP (closes connections + blocks future ones)
tg-mtproxy unban <ip>           Remove a ban
tg-mtproxy bans                 List all banned IPs

tg-mtproxy --help               Full help
tg-mtproxy --version            Show version
```

---

## Install as a service

### Windows (run as Administrator)

```bat
tg-mtproxy_windows_amd64.exe install
```

Registers a Windows Service named **tg-mtproxy** that starts automatically on boot.

```bat
# View logs
Get-EventLog -LogName Application -Source tg-mtproxy -Newest 20
```

To remove:

```bat
tg-mtproxy_windows_amd64.exe uninstall
```

### Linux (run as root)

```bash
sudo ./tg-mtproxy_linux_amd64 install
```

Creates and enables a **systemd** unit (`tg-mtproxy.service`).

```bash
# View logs
journalctl -u tg-mtproxy -f

# Manual control
systemctl status  tg-mtproxy
systemctl restart tg-mtproxy
systemctl stop    tg-mtproxy
```

To remove:

```bash
sudo ./tg-mtproxy_linux_amd64 uninstall
```

---

## Config file

Generated automatically on first run.

| OS | Path |
|---|---|
| Windows | `C:\ProgramData\tg-mtproxy\config.json` |
| Linux | `/etc/tg-mtproxy/config.json` |

```json
{
  "port": 1420,
  "secret": "a1b2c3d4e5f6...",
  "secret_type": "dd",
  "domain": ""
}
```

Set `"secret_type": "ee"` and add a `"domain"` for fake-TLS mode.

---

## Live connection management

While the proxy is running, a local management API is available on `127.0.0.1:{port+1}` (e.g. port 1421 if proxy is on 1420). Use the CLI commands to interact with it:

```bash
# How many clients are currently connected?
tg-mtproxy count

# Which IPs are connected and to which DC?
tg-mtproxy connections

# Kick a specific IP off the proxy
tg-mtproxy disconnect 1.2.3.4

# Ban an IP — closes existing connections and rejects future ones
tg-mtproxy ban 1.2.3.4
tg-mtproxy unban 1.2.3.4

# See all bans
tg-mtproxy bans
```

---

## Logging

By default the proxy runs silently (only errors are printed). Add `--log` to enable per-connection event logs:

```bash
tg-mtproxy run --log
# 2024/... 91.x.x.x:XXXXX → DC2 (149.154.167.51:443)
```

---

## Adding the proxy to Telegram

1. Run `tg-mtproxy status` to get your link:
   ```
   https://t.me/proxy?server=1.2.3.4&port=1420&secret=dd...
   ```
2. Open the link on your phone — Telegram will ask to enable the proxy.

---

## Build from source

Requires Go 1.21+.

```bash
git clone https://github.com/zile42O/tg-mtproxy
cd tg-mtproxy
go build -o tg-mtproxy .

# Cross-compile all platforms
bash build.sh          # Linux/macOS
.\build.ps1            # Windows PowerShell
```

Binaries land in `dist/`.

<div align="center">

# GL.iNet Lens

**A modern dashboard for GL.iNet routers: see what every device on your network is doing, and control it with GL's own features.**

English · [简体中文](README.zh-CN.md)

[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](LICENSE)
![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)

</div>

![Devices and network overview](docs/screenshots/overview-en.png)

> Unofficial project, not affiliated with GL.iNet. GL.iNet is a trademark of its owner.

GL.iNet Lens is a **single binary** that runs on your computer or NAS. It reads the GL admin API and the LuCI ubus proxy that ships with the firmware. **Nothing is installed on the router**, and it never changes settings you didn't touch.

Only GL.iNet routers on firmware 4.x are supported.

## Screenshots

| Topology (dark) | DNS analytics |
| --- | --- |
| ![Topology view](docs/screenshots/topology-en.png) | ![DNS analytics](docs/screenshots/dns-en.png) |

## Features

- **Every device at a glance**: name, IP, connection type (wired / 2.4 GHz / 5 GHz / 6 GHz / Wi-Fi 7 MLO), live throughput and total traffic. Names and icons are detected automatically; names and icons you set yourself are never overwritten. Switch between a list and a topology view.
- **WAN and interface diagnostics**: toggle the main chart between WAN and the sum of all clients. The WAN interface comes from the default route and rates come from byte-counter deltas. For PPPoE, the underlying Ethernet port is read when available, so hardware-accelerated traffic is counted too.
- **Wireless and system details**: Ethernet link speed and duplex, WAN drops and errors, SSIDs and channels, load, memory, storage and connection count. Per-device signal, link rate, retries, connected time and DHCP lease.
- **DNS analytics**: reads the router's built-in AdGuard Home and shows which apps and domains each device uses. Blocks done through `$dnsrewrite` are counted correctly (AdGuard's own stats report them as 0). View and edit upstream DNS servers in place.
- **Control with GL's own features**:
  - Block internet access: GL access-control blocklist
  - Rate limit: GL client rate limiting (disabled with an explanation while GL network acceleration is on, since GL's limits don't apply then)
  - Reserve IP: GL DHCP address reservation
  - Every state is read back from the router, so it matches the GL admin panel
- **Port forwarding**: add, edit, enable/disable, delete and reorder rules. Device details list the forwards pointing at that device.
- **Access control**: allow and block rules by zone, protocol, IP or subnet, and port.
- **Network acceleration and schedules**: acceleration toggle, per-band Wi-Fi on/off schedules and a weekly reboot schedule.
- **Latency checks**: measures latency to the router and to common sites such as Cloudflare and Google, each result shown as soon as it arrives.
- **Router logs**: GL system and kernel logs are archived to local SQLite every minute and kept for 30 days, with time and level filters and search. Still available after the router reboots.
- **History**: system metrics (24 h), device audit events and DNS queries are stored in local SQLite and can be queried by time range.
- English and Chinese UI, light and dark themes.

## Quick start

### Docker (recommended)

```bash
git clone https://github.com/YukunChow/glinet-lens.git
cd glinet-lens
docker compose up -d --build
```

Then open `http://<host-ip>:8090`. Data (including the router password) lives in the `glinet-lens-data` volume.

[`compose.yaml`](compose.yaml) uses `network_mode: host` so the "Local network" latency check measures your real LAN gateway. On Docker Desktop (macOS / Windows) remove that line and uncomment `ports`. Set `TZ` to your timezone.

Without compose:

```bash
docker build -t glinet-lens .
docker run -d --name glinet-lens --restart unless-stopped \
  --network host -e TZ=Asia/Shanghai \
  -v glinet-lens-data:/data glinet-lens
```

The image is multi-arch friendly: `docker buildx build --platform linux/amd64,linux/arm64 -t glinet-lens .`

### Build from source

Requires Go 1.27+ and Node.js 20+.

```bash
git clone https://github.com/YukunChow/glinet-lens.git
cd glinet-lens

# 1. Build the frontend
cd web && npm ci && npm run build && cd ..

# 2. Build the binary (the frontend is embedded)
go build -o bin/glinet-lens ./cmd/glinet-lens

# 3. Run it, then open http://127.0.0.1:8090
./bin/glinet-lens --listen :8090 --db glinet-lens.db
```

On first launch a setup dialog asks for the router address (for example `192.168.8.1`) and the admin password.

| Flag | Default | Description |
| --- | --- | --- |
| `--listen` | `:8090` | HTTP listen address |
| `--db` | `glinet-lens.db` | SQLite database path |

> To run it on a NAS, cross-compile, e.g. `GOOS=linux GOARCH=amd64 go build -o bin/glinet-lens ./cmd/glinet-lens`.

## Load on the router

- All open pages share one poll: the GL client list is read every 2 seconds while a page is visible, and every 10 seconds when all pages are closed or in the background. Adjustable in advanced settings.
- The controller uses the router's LuCI proxy (`:8080/cgi-bin/luci/admin/ubus`) with its own session and batches reads: interfaces and load at most every 5 s, wireless associations and connection count at most every 15 s, routes, leases and wireless info every minute.
- If the LuCI proxy is unavailable it falls back to the GL API and retries later.
- No agent, no router configuration changes.

## Security

- Only the GL admin password is needed (the username is always root). It is stored only in the local database and never sent back to the browser. **Do not commit or share the database file.**
- The API rejects cross-origin requests and every write must be a JSON request, so other web pages can't use your browser to drive GL.iNet Lens.
- The dashboard has no login page of its own. Listen only on a trusted LAN, or put it behind a reverse proxy with authentication.

## Project layout

```
cmd/glinet-lens    entry point
internal/glinet    GL.iNet /rpc client
internal/router    LuCI ubus collection and diagnostics
internal/adguard   AdGuard Home queries and block detection
internal/dpi       domain → app mapping, device fingerprinting
internal/collector polling and snapshots
internal/store     SQLite storage
internal/api       HTTP / WebSocket API
web/               React + Vite + Tailwind frontend
```

## Development

```bash
go test ./...
cd web && npm run dev   # hot reload at http://127.0.0.1:5173, API proxied to :8090
```

## License

[GNU AGPL-3.0](LICENSE). You are free to use, modify and redistribute it. If you distribute a modified version, or offer one to others as a network service, you must publish its complete source under the same license.

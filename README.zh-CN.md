<div align="center">

# GL.iNet Lens

**GL.iNet 路由器的现代化面板：看清家里每台设备在干什么，用 GL 自己的功能管住它们。**

[English](README.md) · 简体中文

[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](LICENSE)
![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)

</div>

![终端与网络概览](docs/screenshots/overview-zh.png)

> 非官方项目，与 GL.iNet 公司无关。GL.iNet 是其所有者的商标。

GL.iNet Lens 是运行在电脑或 NAS 上的**单个程序**，读取 GL 管理接口和固件自带的 LuCI ubus 代理。**路由器上不需要安装任何东西**，也不会改动你没有主动操作的配置。

目前只支持 GL.iNet 路由器（4.x 固件）。

## 截图

| 拓扑视图（深色） | DNS 流量分析 |
| --- | --- |
| ![拓扑视图](docs/screenshots/topology-zh.png) | ![DNS 流量分析](docs/screenshots/dns-zh.png) |

## 功能

- **终端一览**：每台设备的名字、IP、接入方式（有线 / 2.4G / 5G / 6G / Wi-Fi 7 MLO）、实时上下行和累计流量。设备名和图标会自动识别，你改过的名字和图标不会被覆盖。支持列表和拓扑两种视图。
- **WAN 与接口诊断**：首页可在 WAN 出口和终端合计之间切换。按默认路由识别出口，用收发字节差值计算速率；PPPoE 有独立以太网承载口时优先读取该口，硬件加速的流量也能统计到。
- **无线与系统详情**：以太网链路速率与双工、WAN 丢包与错误、无线接口的 SSID 和信道、负载、内存、存储、连接数。终端详情包括信号、协商速率、重传、连接时长和 DHCP 租约。
- **DNS 分析**：读取路由器自带的 AdGuard Home，按设备统计访问了哪些应用和域名。用 `$dnsrewrite` 实现的拦截也会正确计入（AdGuard 自己的统计里这部分是 0）。可直接查看和编辑上游 DNS。
- **用 GL 自己的功能管控**：
  - 禁止联网：GL 访问控制黑名单
  - 限速：GL 客户端限速（网络加速开启时 GL 限速不生效，面板会置灰并说明原因）
  - 保留 IP：GL 的 IP 地址保留
  - 所有状态都从路由器读回，和 GL 后台看到的一致
- **端口转发**：新增、编辑、启停、删除和调整优先级；设备详情直接列出指向它的映射。
- **访问控制**：按区域、协议、IP 或网段、端口配置放行和阻止规则。
- **网络加速与定时任务**：加速开关、按频段的 Wi-Fi 开关计划、每周重启计划。
- **网络延迟**：测到路由器和 Cloudflare、Google 等常用站点的延迟，逐个显示，互不阻塞。
- **路由器日志**：每分钟把 GL 系统和内核日志归档到本地 SQLite，保留 30 天，支持按时间、级别筛选和搜索。路由器重启后仍能查看。
- **历史数据**：系统指标（24 小时）、设备审计事件和 DNS 查询都存在本地 SQLite，支持按时间范围查询。
- 中英双语界面，浅色 / 深色主题。

## 快速开始

### Docker（推荐）

```bash
git clone https://github.com/YukunChow/glinet-lens.git
cd glinet-lens
docker compose up -d --build
```

然后打开 `http://<宿主机 IP>:8090`。数据（包括路由器密码）保存在 `glinet-lens-data` 卷里。

[`compose.yaml`](compose.yaml) 默认使用 `network_mode: host`，这样「当前网络」延迟测的是真实的局域网网关。在 Docker Desktop（macOS / Windows）上请删掉这一行，改用注释里的 `ports`。`TZ` 改成你所在的时区。

不用 compose：

```bash
docker build -t glinet-lens .
docker run -d --name glinet-lens --restart unless-stopped \
  --network host -e TZ=Asia/Shanghai \
  -v glinet-lens-data:/data glinet-lens
```

支持多架构构建：`docker buildx build --platform linux/amd64,linux/arm64 -t glinet-lens .`

### 从源码构建

需要 Go 1.27+ 和 Node.js 20+。

```bash
git clone https://github.com/YukunChow/glinet-lens.git
cd glinet-lens

# 1. 构建前端
cd web && npm ci && npm run build && cd ..

# 2. 编译（前端会内嵌进二进制）
go build -o bin/glinet-lens ./cmd/glinet-lens

# 3. 启动，然后打开 http://127.0.0.1:8090
./bin/glinet-lens --listen :8090 --db glinet-lens.db
```

首次打开会弹出连接设置，填写路由器地址（如 `192.168.8.1`）和管理密码即可。

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--listen` | `:8090` | HTTP 监听地址 |
| `--db` | `glinet-lens.db` | SQLite 数据库路径 |

> 编好的二进制可以交叉编译后丢到 NAS 上运行，例如 `GOOS=linux GOARCH=amd64 go build -o bin/glinet-lens ./cmd/glinet-lens`。

## 对路由器的开销

- 前台页面共享一次轮询：有可见页面时每 2 秒读取 GL 客户端列表，全部页面关闭或切到后台后每 10 秒一次，可在高级设置中调整。
- 控制器使用同一路由器的 LuCI 代理（`:8080/cgi-bin/luci/admin/ubus`），以管理密码建立独立会话，读请求合并成一批：网卡与负载最快每 5 秒，无线关联和连接数最快每 15 秒，路由、租约、无线接口信息每分钟。
- LuCI 代理不可用时自动回到 GL 接口采集，稍后重试。
- 不需要 Agent，不修改路由器配置。

## 安全

- 只需要 GL 后台的管理密码（账号固定为 root）。密码只保存在本地数据库里，不会再返回给浏览器。**不要把数据库文件提交或分享出去。**
- API 不开放跨域，所有写操作都必须是 JSON 请求，其他网页无法借你的浏览器操作 GL.iNet Lens。
- 面板本身没有登录页，请只在可信的局域网内监听，或放在带认证的反向代理后面。

## 项目结构

```
cmd/glinet-lens   程序入口
internal/glinet   GL.iNet /rpc 客户端
internal/router   LuCI ubus 采集与诊断
internal/adguard  AdGuard Home 查询与拦截判定
internal/dpi      域名 → 应用识别、设备指纹
internal/collector 轮询与快照
internal/store    SQLite 存储
internal/api      HTTP / WebSocket API
web/              React + Vite + Tailwind 前端
```

## 开发

```bash
go test ./...
cd web && npm run dev   # 前端热更新，http://127.0.0.1:5173，API 代理到 :8090
```

## 许可证

[GNU AGPL-3.0](LICENSE)。你可以自由使用、修改和分发；如果分发修改版，或把修改版作为网络服务提供给别人使用，必须以相同协议公开完整源码。

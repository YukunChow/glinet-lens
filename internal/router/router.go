// Package router talks to a GL.iNet router through its own admin API (the same /rpc the GL web panel uses).
// Optional LuCI ubus telemetry supplements the native GL client inventory and controls.
package router

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/YukunChow/glinet-lens/internal/dpi"
	"github.com/YukunChow/glinet-lens/internal/glinet"
	"github.com/YukunChow/glinet-lens/internal/store"
)

// Native GL refresh cadence. The client inventory is read on every poll.
const (
	statusRefresh = 10 * time.Second // temperature, uptime, static bindings
	wanRefresh    = time.Minute      // WAN address (cable.get_status is the slowest call, ~80 ms)
	infoRefresh   = 10 * time.Minute // model, firmware, feature flags
)

// Client collects dashboard state from a GL.iNet router and applies GL-native controls.
type Client struct {
	s            *glinet.Session
	luci         *luciClient
	diag         diagnosticsCache
	managementMu sync.Mutex

	mu    sync.Mutex // serialises Collect and guards the cache
	cache cache
}

type cache struct {
	info         systemInfo
	infoAt       time.Time
	status       systemStatus
	statusAt     time.Time
	accessModeAt time.Time
	fanNext      time.Time
	fanRPM       *int64
	accessMode   string            // "black", "white" or "" (access control off)
	binds        map[string]string // MAC -> reserved IP
	wan          cableStatus
	wanAt        time.Time
	aghEnabled   bool
}

func New(s *glinet.Session) *Client { return &Client{s: s} }

// Session exposes the shared admin session (AdGuard Home uses it too).
func (c *Client) Session() *glinet.Session { return c.s }

// ---------- GL payloads ----------

type systemInfo struct {
	Model           string `json:"model"`
	FirmwareVersion string `json:"firmware_version"`
	CPUNum          int    `json:"cpu_num"`
	BoardInfo       struct {
		Hostname       string `json:"hostname"`
		Model          string `json:"model"`
		KernelVersion  string `json:"kernel_version"`
		OpenWrtVersion string `json:"openwrt_version"`
	} `json:"board_info"`
	HardwareFeature struct {
		HWNat bool     `json:"hwnat"`
		Fan   flexBool `json:"fan"`
	} `json:"hardware_feature"`
	SoftwareFeature struct {
		AdGuard bool `json:"adguard"`
	} `json:"software_feature"`
}

// systemStatus deliberately declares only the fields GL.iNet Lens uses: the real payload also carries Wi-Fi passwords,
// which are never decoded, stored or forwarded.
type systemStatus struct {
	System struct {
		FlashTotal   json.RawMessage `json:"flash_total"`
		FlashFree    json.RawMessage `json:"flash_free"`
		LanIP        string          `json:"lan_ip"`
		Uptime       float64         `json:"uptime"`
		NetnatEnable bool            `json:"netnat_enabled"`
		CPU          struct {
			Temperature float64 `json:"temperature"`
		} `json:"cpu"`
	} `json:"system"`
}

type systemLoad struct {
	LoadAverage     []float64 `json:"load_average"`
	MemoryTotal     float64   `json:"memory_total"`
	MemoryFree      float64   `json:"memory_free"`
	MemoryBuffCache float64   `json:"memory_buff_cache"`
}

type cableStatus struct {
	Protocol string `json:"protocol"`
	IPv4     struct {
		IP      string `json:"ip"`
		Gateway string `json:"gateway"`
	} `json:"ipv4"`
}

type glClient struct {
	MAC     string   `json:"mac"`
	IP      string   `json:"ip"`
	Name    string   `json:"name"`
	Iface   string   `json:"iface"` // cable, 2.4G, 5G, 6G, mld
	Online  flexBool `json:"online"`
	Blocked flexBool `json:"blocked"`
	Rx      flexNum  `json:"rx"`       // bytes/s towards the client (download)
	Tx      flexNum  `json:"tx"`       // bytes/s from the client (upload)
	LimitRx flexNum  `json:"limit_rx"` // KB/s download cap, 0 = none
	LimitTx flexNum  `json:"limit_tx"` // KB/s upload cap, 0 = none
	TotalRx flexNum  `json:"total_rx"`
	TotalTx flexNum  `json:"total_tx"`
}

// ---------- Collection ----------

// Collect returns router facts, a telemetry point and the client list.
func (c *Client) Collect(ctx context.Context, viewing bool) (store.RouterBoardInfo, store.SystemPoint, []store.Device, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()

	if c.cache.infoAt.IsZero() || now.Sub(c.cache.infoAt) > infoRefresh {
		var info systemInfo
		if err := c.s.Call(ctx, "system", "get_info", nil, &info); err != nil {
			return store.RouterBoardInfo{}, store.SystemPoint{}, nil, err
		}
		var agh struct {
			Enabled bool `json:"enabled"`
		}
		if info.SoftwareFeature.AdGuard {
			_ = c.s.Call(ctx, "adguardhome", "get_config", nil, &agh)
		}
		c.cache.info, c.cache.infoAt, c.cache.aghEnabled = info, now, agh.Enabled
	}

	if c.cache.statusAt.IsZero() || now.Sub(c.cache.statusAt) >= statusRefresh {
		var st systemStatus
		if err := c.s.Call(ctx, "system", "get_status", nil, &st); err == nil {
			c.cache.status = st
		} else {
			c.cache.status.System.FlashTotal, c.cache.status.System.FlashFree = nil, nil
			c.cache.status.System.CPU.Temperature = 0
		}
		var binds struct {
			List []struct {
				MAC string `json:"mac"`
				IP  string `json:"ip"`
			} `json:"static_bind_list"`
		}
		if err := c.s.Call(ctx, "vlan_subnet", "get_static_bind_list", nil, &binds); err == nil {
			m := make(map[string]string, len(binds.List))
			for _, b := range binds.List {
				if mac := normMAC(b.MAC); mac != "" {
					m[mac] = b.IP
				}
			}
			c.cache.binds = m
		}
		c.cache.statusAt = now
	}

	if now.Sub(c.cache.accessModeAt) >= inventoryInterval {
		var acl struct {
			Mode string `json:"mode"`
		}
		if err := c.s.Call(ctx, "black_white_list", "get_config", nil, &acl); err == nil {
			c.cache.accessMode = acl.Mode
		}
		c.cache.accessModeAt = now
	}

	c.pollDiagnostics(ctx, now, viewing)
	var activeWAN *store.Uplink
	if n := c.diag.view; n != nil && len(n.Uplinks) > 0 {
		activeWAN = &n.Uplinks[0]
	}
	if activeWAN == nil && (c.cache.wanAt.IsZero() || now.Sub(c.cache.wanAt) >= wanRefresh) {
		var wan cableStatus
		if err := c.s.Call(ctx, "cable", "get_status", nil, &wan); err == nil {
			c.cache.wan = wan
		}
		c.cache.wanAt = now
	}

	var load systemLoad
	if sys := c.diag.system; sys.Memory.Total > 0 && len(sys.Load) > 0 {
		load.MemoryTotal = float64(sys.Memory.Total)
		load.MemoryFree = float64(sys.Memory.Free)
		load.MemoryBuffCache = float64(sys.Memory.Buffered + sys.Memory.Cached)
		load.LoadAverage = c.diag.view.Load
	} else {
		_ = c.s.Call(ctx, "system", "get_load", nil, &load)
	}
	var list struct {
		Clients []glClient `json:"clients"`
	}
	if err := c.s.Call(ctx, "clients", "get_list", nil, &list); err != nil {
		return store.RouterBoardInfo{}, store.SystemPoint{}, nil, err
	}

	devs := make([]store.Device, 0, len(list.Clients))
	var sumDown, sumUp int64
	online := 0
	for _, g := range list.Clients {
		mac := normMAC(g.MAC)
		if mac == "" {
			continue
		}
		name := strings.TrimSpace(g.Name)
		d := store.Device{
			MAC:             mac,
			IP:              g.IP,
			Hostname:        name,
			Vendor:          dpi.LookupVendor(mac),
			ConnectionType:  connectionType(g.Iface),
			InterfaceName:   g.Iface,
			Online:          bool(g.Online),
			Blocked:         bool(g.Blocked),
			RateLimitDownKb: int(math.Round(float64(g.LimitRx) * 8)),
			RateLimitUpKb:   int(math.Round(float64(g.LimitTx) * 8)),
			StaticIP:        c.cache.binds[mac],
			TotalRxBytes:    int64(g.TotalRx),
			TotalTxBytes:    int64(g.TotalTx),
		}
		if d.Online {
			d.LiveDownBps = int64(float64(g.Rx) * 8)
			d.LiveUpBps = int64(float64(g.Tx) * 8)
			d.LastSeen = now.UnixMilli()
			sumDown += d.LiveDownBps
			sumUp += d.LiveUpBps
			online++
		}
		devs = append(devs, d)
	}

	info, st := c.cache.info, c.cache.status
	cpuPct := 0.0
	if len(load.LoadAverage) > 0 {
		cores := float64(max(info.CPUNum, 1))
		cpuPct = math.Min(100, load.LoadAverage[0]/cores*100)
	}
	memPct := 0.0
	if load.MemoryTotal > 0 {
		memPct = (load.MemoryTotal - load.MemoryFree - load.MemoryBuffCache) / load.MemoryTotal * 100
	}

	board := store.RouterBoardInfo{
		Hostname:          firstNonEmpty(info.BoardInfo.Hostname, info.Model),
		Model:             firstNonEmpty(info.BoardInfo.Model, info.Model),
		FirmwareVersion:   info.FirmwareVersion,
		OpenWrtVersion:    info.BoardInfo.OpenWrtVersion,
		Kernel:            info.BoardInfo.KernelVersion,
		UptimeSeconds:     int64(st.System.Uptime),
		WanIP:             strings.SplitN(c.cache.wan.IPv4.IP, "/", 2)[0],
		WanGateway:        c.cache.wan.IPv4.Gateway,
		WanProto:          c.cache.wan.Protocol,
		LanIP:             st.System.LanIP,
		NetworkAccel:      st.System.NetnatEnable,
		FanRPM:            c.fanRPM(ctx, now, viewing),
		Storage:           st.storage(),
		AdGuardEnabled:    c.cache.aghEnabled,
		AccessControlMode: c.cache.accessMode,
	}
	board.Network, board.NetworkNote = c.diag.view, c.diag.note
	if activeWAN != nil {
		board.WanIP, board.WanGateway, board.WanProto = activeWAN.IP, activeWAN.Gateway, activeWAN.Proto
	}
	if !c.diag.boot.IsZero() {
		board.UptimeSeconds = int64(time.Since(c.diag.boot).Seconds())
	}
	board.BlockAvailable, board.BlockNote = c.blockCapability()
	board.RateLimitAvailable, board.RateLimitNote = rateLimitCapability(st.System.NetnatEnable)
	board.StaticLeaseAvailable = true

	pt := store.SystemPoint{
		Timestamp:     now.UnixMilli(),
		CPULoad:       cpuPct,
		MemoryUsedPct: memPct,
		TempCelsius:   st.System.CPU.Temperature,
		WanRxBps:      sumDown, // GL has no WAN-rate API: this is the sum of all online clients
		WanTxBps:      sumUp,
		OnlineDevices: online,
	}
	pt.WAN = c.diag.rate
	if board.Network != nil && board.Network.Connections != nil {
		pt.Conntrack = *board.Network.Connections
	}
	return board, pt, devs, nil
}

func (c *Client) blockCapability() (bool, string) {
	switch c.cache.accessMode {
	case "black", "white":
		return true, ""
	}
	return false, "GL 的客户端访问控制未开启：在 GL 后台「客户端 → 访问控制」选择黑名单模式后即可使用"
}

func rateLimitCapability(netAccel bool) (bool, string) {
	if netAccel {
		return false, "GL 网络加速已开启，GL 的客户端限速在加速开启时不生效：在 GL 后台「网络 → 网络加速」关闭后可用"
	}
	return true, ""
}

// AdGuardEnabled reports whether the router's bundled AdGuard Home is turned on (from the last info refresh).
func (c *Client) AdGuardEnabled() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cache.aghEnabled
}

// ---------- Controls (GL-native) ----------

// ErrUnsupported marks a control the router cannot apply in its current configuration.
var ErrUnsupported = errors.New("router cannot apply this control")

// SetBlocked blocks or unblocks a client through GL's access-control list (black list: add = block; white list:
// remove = block). Returns a short description of the API call for the audit log.
func (c *Client) SetBlocked(ctx context.Context, mac string, blocked bool) (string, error) {
	var acl struct {
		Mode string `json:"mode"`
	}
	if err := c.s.Call(ctx, "black_white_list", "get_config", nil, &acl); err != nil {
		return "", err
	}
	c.mu.Lock()
	c.cache.accessMode = acl.Mode
	ok, note := c.blockCapability()
	c.mu.Unlock()
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrUnsupported, note)
	}
	operate := "add"
	if (acl.Mode == "black") != blocked {
		operate = "del"
	}
	mac = strings.ToUpper(mac)
	params := map[string]any{"mode": acl.Mode, "operate": operate, "mac": mac}
	hint := fmt.Sprintf("black_white_list.set_single_mac {mode:%s, operate:%s, mac:%s}", acl.Mode, operate, mac)
	return hint, c.s.Call(ctx, "black_white_list", "set_single_mac", params, nil)
}

// SetRateLimit sets per-client caps in kbit/s through GL QoS (0 in both directions removes the rule).
func (c *Client) SetRateLimit(ctx context.Context, mac string, downKbps, upKbps int) (string, error) {
	var st systemStatus
	if err := c.s.Call(ctx, "system", "get_status", nil, &st); err == nil {
		if ok, note := rateLimitCapability(st.System.NetnatEnable); !ok {
			return "", fmt.Errorf("%w: %s", ErrUnsupported, note)
		}
	}
	mac = strings.ToUpper(mac)
	if downKbps <= 0 && upKbps <= 0 {
		return "qos.remove_speed_limit_rule {mac:" + mac + "}",
			c.s.Call(ctx, "qos", "remove_speed_limit_rule", map[string]any{"mac": mac}, nil)
	}
	// GL takes KB/s (the panel divides its Kbps input by 8); 0 means "no cap" for that direction.
	down, up := max(downKbps, 0)/8, max(upKbps, 0)/8
	hint := fmt.Sprintf("qos.set_speed_limit_rule {mac:%s, download:%d KB/s, upload:%d KB/s}", mac, down, up)
	return hint, c.s.Call(ctx, "qos", "set_speed_limit_rule", map[string]any{"mac": mac, "download": down, "upload": up}, nil)
}

// SetStaticBind reserves ip for mac in GL's DHCP (an empty ip removes the reservation).
func (c *Client) SetStaticBind(ctx context.Context, mac, ip, name, hostname string) (string, error) {
	mac = strings.ToUpper(mac)
	c.mu.Lock()
	existing := c.cache.binds[mac]
	c.mu.Unlock()

	if existing != "" || ip == "" {
		if err := c.s.Call(ctx, "vlan_subnet", "remove_static_bind", map[string]any{"mac": mac, "mode": 0}, nil); err != nil && ip == "" {
			return "", err
		}
	}
	if ip == "" {
		c.setBind(mac, "")
		return "vlan_subnet.remove_static_bind {mac:" + mac + "}", nil
	}
	params := map[string]any{"name": name, "mac": mac, "ip": ip, "hostname": hostname}
	err := c.s.Call(ctx, "vlan_subnet", "add_static_bind", params, nil)
	var apiErr *glinet.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.Code {
		case -21:
			return "", errors.New("无法确定该 IP 所属的子网")
		case -22:
			return "", errors.New("该 IP 不在 LAN 子网的地址范围内")
		case -23:
			return "", errors.New("不能把网关地址分配给终端")
		}
	}
	if err != nil {
		return "", err
	}
	c.setBind(mac, ip)
	return fmt.Sprintf("vlan_subnet.add_static_bind {mac:%s, ip:%s}", mac, ip), nil
}

func (c *Client) setBind(mac, ip string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cache.binds == nil {
		c.cache.binds = map[string]string{}
	}
	if ip == "" {
		delete(c.cache.binds, mac)
	} else {
		c.cache.binds[mac] = ip
	}
}

// ---------- helpers ----------

func connectionType(iface string) string {
	i := strings.ToLower(iface)
	switch {
	case i == "mld" || strings.Contains(i, "mlo"):
		return "wifi_mlo"
	case strings.Contains(i, "6g"):
		return "wifi_6g"
	case strings.Contains(i, "5g"):
		return "wifi_5g"
	case strings.Contains(i, "2.4") || strings.Contains(i, "2g"):
		return "wifi_2g"
	}
	return "wired"
}

func normMAC(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) != 17 || s == "00:00:00:00:00:00" {
		return ""
	}
	return s
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

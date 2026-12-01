package store

import (
	"strings"
	"time"
)

// Settings holds the router connection and polling configuration. GL.iNet Lens talks only to GL.iNet routers: one admin
// password covers both the router API and its bundled AdGuard Home.
type Settings struct {
	RouterURL         string `json:"routerUrl"`
	RouterPassword    string `json:"routerPassword"`
	AdGuardURL        string `json:"adguardUrl"` // optional override; default http://<router>:3000
	AdGuardProtection bool   `json:"adguardProtection"`
	PollIntervalSec   int    `json:"pollIntervalSec"` // while a dashboard is open
	IdlePollSec       int    `json:"idlePollSec"`     // while nobody is looking
	AdGuardPollSec    int    `json:"adguardPollSec"`
	AdGuardQueryLimit int    `json:"adguardQueryLimit"`
}

// Configured reports whether a router has been set up.
func (c Settings) Configured() bool { return strings.TrimSpace(c.RouterURL) != "" }

// SystemPoint is one telemetry sample.
type SystemPoint struct {
	WAN           *WANRate `json:"wan,omitempty"` // Measured egress. Legacy wanRxBps/wanTxBps hold client sums.
	Timestamp     int64    `json:"timestamp"`     // Unix ms
	CPULoad       float64  `json:"cpuLoad"`       // 0..100 %
	MemoryUsedPct float64  `json:"memoryUsedPct"`
	TempCelsius   float64  `json:"tempCelsius"`
	WanRxBps      int64    `json:"wanRxBps"` // bits per second
	WanTxBps      int64    `json:"wanTxBps"` // bits per second
	OnlineDevices int      `json:"onlineDevices"`
	Conntrack     int      `json:"conntrack"`
	DnsQps        float64  `json:"dnsQps"`
	DnsBlockedPct float64  `json:"dnsBlockedPct"`
}

// RouterBoardInfo holds GL.iNet router facts and which GL-native controls currently work.
type RouterBoardInfo struct {
	FanRPM            *int64              `json:"fanRpm,omitempty"`
	Storage           *StorageUsage       `json:"storage,omitempty"`
	Network           *NetworkDiagnostics `json:"network,omitempty"`
	NetworkNote       string              `json:"networkNote,omitempty"`
	Hostname          string              `json:"hostname"`
	Model             string              `json:"model"`
	FirmwareVersion   string              `json:"firmwareVersion"`
	OpenWrtVersion    string              `json:"openwrtVersion"`
	Kernel            string              `json:"kernel"`
	UptimeSeconds     int64               `json:"uptimeSeconds"`
	WanIP             string              `json:"wanIp"`
	WanGateway        string              `json:"wanGateway"`
	WanProto          string              `json:"wanProto"`
	LanIP             string              `json:"lanIp"`
	NetworkAccel      bool                `json:"networkAccel"` // GL "网络加速": client rates are unreliable and QoS limits do not apply
	AdGuardEnabled    bool                `json:"adguardEnabled"`
	AccessControlMode string              `json:"accessControlMode"` // black / white / "" (off)

	BlockAvailable       bool   `json:"blockAvailable"`
	BlockNote            string `json:"blockNote"`
	RateLimitAvailable   bool   `json:"rateLimitAvailable"`
	RateLimitNote        string `json:"rateLimitNote"`
	StaticLeaseAvailable bool   `json:"staticLeaseAvailable"`
	StaticLeaseNote      string `json:"staticLeaseNote"`
}

// DeviceAppUsage summarizes an application's DNS activity on a single device or network-wide.
type DeviceAppUsage struct {
	AppID        string  `json:"appId"`
	AppName      string  `json:"appName"`
	Category     string  `json:"category"`
	Color        string  `json:"color"`
	Icon         string  `json:"icon"`
	QueryCount   int     `json:"queryCount"`
	BlockedCount int     `json:"blockedCount"`
	SharePct     float64 `json:"sharePct"`
	LastSeen     int64   `json:"lastSeen"`
}

// DomainStat summarizes top queried or blocked domains.
type DomainStat struct {
	Domain       string  `json:"domain"`
	AppID        string  `json:"appId"`
	AppName      string  `json:"appName"`
	Color        string  `json:"color"`
	QueryCount   int     `json:"queryCount"`
	BlockedCount int     `json:"blockedCount"`
	AvgLatencyMs float64 `json:"avgLatencyMs"`
}

// IdentityPatch allows independent updates of Nickname, CustomIcon, and StaticIP without overwriting untouched fields.
type IdentityPatch struct {
	Nickname   *string `json:"nickname"`
	CustomIcon *string `json:"customIcon"`
	StaticIP   *string `json:"staticIp"`
}

// Device is a client of the GL.iNet router, correlated with its AdGuard Home DNS activity.
// Nickname and CustomIcon are strictly user-controlled; when non-empty, smart auto-identification NEVER alters them.
type Device struct {
	Leases6         []DHCPLease      `json:"leases6,omitempty"`
	WiFiLinks       []WiFiLink       `json:"wifiLinks,omitempty"`
	Lease           *DHCPLease       `json:"lease,omitempty"`
	MAC             string           `json:"mac"`
	IP              string           `json:"ip"`
	Hostname        string           `json:"hostname"`
	Nickname        string           `json:"nickname"`    // Non-empty ONLY if user customized the name
	CustomIcon      string           `json:"customIcon"`  // Non-empty ONLY if user customized the icon
	DisplayNameVal  string           `json:"displayName"` // Nickname if set, else smart-identified default name
	DisplayIcon     string           `json:"displayIcon"` // CustomIcon if set, else smart-identified default icon
	AutoName        string           `json:"autoName"`    // What smart identification would name it (shown as the "restore" preview)
	AutoIcon        string           `json:"autoIcon"`    // What smart identification would pick as icon
	Vendor          string           `json:"vendor"`
	ConnectionType  string           `json:"connectionType"` // wifi_2g, wifi_5g, wifi_6g, wifi_mlo, wired
	InterfaceName   string           `json:"interfaceName"`  // GL's label: cable, 2.4G, 5G, 6G, mld
	LiveDownBps     int64            `json:"liveDownBps"`
	LiveUpBps       int64            `json:"liveUpBps"`
	TotalRxBytes    int64            `json:"totalRxBytes"`
	TotalTxBytes    int64            `json:"totalTxBytes"`
	Online          bool             `json:"online"`
	Blocked         bool             `json:"blocked"`
	RateLimitDownKb int              `json:"rateLimitDownKbps"`
	RateLimitUpKb   int              `json:"rateLimitUpKbps"`
	StaticIP        string           `json:"staticIp"`
	DnsQueriesTotal int              `json:"dnsQueriesTotal"`
	DnsBlockedTotal int              `json:"dnsBlockedTotal"`
	TopApps         []DeviceAppUsage `json:"topApps"`
	FirstSeen       int64            `json:"firstSeen"`
	LastSeen        int64            `json:"lastSeen"`
}

// DisplayName returns user Nickname if customized, otherwise Resolved DisplayNameVal, Hostname, or MAC.
func (d Device) DisplayName() string {
	if d.Nickname != "" {
		return d.Nickname
	}
	if d.DisplayNameVal != "" {
		return d.DisplayNameVal
	}
	if d.Hostname != "" {
		return d.Hostname
	}
	return d.MAC
}

// DeviceEvent records client roaming, online/offline transitions, and safe write-control actions.
type DeviceEvent struct {
	ID          int64  `json:"id"`
	Timestamp   int64  `json:"timestamp"`
	MAC         string `json:"mac"`
	DeviceName  string `json:"deviceName"`
	EventType   string `json:"eventType"`
	Summary     string `json:"summary"`
	CommandHint string `json:"commandHint"`
	Severity    string `json:"severity"`
}

// DnsQueryRecord represents a parsed AdGuard Home DNS log entry enriched with device & App DPI metadata.
type DnsQueryRecord struct {
	ID         int64   `json:"id"`
	Timestamp  int64   `json:"timestamp"`
	ClientIP   string  `json:"clientIp"`
	ClientMAC  string  `json:"clientMac"`
	DeviceName string  `json:"deviceName"`
	Domain     string  `json:"domain"`
	QueryType  string  `json:"queryType"`
	Blocked    bool    `json:"blocked"`
	Reason     string  `json:"reason"`
	Rule       string  `json:"rule"` // matched filter rule text, so the UI can show why it counted as blocked
	Upstream   string  `json:"upstream"`
	ElapsedMs  float64 `json:"elapsedMs"`
	Answer     string  `json:"answer"`
	AppID      string  `json:"appId"`
	AppName    string  `json:"appName"`
	Category   string  `json:"category"`
	AppColor   string  `json:"appColor"`
	AppIcon    string  `json:"appIcon"`
}

// DpiSummary aggregates AdGuard Home DNS & Application insights across the network or for one device.
type DpiSummary struct {
	TotalQueries     int              `json:"totalQueries"`
	BlockedQueries   int              `json:"blockedQueries"`
	BlockRatePct     float64          `json:"blockRatePct"`
	AvgLatencyMs     float64          `json:"avgLatencyMs"`
	ActiveAppsCount  int              `json:"activeAppsCount"`
	ProtectionActive bool             `json:"protectionActive"`
	TopApps          []DeviceAppUsage `json:"topApps"`
	TopDomains       []DomainStat     `json:"topDomains"`
	TopBlocked       []DomainStat     `json:"topBlocked"`
}

// DashboardSnapshot is sent on initial load and periodic WebSocket syncs for ultra-responsive UI updates.
type DashboardSnapshot struct {
	GeneratedAt    int64            `json:"generatedAt"`
	Configured     bool             `json:"configured"`     // false = first run, show setup
	AdGuardEnabled bool             `json:"adguardEnabled"` // the router's AdGuard Home is on and being read
	LastError      string           `json:"lastError"`
	Board          RouterBoardInfo  `json:"board"`
	LatestPoint    SystemPoint      `json:"latestPoint"`
	History        []SystemPoint    `json:"history"`
	Devices        []Device         `json:"devices"`
	DpiSummary     DpiSummary       `json:"dpiSummary"`
	RecentDns      []DnsQueryRecord `json:"recentDns"`
	Events         []DeviceEvent    `json:"events"`
}

func NowMilli() int64 {
	return time.Now().UnixMilli()
}

package store

// WANRate comes from two readings of the same egress interface counters.
type WANRate struct {
	Timestamp int64  `json:"timestamp"`
	Router    string `json:"router"`
	Device    string `json:"device"`
	RxBps     int64  `json:"rxBps"`
	TxBps     int64  `json:"txBps"`
}

type Uplink struct {
	LowerDevice string   `json:"lowerDevice,omitempty"`
	Name        string   `json:"name"`
	Device      string   `json:"device"`
	Proto       string   `json:"proto"`
	IP          string   `json:"ip,omitempty"`
	IPv6        string   `json:"ipv6,omitempty"`
	Gateway     string   `json:"gateway,omitempty"`
	DNS         []string `json:"dns,omitempty"`
	Uptime      int64    `json:"uptime"`
	Metric      int      `json:"metric"`
}

type InterfaceCounters struct {
	RxBytes   *float64 `json:"rx_bytes,omitempty"`
	TxBytes   *float64 `json:"tx_bytes,omitempty"`
	RxErrors  *float64 `json:"rx_errors,omitempty"`
	TxErrors  *float64 `json:"tx_errors,omitempty"`
	RxDropped *float64 `json:"rx_dropped,omitempty"`
	TxDropped *float64 `json:"tx_dropped,omitempty"`
}

type NetworkPort struct {
	Name     string            `json:"name"`
	Carrier  bool              `json:"carrier"`
	Speed    int               `json:"speed,omitempty"`
	Duplex   string            `json:"duplex,omitempty"`
	Counters InterfaceCounters `json:"counters"`
}

type Radio struct {
	Device       string `json:"device"`
	SSID         string `json:"ssid,omitempty"`
	Channel      int    `json:"channel,omitempty"`
	Frequency    int    `json:"frequency,omitempty"`
	HTMode       string `json:"htmode,omitempty"`
	TxPower      *int   `json:"txpower,omitempty"`
	StationCount *int   `json:"stationCount,omitempty"`
}

type WiFiLink struct {
	Device    string  `json:"device"`
	Channel   int     `json:"channel,omitempty"`
	Signal    int     `json:"signal,omitempty"`
	Noise     int     `json:"noise,omitempty"`
	RxKbps    int     `json:"rxKbps,omitempty"` // AP receive (client upload).
	TxKbps    int     `json:"txKbps,omitempty"`
	Retries   *uint64 `json:"retries,omitempty"`
	Failed    *uint64 `json:"failed,omitempty"`
	Connected int64   `json:"connected,omitempty"`
}

type DHCPLease struct {
	IP        string `json:"ip"`
	Hostname  string `json:"hostname,omitempty"`
	ExpiresAt int64  `json:"expiresAt,omitempty"` // Unix ms, 0 for unlimited.
}

type StorageUsage struct {
	TotalBytes int64 `json:"totalBytes"`
	FreeBytes  int64 `json:"freeBytes"`
}

type MountUsage struct {
	Mount     string   `json:"mount"`
	Size      float64  `json:"size"`
	Available *float64 `json:"avail,omitempty"`
}

type NetworkDiagnostics struct {
	ConnectionLimit *int                   `json:"connectionLimit,omitempty"`
	Lease6Count     *int                   `json:"lease6Count,omitempty"`
	Leases6         map[string][]DHCPLease `json:"-"`
	CounterDevice   string                 `json:"counterDevice,omitempty"`
	SampledAt       int64                  `json:"sampledAt"`
	Uplinks         []Uplink               `json:"uplinks,omitempty"`
	WANCounters     *InterfaceCounters     `json:"wanCounters,omitempty"`
	Ports           []NetworkPort          `json:"ports,omitempty"`
	Radios          []Radio                `json:"radios,omitempty"`
	Load            []float64              `json:"load,omitempty"`
	MemoryTotal     int64                  `json:"memoryTotal,omitempty"`
	MemoryAvailable *int64                 `json:"memoryAvailable,omitempty"`
	SwapTotal       int64                  `json:"swapTotal,omitempty"`
	SwapFree        int64                  `json:"swapFree,omitempty"`
	Connections     *int                   `json:"connections,omitempty"`
	Mounts          []MountUsage           `json:"mounts,omitempty"`
	LeaseCount      *int                   `json:"leaseCount,omitempty"`
	Stations        map[string][]WiFiLink  `json:"-"`
	Leases          map[string]DHCPLease   `json:"-"`
}

func (n *NetworkDiagnostics) Attach(d *Device) {
	if n == nil || !d.Online {
		return
	}
	if d.ConnectionType != "wired" {
		d.WiFiLinks = n.Stations[d.MAC]
	}
	now := NowMilli()
	for _, lease := range n.Leases6[d.MAC] {
		if lease.ExpiresAt == 0 || lease.ExpiresAt > now {
			d.Leases6 = append(d.Leases6, lease)
		}
	}
	if lease, ok := n.Leases[d.MAC]; ok && lease.IP == d.IP && (lease.ExpiresAt == 0 || lease.ExpiresAt > now) {
		d.Lease = &lease
	}
}

package router

import (
	"context"
	"math"
	"net"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/YukunChow/glinet-lens/internal/store"
)

type systemSample struct {
	Uptime int64
	Load   []float64
	Memory struct {
		Total, Free, Buffered, Cached int64
		Available                     *int64
	}
	Swap struct{ Total, Free int64 }
}

type netDevice struct {
	Wireless, Up bool
	Master       string
	Type         string `json:"devtype"`
	Stats        store.InterfaceCounters
	Link         struct {
		Carrier bool
		Speed   int
		Duplex  string
	}
}

type routeInfo struct {
	Interface, Proto, Device string
	L3                       string `json:"l3_device"`
	Up                       bool
	Metric                   int
	Uptime                   int64
	V4                       []struct{ Address string } `json:"ipv4-address"`
	V6                       []struct{ Address string } `json:"ipv6-address"`
	DNS                      []string                   `json:"dns-server"`
	Route                    []struct {
		Target, Nexthop string
		Mask, Metric    int
	}
}

type station struct {
	MAC           string
	Signal, Noise int
	Connected     int64 `json:"connected_time"`
	Rx            struct{ Rate int }
	Tx            struct {
		Rate            int
		Retries, Failed *uint64
	}
}

type radioRead struct {
	info                   store.Radio
	stations               struct{ Results []station }
	infoCall, stationsCall *ubusCall
}

type reading struct {
	device string
	at     time.Time
	rx, tx float64
	boot   int64
}

func interfaceRate(prev, cur reading, origin string) *store.WANRate {
	elapsed := cur.at.Sub(prev.at).Seconds()
	if prev.device != cur.device || prev.at.IsZero() || elapsed <= 0 || elapsed > 180 ||
		cur.rx < prev.rx || cur.tx < prev.tx || (prev.boot != 0 && cur.boot != 0 && math.Abs(float64(prev.boot-cur.boot)) > 4) {
		return nil
	}
	return &store.WANRate{Timestamp: cur.at.UnixMilli(), Router: origin, Device: cur.device,
		RxBps: int64((cur.rx - prev.rx) * 8 / elapsed), TxBps: int64((cur.tx - prev.tx) * 8 / elapsed)}
}

type diagnosticsCache struct {
	counterUnavailable                   bool
	radioNames                           []string
	view                                 *store.NetworkDiagnostics
	system                               systemSample
	boot                                 time.Time
	rate                                 *store.WANRate
	previous                             reading
	netAt, radioAt, inventoryAt, retryAt time.Time
	note                                 string
}

// Prefer active IPv4 default routes, then IPv6-only routes, ordered by route metric.
// With multiple uplinks the chart names the measured interface rather than summing layers.
func uplinks(ifaces []routeInfo) []store.Uplink {
	type candidate struct {
		link store.Uplink
		ipv4 bool
	}
	var all []candidate
	for _, i := range ifaces {
		if !i.Up || i.L3 == "" {
			continue
		}
		var best *candidate
		for _, r := range i.Route {
			v4 := r.Target == "0.0.0.0"
			if r.Mask != 0 || (!v4 && r.Target != "::") {
				continue
			}
			metric := r.Metric
			if metric == 0 {
				metric = i.Metric
			}
			if best != nil && (best.ipv4 && !v4 || best.ipv4 == v4 && best.link.Metric <= metric) {
				continue
			}
			u := store.Uplink{Name: i.Interface, Device: i.L3, LowerDevice: i.Device, Proto: i.Proto, Gateway: r.Nexthop, DNS: i.DNS, Uptime: i.Uptime, Metric: metric}
			if len(i.V4) > 0 {
				u.IP = i.V4[0].Address
			}
			if len(i.V6) > 0 {
				u.IPv6 = i.V6[0].Address
			}
			// A shared lower port (including a VLAN trunk) cannot be attributed to this uplink.
			for _, other := range ifaces {
				if other.Up && other.Interface != i.Interface && i.Device != "" && (other.Device == i.Device || strings.HasPrefix(other.Device, i.Device+".")) {
					u.LowerDevice = ""
					break
				}
			}
			best = &candidate{u, v4}
		}
		if best != nil {
			all = append(all, *best)
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].ipv4 != all[j].ipv4 {
			return all[i].ipv4
		}
		if all[i].link.Metric != all[j].link.Metric {
			return all[i].link.Metric < all[j].link.Metric
		}
		return all[i].link.Name < all[j].link.Name
	})
	var out []store.Uplink
	for _, c := range all {
		out = append(out, c.link)
	}
	return out
}

func wirelessDevices(devices map[string]netDevice) []string {
	var names []string
	for name, d := range devices {
		if d.Wireless && d.Up {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func physicalPorts(devices map[string]netDevice) []store.NetworkPort {
	var ports []store.NetworkPort
	for name, d := range devices {
		if d.Type != "dsa" && (d.Type != "ethernet" || name == "lo") {
			continue
		}
		ports = append(ports, store.NetworkPort{Name: name, Carrier: d.Link.Carrier, Speed: d.Link.Speed, Duplex: d.Link.Duplex, Counters: d.Stats})
	}
	sort.Slice(ports, func(i, j int) bool { return ports[i].Name < ports[j].Name })
	return ports
}

func collectRadioCalls(names []string, infoDue bool) ([]*ubusCall, map[string]*radioRead) {
	var calls []*ubusCall
	reads := make(map[string]*radioRead)
	for _, name := range names {
		r := &radioRead{}
		params := map[string]string{"device": name}
		r.infoCall = &ubusCall{obj: "iwinfo", method: "info", params: params, out: &r.info}
		r.stationsCall = &ubusCall{obj: "iwinfo", method: "assoclist", params: params, out: &r.stations}
		if infoDue {
			calls = append(calls, r.infoCall)
		}
		calls = append(calls, r.stationsCall)
		reads[name] = r
	}
	return calls, reads
}

func applyRadios(n *store.NetworkDiagnostics, names []string, reads map[string]*radioRead, refreshInfo bool) {
	older := make(map[string]store.Radio)
	for _, r := range n.Radios {
		older[r.Device] = r
	}
	n.Radios = nil
	n.Stations = make(map[string][]store.WiFiLink)
	for _, name := range names {
		r := reads[name]
		if r == nil {
			continue
		}
		info := older[name]
		if refreshInfo {
			info = store.Radio{}
		}
		if r.infoCall.ok {
			info = r.info
		}
		if !r.infoCall.ok && !r.stationsCall.ok && info.Device == "" {
			continue
		}
		info.Device = name
		info.StationCount = nil
		if r.stationsCall.ok {
			count := len(r.stations.Results)
			info.StationCount = &count
			for _, s := range r.stations.Results {
				mac, err := net.ParseMAC(s.MAC)
				if err != nil || len(mac) != 6 {
					continue
				}
				key := strings.ToUpper(mac.String())
				l := store.WiFiLink{Device: name, Channel: info.Channel, RxKbps: max(0, s.Rx.Rate), TxKbps: max(0, s.Tx.Rate), Retries: s.Tx.Retries, Failed: s.Tx.Failed, Connected: max(0, s.Connected)}
				if s.Signal < 0 && s.Signal >= -127 {
					l.Signal = s.Signal
				}
				if s.Noise < 0 && s.Noise >= -127 {
					l.Noise = s.Noise
				}
				n.Stations[key] = append(n.Stations[key], l)
			}
		}
		n.Radios = append(n.Radios, info)
	}
}

type leaseReply struct {
	V4 []reportedLease `json:"dhcp_leases"`
	V6 []reportedLease `json:"dhcp6_leases"`
}

type reportedLease struct {
	MAC       string   `json:"macaddr"`
	IP        string   `json:"ipaddr"`
	IPv6      string   `json:"ip6addr"`
	Addresses []string `json:"ip6addrs"`
	Hostname  string
	Expires   leaseSeconds
}

// rpcd sends false for an unlimited lease and remaining seconds for a finite lease.
type leaseSeconds int64

func (t *leaseSeconds) UnmarshalJSON(data []byte) error {
	if string(data) == "false" {
		*t = -1
		return nil
	}
	n, err := strconv.ParseInt(string(data), 10, 64)
	if err == nil {
		*t = leaseSeconds(n)
	}
	return err
}

func (leases leaseReply) apply(n *store.NetworkDiagnostics, ok bool, now time.Time) {
	n.Leases, n.Leases6, n.LeaseCount, n.Lease6Count = nil, nil, nil, nil
	if !ok {
		return
	}
	n.Leases = make(map[string]store.DHCPLease)
	n.Leases6 = make(map[string][]store.DHCPLease)
	for _, l := range leases.V4 {
		if mac := normMAC(l.MAC); mac != "" && l.IP != "" && l.Expires != 0 {
			n.Leases[mac] = l.lease(l.IP, now)
		}
	}
	for _, l := range leases.V6 {
		mac := normMAC(l.MAC)
		if mac == "" || l.Expires == 0 {
			continue
		}
		addresses := l.Addresses
		if len(addresses) == 0 && l.IPv6 != "" {
			addresses = []string{l.IPv6}
		}
		for _, ip := range addresses {
			n.Leases6[mac] = append(n.Leases6[mac], l.lease(ip, now))
		}
	}
	v4, v6 := len(leases.V4), len(leases.V6)
	n.LeaseCount, n.Lease6Count = &v4, &v6
}

func (l reportedLease) lease(ip string, now time.Time) store.DHCPLease {
	lease := store.DHCPLease{IP: ip, Hostname: l.Hostname}
	if l.Expires > 0 {
		lease.ExpiresAt = now.Add(time.Duration(l.Expires) * time.Second).UnixMilli()
	}
	return lease
}

// Read the two kernel gauges directly where rpcd permits it. This avoids
// starting LuCI's bandwidth-history sampler or fetching individual connections.
type counterFile struct{ Data string }

func (f *counterFile) call(name string) *ubusCall {
	path := "/proc/sys/net/netfilter/" + name
	return &ubusCall{obj: "file", method: "read", readPath: path, params: map[string]string{"path": path}, out: f}
}
func (f counterFile) value() *int {
	n, err := strconv.Atoi(strings.TrimSpace(f.Data))
	if err != nil || n < 0 {
		return nil
	}
	return &n
}

func (c *Client) pollDiagnostics(ctx context.Context, now time.Time, viewing bool) {
	d := &c.diag
	if c.luci == nil || now.Before(d.retryAt) || now.Sub(d.netAt) < networkInterval {
		return
	}
	// Leave room for GL client telemetry and AdGuard if the optional endpoint is slow.
	readCtx, cancel := context.WithTimeout(ctx, 1400*time.Millisecond)
	defer cancel()
	n := store.NetworkDiagnostics{}
	if d.view != nil {
		n = *d.view
	}
	inventoryDue := now.Sub(d.inventoryAt) >= inventoryInterval
	radioDue := inventoryDue || now.Sub(d.radioAt) >= wirelessInterval
	var sys systemSample
	var devices map[string]netDevice
	var ifaces struct{ Interface []routeInfo }
	var leases leaseReply
	var mounts struct{ Result []store.MountUsage }
	var conn struct{ Result [][]int64 }
	var countFile, limitFile counterFile
	sysCall := &ubusCall{obj: "system", method: "info", out: &sys}
	devCall := &ubusCall{obj: "luci-rpc", method: "getNetworkDevices", out: &devices}
	routeCall := &ubusCall{obj: "network.interface", method: "dump", out: &ifaces}
	leaseCall := &ubusCall{obj: "luci-rpc", method: "getDHCPLeases", out: &leases}
	mountCall := &ubusCall{obj: "luci", method: "getMountPoints", out: &mounts}
	connCall := &ubusCall{obj: "luci", method: "getRealtimeStats", params: map[string]string{"mode": "conntrack"}, out: &conn}
	calls := []*ubusCall{sysCall, devCall}
	if inventoryDue {
		calls = append(calls, routeCall, leaseCall, mountCall, limitFile.call("nf_conntrack_max"))
	}
	oldNames := d.radioNames
	var reads map[string]*radioRead
	if radioDue {
		radioCalls, rs := collectRadioCalls(oldNames, inventoryDue)
		reads = rs
		calls = append(calls, radioCalls...)
		calls = append(calls, countFile.call("nf_conntrack_count"))
		if viewing && d.counterUnavailable {
			calls = append(calls, connCall)
		}
	}
	if err := c.luci.batch(readCtx, calls); err != nil {
		*d = diagnosticsCache{retryAt: now.Add(time.Minute), note: "LuCI 网络采集暂不可用，1 分钟后重试"}
		return
	}
	d.netAt = time.Now()
	n.SampledAt = d.netAt.UnixMilli()
	d.system = systemSample{}
	d.boot = time.Time{}
	n.Load = nil
	n.MemoryTotal = 0
	n.MemoryAvailable = nil
	n.SwapTotal = 0
	n.SwapFree = 0
	if sysCall.ok {
		d.system = sys
		for _, v := range sys.Load {
			n.Load = append(n.Load, v/65536)
		}
		n.MemoryTotal = sys.Memory.Total
		n.MemoryAvailable = sys.Memory.Available
		n.SwapTotal, n.SwapFree = sys.Swap.Total, sys.Swap.Free
		if sys.Uptime > 0 {
			d.boot = d.netAt.Add(-time.Duration(sys.Uptime) * time.Second)
		}
	}
	if inventoryDue {
		d.inventoryAt = now
		n.Uplinks = uplinks(ifaces.Interface)
		n.ConnectionLimit = limitFile.value()
		leases.apply(&n, leaseCall.ok, now)
		n.Mounts = nil
		if mountCall.ok {
			for _, m := range mounts.Result {
				if m.Size > 0 && (m.Mount == "/" || m.Mount == "/overlay" || m.Mount == "/tmp" || strings.HasPrefix(m.Mount, "/mnt/")) {
					n.Mounts = append(n.Mounts, m)
				}
			}
		}
	}
	d.sampleWAN(&n, devices, c.s.Base())
	names := wirelessDevices(devices)
	if radioDue || !slices.Equal(names, oldNames) {
		refreshInfo := inventoryDue
		if !slices.Equal(names, oldNames) {
			// New or removed APs are discovered by netifd, including vendor-specific names.
			var extra []*ubusCall
			extra, reads = collectRadioCalls(names, true)
			if len(extra) > 0 {
				_ = c.luci.batch(readCtx, extra)
			}
			refreshInfo = true
		}
		applyRadios(&n, names, reads, refreshInfo)
		d.radioAt = now
		d.radioNames = names
	}
	if radioDue {
		n.Connections = countFile.value()
		d.counterUnavailable = n.Connections == nil
		if rows := conn.Result; d.counterUnavailable && connCall.ok && len(rows) > 0 {
			row := rows[len(rows)-1]
			if len(row) == 4 && math.Abs(float64(now.Unix()-row[0])) < 30 {
				total := int(row[1] + row[2] + row[3])
				n.Connections = &total
			}
		}
	}
	if !sysCall.ok && !devCall.ok && len(n.Uplinks) == 0 && n.LeaseCount == nil && len(n.Mounts) == 0 && n.Connections == nil {
		*d = diagnosticsCache{retryAt: now.Add(time.Minute), note: "LuCI 未返回可用的网络指标，1 分钟后重试"}
		return
	}
	d.view = &n
	d.note = ""
}

// An exclusive physical PPPoE carrier includes offloaded frames that can bypass
// the PPP netdev counters. Keep its name distinct from the routed L3 interface.
func (d *diagnosticsCache) sampleWAN(n *store.NetworkDiagnostics, devices map[string]netDevice, origin string) {
	n.Ports = physicalPorts(devices)
	d.rate, n.WANCounters, n.CounterDevice = nil, nil, ""
	prev := d.previous
	d.previous = reading{}
	if len(n.Uplinks) == 0 {
		return
	}
	u := n.Uplinks[0]
	name := u.Device
	lower := devices[u.LowerDevice]
	if u.Proto == "pppoe" && lower.Up && lower.Master == "" && (lower.Type == "ethernet" || lower.Type == "dsa") && lower.Stats.RxBytes != nil && lower.Stats.TxBytes != nil {
		name = u.LowerDevice
	}
	dev := devices[name]
	stats := dev.Stats
	if !dev.Up || stats.RxBytes == nil || stats.TxBytes == nil || *stats.RxBytes < 0 || *stats.TxBytes < 0 {
		return
	}
	n.CounterDevice, n.WANCounters = name, &stats
	d.previous = reading{device: name, at: d.netAt, rx: *stats.RxBytes, tx: *stats.TxBytes}
	if !d.boot.IsZero() {
		d.previous.boot = d.boot.Unix()
	}
	d.rate = interfaceRate(prev, d.previous, origin)
}

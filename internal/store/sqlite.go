package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// Store wraps SQLite persistence for time-series router metrics, devices, trajectories, and AdGuard DNS DPI logs.
type Store struct {
	db *sql.DB
	mu sync.RWMutex
}

func New(dbPath string) (*Store, error) {
	dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS system_metrics (
	timestamp INTEGER PRIMARY KEY,
	cpu_load REAL NOT NULL,
	memory_used_pct REAL NOT NULL,
	temp_celsius REAL NOT NULL,
	wan_rx_bps INTEGER NOT NULL,
	wan_tx_bps INTEGER NOT NULL,
	online_devices INTEGER NOT NULL,
	conntrack INTEGER NOT NULL,
	dns_qps REAL NOT NULL,
	dns_blocked_pct REAL NOT NULL
);

CREATE TABLE IF NOT EXISTS devices (
	mac TEXT PRIMARY KEY,
	ip TEXT NOT NULL DEFAULT '',
	hostname TEXT NOT NULL DEFAULT '',
	nickname TEXT NOT NULL DEFAULT '',
	custom_icon TEXT NOT NULL DEFAULT '',
	vendor TEXT NOT NULL DEFAULT '',
	connection_type TEXT NOT NULL DEFAULT 'wired',
	interface_name TEXT NOT NULL DEFAULT '',
	live_down_bps INTEGER NOT NULL DEFAULT 0,
	live_up_bps INTEGER NOT NULL DEFAULT 0,
	total_rx_bytes INTEGER NOT NULL DEFAULT 0,
	total_tx_bytes INTEGER NOT NULL DEFAULT 0,
	online INTEGER NOT NULL DEFAULT 1,
	blocked INTEGER NOT NULL DEFAULT 0,
	ratelimit_down_kbps INTEGER NOT NULL DEFAULT 0,
	ratelimit_up_kbps INTEGER NOT NULL DEFAULT 0,
	static_ip TEXT NOT NULL DEFAULT '',
	first_seen INTEGER NOT NULL,
	last_seen INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS device_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	timestamp INTEGER NOT NULL,
	mac TEXT NOT NULL,
	device_name TEXT NOT NULL,
	event_type TEXT NOT NULL,
	summary TEXT NOT NULL,
	command_hint TEXT NOT NULL DEFAULT '',
	severity TEXT NOT NULL DEFAULT 'info'
);
CREATE INDEX IF NOT EXISTS idx_device_events_ts ON device_events(timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_device_events_mac ON device_events(mac, timestamp DESC);

CREATE TABLE IF NOT EXISTS dns_queries (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	timestamp INTEGER NOT NULL,
	client_ip TEXT NOT NULL,
	client_mac TEXT NOT NULL DEFAULT '',
	device_name TEXT NOT NULL DEFAULT '',
	domain TEXT NOT NULL,
	query_type TEXT NOT NULL DEFAULT 'A',
	blocked INTEGER NOT NULL DEFAULT 0,
	reason TEXT NOT NULL DEFAULT '',
	upstream TEXT NOT NULL DEFAULT '',
	elapsed_ms REAL NOT NULL DEFAULT 0,
	answer TEXT NOT NULL DEFAULT '',
	app_id TEXT NOT NULL DEFAULT 'other',
	app_name TEXT NOT NULL DEFAULT '',
	category TEXT NOT NULL DEFAULT '',
	app_color TEXT NOT NULL DEFAULT '#64748B',
	app_icon TEXT NOT NULL DEFAULT 'globe'
);
CREATE INDEX IF NOT EXISTS idx_dns_queries_ts ON dns_queries(timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_dns_queries_mac ON dns_queries(client_mac, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_dns_queries_app ON dns_queries(app_id);
`
	if _, err := s.db.Exec(schema + routerLogSchema); err != nil {
		return err
	}
	_, _ = s.db.Exec(`ALTER TABLE devices ADD COLUMN custom_icon TEXT NOT NULL DEFAULT ''`)
	_, _ = s.db.Exec(`ALTER TABLE dns_queries ADD COLUMN rule TEXT NOT NULL DEFAULT ''`)
	var exists int
	if err := s.db.QueryRow(`SELECT count(*) FROM pragma_table_info('system_metrics') WHERE name='wan_sample'`).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		_, err := s.db.Exec(`ALTER TABLE system_metrics ADD COLUMN wan_sample TEXT`)
		return err
	}
	return nil
}

func (s *Store) GetSettings() (Settings, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Nothing is configured out of the box: the UI opens the setup dialog until an endpoint is filled in.
	def := Settings{
		AdGuardProtection: true,
		PollIntervalSec:   2,
		AdGuardPollSec:    4,
		AdGuardQueryLimit: 80,
	}

	var raw string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = 'app_settings'`).Scan(&raw)
	if err == sql.ErrNoRows {
		return def, nil
	}
	if err != nil {
		return def, err
	}
	if err := json.Unmarshal([]byte(raw), &def); err != nil {
		return def, nil
	}
	if def.PollIntervalSec < 1 {
		def.PollIntervalSec = 2
	}
	if def.IdlePollSec < def.PollIntervalSec {
		def.IdlePollSec = 10
	}
	if def.AdGuardPollSec < 2 {
		def.AdGuardPollSec = 4
	}
	if def.AdGuardQueryLimit < 20 || def.AdGuardQueryLimit > 500 {
		def.AdGuardQueryLimit = 80
	}
	return def, nil
}

func (s *Store) SaveSettings(cfg Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO settings(key, value) VALUES('app_settings', ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, string(b))
	return err
}

func (s *Store) InsertSystemPoint(pt SystemPoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var sample any
	if pt.WAN != nil {
		encoded, err := json.Marshal(pt.WAN)
		if err != nil {
			return err
		}
		sample = string(encoded)
	}
	_, err := s.db.Exec(`INSERT OR REPLACE INTO system_metrics(
		timestamp, cpu_load, memory_used_pct, temp_celsius, wan_rx_bps, wan_tx_bps,
		online_devices, conntrack, dns_qps, dns_blocked_pct, wan_sample
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		pt.Timestamp, pt.CPULoad, pt.MemoryUsedPct, pt.TempCelsius,
		pt.WanRxBps, pt.WanTxBps, pt.OnlineDevices, pt.Conntrack, pt.DnsQps, pt.DnsBlockedPct, sample,
	)
	if err != nil {
		return err
	}
	// Prune metrics older than 24 hours to keep embedded SQLite lean
	cutoff := time.Now().Add(-24 * time.Hour).UnixMilli()
	_, _ = s.db.Exec(`DELETE FROM system_metrics WHERE timestamp < ?`, cutoff)
	return nil
}

func (s *Store) GetRecentMetrics(limit int) ([]SystemPoint, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 60
	}
	rows, err := s.db.Query(`SELECT timestamp, cpu_load, memory_used_pct, temp_celsius,
		wan_rx_bps, wan_tx_bps, online_devices, conntrack, dns_qps, dns_blocked_pct, wan_sample
		FROM system_metrics ORDER BY timestamp DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pts []SystemPoint
	for rows.Next() {
		var p SystemPoint
		var sample sql.NullString
		if err := rows.Scan(&p.Timestamp, &p.CPULoad, &p.MemoryUsedPct, &p.TempCelsius,
			&p.WanRxBps, &p.WanTxBps, &p.OnlineDevices, &p.Conntrack, &p.DnsQps, &p.DnsBlockedPct, &sample); err != nil {
			return nil, err
		}
		if sample.Valid {
			if err := json.Unmarshal([]byte(sample.String), &p.WAN); err != nil {
				return nil, err
			}
		}
		pts = append(pts, p)
	}
	// Reverse to chronological ascending order for charts
	for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
		pts[i], pts[j] = pts[j], pts[i]
	}
	return pts, rows.Err()
}

// UpsertDeviceTelemetry stores what the router reports; the user-owned nickname and icon are never touched.
func (s *Store) UpsertDeviceTelemetry(d Device) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	mac := strings.ToUpper(strings.TrimSpace(d.MAC))
	if mac == "" {
		return nil
	}
	now := NowMilli()
	if d.FirstSeen == 0 {
		d.FirstSeen = now
	}
	if d.LastSeen == 0 {
		d.LastSeen = now
	}

	onlineInt := 0
	if d.Online {
		onlineInt = 1
	}
	blockedInt := 0
	if d.Blocked {
		blockedInt = 1
	}

	// The router is the source of truth for block / rate-limit / reservation state, so those follow telemetry too.
	_, err := s.db.Exec(`INSERT INTO devices(
		mac, ip, hostname, nickname, vendor, connection_type, interface_name,
		live_down_bps, live_up_bps, total_rx_bytes, total_tx_bytes, online, blocked,
		ratelimit_down_kbps, ratelimit_up_kbps, static_ip, first_seen, last_seen
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(mac) DO UPDATE SET
		ip = CASE WHEN excluded.ip != '' THEN excluded.ip ELSE devices.ip END,
		hostname = CASE WHEN excluded.hostname != '' THEN excluded.hostname ELSE devices.hostname END,
		vendor = CASE WHEN excluded.vendor != '' THEN excluded.vendor ELSE devices.vendor END,
		connection_type = excluded.connection_type,
		interface_name = excluded.interface_name,
		live_down_bps = excluded.live_down_bps,
		live_up_bps = excluded.live_up_bps,
		total_rx_bytes = excluded.total_rx_bytes,
		total_tx_bytes = excluded.total_tx_bytes,
		online = excluded.online,
		blocked = excluded.blocked,
		ratelimit_down_kbps = excluded.ratelimit_down_kbps,
		ratelimit_up_kbps = excluded.ratelimit_up_kbps,
		static_ip = excluded.static_ip,
		last_seen = CASE WHEN excluded.online = 1 THEN excluded.last_seen ELSE devices.last_seen END`,
		mac, d.IP, d.Hostname, d.Nickname, d.Vendor, d.ConnectionType, d.InterfaceName,
		d.LiveDownBps, d.LiveUpBps, d.TotalRxBytes, d.TotalTxBytes, onlineInt, blockedInt,
		d.RateLimitDownKb, d.RateLimitUpKb, d.StaticIP, d.FirstSeen, d.LastSeen,
	)
	return err
}

// MarkOfflineExcept marks every device the router no longer lists as offline (and idle).
func (s *Store) MarkOfflineExcept(macs []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(macs) == 0 {
		_, err := s.db.Exec(`UPDATE devices SET online = 0, live_down_bps = 0, live_up_bps = 0`)
		return err
	}
	args := make([]any, len(macs))
	for i, m := range macs {
		args[i] = strings.ToUpper(m)
	}
	q := `UPDATE devices SET online = 0, live_down_bps = 0, live_up_bps = 0 WHERE mac NOT IN (?` +
		strings.Repeat(",?", len(macs)-1) + `)`
	_, err := s.db.Exec(q, args...)
	return err
}

func (s *Store) GetDevice(mac string) (Device, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	mac = strings.ToUpper(strings.TrimSpace(mac))
	var d Device
	var onlineInt, blockedInt int
	err := s.db.QueryRow(`SELECT mac, ip, hostname, nickname, custom_icon, vendor, connection_type,
		interface_name, live_down_bps, live_up_bps,
		total_rx_bytes, total_tx_bytes, online, blocked, ratelimit_down_kbps, ratelimit_up_kbps,
		static_ip, first_seen, last_seen FROM devices WHERE mac = ?`, mac).Scan(
		&d.MAC, &d.IP, &d.Hostname, &d.Nickname, &d.CustomIcon, &d.Vendor, &d.ConnectionType,
		&d.InterfaceName, &d.LiveDownBps, &d.LiveUpBps,
		&d.TotalRxBytes, &d.TotalTxBytes, &onlineInt, &blockedInt, &d.RateLimitDownKb, &d.RateLimitUpKb,
		&d.StaticIP, &d.FirstSeen, &d.LastSeen,
	)
	if err != nil {
		return Device{}, false
	}
	d.Online = onlineInt == 1
	d.Blocked = blockedInt == 1
	return d, true
}

func (s *Store) SetDeviceBlocked(mac string, blocked bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	val := 0
	if blocked {
		val = 1
	}
	_, err := s.db.Exec(`UPDATE devices SET blocked = ?,
		live_down_bps = CASE WHEN ? = 1 THEN 0 ELSE live_down_bps END,
		live_up_bps = CASE WHEN ? = 1 THEN 0 ELSE live_up_bps END
		WHERE mac = ?`, val, val, val, strings.ToUpper(strings.TrimSpace(mac)))
	return err
}

func (s *Store) SetDeviceNickname(mac, nickname string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(`UPDATE devices SET nickname = ? WHERE mac = ?`,
		strings.TrimSpace(nickname), strings.ToUpper(strings.TrimSpace(mac)))
	return err
}

func (s *Store) SetDeviceCustomIcon(mac, customIcon string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(`UPDATE devices SET custom_icon = ? WHERE mac = ?`,
		strings.TrimSpace(customIcon), strings.ToUpper(strings.TrimSpace(mac)))
	return err
}

func (s *Store) SetDeviceRateLimit(mac string, downKbps, upKbps int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if downKbps < 0 {
		downKbps = 0
	}
	if upKbps < 0 {
		upKbps = 0
	}
	_, err := s.db.Exec(`UPDATE devices SET ratelimit_down_kbps = ?, ratelimit_up_kbps = ? WHERE mac = ?`,
		downKbps, upKbps, strings.ToUpper(strings.TrimSpace(mac)))
	return err
}

func (s *Store) SetDeviceStaticIP(mac, staticIP string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	ip := strings.TrimSpace(staticIP)
	mac = strings.ToUpper(strings.TrimSpace(mac))
	if ip != "" {
		_, err := s.db.Exec(`UPDATE devices SET static_ip = ?, ip = ? WHERE mac = ?`, ip, ip, mac)
		return err
	}
	_, err := s.db.Exec(`UPDATE devices SET static_ip = '' WHERE mac = ?`, mac)
	return err
}

func (s *Store) ListDevicesWithDpi() ([]Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rows, err := s.db.Query(`SELECT mac, ip, hostname, nickname, custom_icon, vendor, connection_type,
		interface_name, live_down_bps, live_up_bps,
		total_rx_bytes, total_tx_bytes, online, blocked, ratelimit_down_kbps, ratelimit_up_kbps,
		static_ip, first_seen, last_seen FROM devices`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Device
	byMAC := map[string]int{}
	byIP := map[string]int{}

	for rows.Next() {
		var d Device
		var onlineInt, blockedInt int
		if err := rows.Scan(
			&d.MAC, &d.IP, &d.Hostname, &d.Nickname, &d.CustomIcon, &d.Vendor, &d.ConnectionType,
			&d.InterfaceName, &d.LiveDownBps, &d.LiveUpBps,
			&d.TotalRxBytes, &d.TotalTxBytes, &onlineInt, &blockedInt, &d.RateLimitDownKb, &d.RateLimitUpKb,
			&d.StaticIP, &d.FirstSeen, &d.LastSeen,
		); err != nil {
			return nil, err
		}
		d.Online = onlineInt == 1
		d.Blocked = blockedInt == 1
		d.TopApps = []DeviceAppUsage{}
		idx := len(list)
		list = append(list, d)
		byMAC[d.MAC] = idx
		if d.IP != "" {
			byIP[d.IP] = idx
		}
	}

	// Aggregate per-device DNS & App DPI stats over the last 6 hours
	cutoff := time.Now().Add(-6 * time.Hour).UnixMilli()
	qRows, err := s.db.Query(`SELECT client_mac, client_ip, app_id, app_name, category, app_color, app_icon,
		COUNT(*) as cnt, SUM(blocked) as blk, MAX(timestamp) as last_ts
		FROM dns_queries WHERE timestamp >= ?
		GROUP BY client_mac, client_ip, app_id, app_name, category, app_color, app_icon`, cutoff)
	if err == nil {
		defer qRows.Close()
		type aggKey struct {
			devIdx int
			appID  string
		}
		devApps := map[aggKey]*DeviceAppUsage{}
		devTotals := map[int]int{}
		devBlocked := map[int]int{}

		for qRows.Next() {
			var cMac, cIP, appID, appName, cat, color, icon string
			var cnt, blk int
			var lastTs int64
			if err := qRows.Scan(&cMac, &cIP, &appID, &appName, &cat, &color, &icon, &cnt, &blk, &lastTs); err != nil {
				continue
			}
			idx, ok := byMAC[cMac]
			if !ok {
				idx, ok = byIP[cIP]
			}
			if !ok {
				continue
			}
			devTotals[idx] += cnt
			devBlocked[idx] += blk
			k := aggKey{devIdx: idx, appID: appID}
			if existing, exists := devApps[k]; exists {
				existing.QueryCount += cnt
				existing.BlockedCount += blk
				if lastTs > existing.LastSeen {
					existing.LastSeen = lastTs
				}
			} else {
				devApps[k] = &DeviceAppUsage{
					AppID:        appID,
					AppName:      appName,
					Category:     cat,
					Color:        color,
					Icon:         icon,
					QueryCount:   cnt,
					BlockedCount: blk,
					LastSeen:     lastTs,
				}
			}
		}

		grouped := map[int][]DeviceAppUsage{}
		for k, v := range devApps {
			tot := devTotals[k.devIdx]
			if tot > 0 {
				v.SharePct = float64(v.QueryCount) * 100.0 / float64(tot)
			}
			grouped[k.devIdx] = append(grouped[k.devIdx], *v)
		}

		for idx := range list {
			list[idx].DnsQueriesTotal = devTotals[idx]
			list[idx].DnsBlockedTotal = devBlocked[idx]
			apps := grouped[idx]
			sort.Slice(apps, func(i, j int) bool {
				return apps[i].QueryCount > apps[j].QueryCount
			})
			if len(apps) > 6 {
				apps = apps[:6]
			}
			if apps != nil {
				list[idx].TopApps = apps
			}
		}
	}

	// Sort online first, then by live throughput desc, then MAC
	sort.Slice(list, func(i, j int) bool {
		if list[i].Online != list[j].Online {
			return list[i].Online
		}
		ti := list[i].LiveDownBps + list[i].LiveUpBps
		tj := list[j].LiveDownBps + list[j].LiveUpBps
		if ti != tj {
			return ti > tj
		}
		return list[i].MAC < list[j].MAC
	})
	return list, nil
}

func (s *Store) InsertEvent(ev DeviceEvent) (DeviceEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if ev.Timestamp == 0 {
		ev.Timestamp = NowMilli()
	}
	if ev.Severity == "" {
		ev.Severity = "info"
	}
	res, err := s.db.Exec(`INSERT INTO device_events(timestamp, mac, device_name, event_type, summary, command_hint, severity)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ev.Timestamp, strings.ToUpper(ev.MAC), ev.DeviceName, ev.EventType, ev.Summary, ev.CommandHint, ev.Severity)
	if err != nil {
		return ev, err
	}
	ev.ID, _ = res.LastInsertId()
	_, _ = s.db.Exec(`DELETE FROM device_events WHERE id NOT IN (SELECT id FROM device_events ORDER BY timestamp DESC LIMIT 500)`)
	return ev, nil
}

func (s *Store) ListEvents(mac string, limit int) ([]DeviceEvent, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.EventHistory(context.Background(), HistoryQuery{MAC: mac, Limit: limit})
}

func (s *Store) EventHistory(ctx context.Context, h HistoryQuery) ([]DeviceEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tail, args := h.selectTail("mac")
	rows, err := s.db.QueryContext(ctx, `SELECT id, timestamp, mac, device_name, event_type, summary, command_hint, severity FROM device_events`+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []DeviceEvent
	for rows.Next() {
		var e DeviceEvent
		if err := rows.Scan(&e.ID, &e.Timestamp, &e.MAC, &e.DeviceName, &e.EventType, &e.Summary, &e.CommandHint, &e.Severity); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	if out == nil {
		out = []DeviceEvent{}
	}
	return out, rows.Err()
}

func (s *Store) InsertDnsQueries(records []DnsQueryRecord) error {
	if len(records) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO dns_queries(
		timestamp, client_ip, client_mac, device_name, domain, query_type,
		blocked, reason, rule, upstream, elapsed_ms, answer,
		app_id, app_name, category, app_color, app_icon
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, r := range records {
		blk := 0
		if r.Blocked {
			blk = 1
		}
		if r.Timestamp == 0 {
			r.Timestamp = NowMilli()
		}
		_, err := stmt.Exec(
			r.Timestamp, r.ClientIP, strings.ToUpper(r.ClientMAC), r.DeviceName,
			r.Domain, r.QueryType, blk, r.Reason, r.Rule, r.Upstream, r.ElapsedMs, r.Answer,
			r.AppID, r.AppName, r.Category, r.AppColor, r.AppIcon,
		)
		if err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	// Keep recent 8000 DNS records in SQLite for snappy DPI analytics
	_, _ = s.db.Exec(`DELETE FROM dns_queries WHERE id NOT IN (SELECT id FROM dns_queries ORDER BY timestamp DESC LIMIT 8000)`)
	return nil
}

// DnsBlockCounts returns total and blocked query counts recorded since sinceMs (0 = all retained rows).
func (s *Store) DnsBlockCounts(sinceMs int64) (total, blocked int, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var t, b sql.NullInt64
	err = s.db.QueryRow(`SELECT COUNT(*), SUM(blocked) FROM dns_queries WHERE timestamp >= ?`, sinceMs).Scan(&t, &b)
	return int(t.Int64), int(b.Int64), err
}

func (s *Store) ListRecentDns(mac string, limit int) ([]DnsQueryRecord, error) {
	if limit <= 0 {
		limit = 80
	}
	return s.DNSHistory(context.Background(), HistoryQuery{MAC: mac, Limit: limit})
}

func (s *Store) DNSHistory(ctx context.Context, h HistoryQuery) ([]DnsQueryRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tail, args := h.selectTail("client_mac")
	rows, err := s.db.QueryContext(ctx, `SELECT id, timestamp, client_ip, client_mac, device_name, domain, query_type, blocked, reason, rule, upstream, elapsed_ms, answer, app_id, app_name, category, app_color, app_icon FROM dns_queries`+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []DnsQueryRecord
	for rows.Next() {
		var r DnsQueryRecord
		var blk int
		if err := rows.Scan(
			&r.ID, &r.Timestamp, &r.ClientIP, &r.ClientMAC, &r.DeviceName, &r.Domain,
			&r.QueryType, &blk, &r.Reason, &r.Rule, &r.Upstream, &r.ElapsedMs, &r.Answer,
			&r.AppID, &r.AppName, &r.Category, &r.AppColor, &r.AppIcon,
		); err != nil {
			return nil, err
		}
		r.Blocked = blk == 1
		out = append(out, r)
	}
	if out == nil {
		out = []DnsQueryRecord{}
	}
	return out, rows.Err()
}

func (s *Store) GetDpiSummary(mac string, protectionActive bool) (DpiSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sum := DpiSummary{
		ProtectionActive: protectionActive,
		TopApps:          []DeviceAppUsage{},
		TopDomains:       []DomainStat{},
		TopBlocked:       []DomainStat{},
	}

	where := ""
	var args []any
	if mac != "" {
		where = "WHERE client_mac = ?"
		args = append(args, strings.ToUpper(mac))
	}

	var total, blocked sql.NullInt64
	var avgLat sql.NullFloat64
	err := s.db.QueryRow(fmt.Sprintf(`SELECT COUNT(*), SUM(blocked), AVG(elapsed_ms) FROM dns_queries %s`, where), args...).
		Scan(&total, &blocked, &avgLat)
	if err != nil {
		return sum, err
	}
	sum.TotalQueries = int(total.Int64)
	sum.BlockedQueries = int(blocked.Int64)
	sum.AvgLatencyMs = avgLat.Float64
	if sum.TotalQueries > 0 {
		sum.BlockRatePct = float64(sum.BlockedQueries) * 100.0 / float64(sum.TotalQueries)
	}

	// Top Apps
	appRows, err := s.db.Query(fmt.Sprintf(`SELECT app_id, app_name, category, app_color, app_icon,
		COUNT(*) as cnt, SUM(blocked) as blk, MAX(timestamp) as last_ts
		FROM dns_queries %s
		GROUP BY app_id, app_name, category, app_color, app_icon
		ORDER BY cnt DESC LIMIT 12`, where), args...)
	if err == nil {
		defer appRows.Close()
		for appRows.Next() {
			var u DeviceAppUsage
			if err := appRows.Scan(&u.AppID, &u.AppName, &u.Category, &u.Color, &u.Icon, &u.QueryCount, &u.BlockedCount, &u.LastSeen); err == nil {
				if sum.TotalQueries > 0 {
					u.SharePct = float64(u.QueryCount) * 100.0 / float64(sum.TotalQueries)
				}
				if u.AppID != "other" {
					sum.ActiveAppsCount++
				}
				sum.TopApps = append(sum.TopApps, u)
			}
		}
	}

	// Top Domains
	domRows, err := s.db.Query(fmt.Sprintf(`SELECT domain, app_id, app_name, app_color,
		COUNT(*) as cnt, SUM(blocked) as blk, AVG(elapsed_ms) as lat
		FROM dns_queries %s
		GROUP BY domain, app_id, app_name, app_color
		ORDER BY cnt DESC LIMIT 10`, where), args...)
	if err == nil {
		defer domRows.Close()
		for domRows.Next() {
			var d DomainStat
			if err := domRows.Scan(&d.Domain, &d.AppID, &d.AppName, &d.Color, &d.QueryCount, &d.BlockedCount, &d.AvgLatencyMs); err == nil {
				sum.TopDomains = append(sum.TopDomains, d)
			}
		}
	}

	// Top Blocked Domains
	blkWhere := "WHERE blocked = 1"
	var blkArgs []any
	if mac != "" {
		blkWhere = "WHERE blocked = 1 AND client_mac = ?"
		blkArgs = append(blkArgs, strings.ToUpper(mac))
	}
	blkRows, err := s.db.Query(fmt.Sprintf(`SELECT domain, app_id, app_name, app_color,
		COUNT(*) as cnt, SUM(blocked) as blk, AVG(elapsed_ms) as lat
		FROM dns_queries %s
		GROUP BY domain, app_id, app_name, app_color
		ORDER BY cnt DESC LIMIT 8`, blkWhere), blkArgs...)
	if err == nil {
		defer blkRows.Close()
		for blkRows.Next() {
			var d DomainStat
			if err := blkRows.Scan(&d.Domain, &d.AppID, &d.AppName, &d.Color, &d.QueryCount, &d.BlockedCount, &d.AvgLatencyMs); err == nil {
				sum.TopBlocked = append(sum.TopBlocked, d)
			}
		}
	}

	return sum, nil
}

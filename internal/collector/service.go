package collector

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/YukunChow/glinet-lens/internal/adguard"
	"github.com/YukunChow/glinet-lens/internal/dpi"
	"github.com/YukunChow/glinet-lens/internal/glinet"
	"github.com/YukunChow/glinet-lens/internal/router"
	"github.com/YukunChow/glinet-lens/internal/store"
)

// HubBroadcaster pushes updates to connected dashboards and reports how many are open.
type HubBroadcaster interface {
	BroadcastJSON(msgType string, payload any)
	Viewers() int
}

// ErrUnsupported marks controls the router cannot apply in its current configuration (API maps it to 409).
var ErrUnsupported = router.ErrUnsupported

// controlSettle is how long a just-applied control wins over router reports: GL applies changes asynchronously
// (its own panel waits ~5 s before re-reading), so an immediate poll may still show the old state.
const controlSettle = 8 * time.Second

// Service polls the GL.iNet router and its bundled AdGuard Home and applies GL-native controls.
// Polling is adaptive: PollIntervalSec while a dashboard is open, IdlePollSec otherwise.
type Service struct {
	store      *store.Store
	hub        HubBroadcaster
	tickMu     sync.Mutex
	dnsPoll    adguardPollState // owned by the serialized collection tick
	viewerWake chan struct{}
	wake       chan struct{}
	logWake    chan struct{}

	mu           sync.RWMutex
	lastBoard    store.RouterBoardInfo
	aghActive    bool
	lastError    string // router poll error
	lastAghError string // AdGuard Home poll error
	pending      map[string]pendingControl

	clientMu  sync.Mutex
	clientKey string
	rt        *router.Client
	agh       *adguard.Client
}

type adguardPollState struct {
	client                        *adguard.Client
	lastQuery, retryAt, lastStats time.Time
	cursor                        int64
	blockedPct, qps               float64
}

type pendingControl struct {
	until    time.Time
	blocked  *bool
	downKbps *int
	upKbps   *int
	staticIP *string
}

func NewService(st *store.Store, hub HubBroadcaster) *Service {
	return &Service{store: st, hub: hub, viewerWake: make(chan struct{}, 1), wake: make(chan struct{}, 1), logWake: make(chan struct{}, 1), pending: map[string]pendingControl{}}
}

// clients returns the router and AdGuard clients for the current settings, sharing one GL admin session.
func (s *Service) clients(cfg store.Settings) (*router.Client, *adguard.Client) {
	key := strings.Join([]string{cfg.RouterURL, cfg.RouterPassword, cfg.AdGuardURL}, "\x00")
	s.clientMu.Lock()
	defer s.clientMu.Unlock()
	if s.rt == nil || s.clientKey != key {
		session := glinet.NewSession(cfg.RouterURL, cfg.RouterPassword)
		aghURL := strings.TrimSpace(cfg.AdGuardURL)
		if aghURL == "" {
			aghURL = adguard.DefaultURL(session.Base())
		}
		s.rt, s.agh, s.clientKey = router.NewWithLuCI(session, cfg.RouterPassword), adguard.NewClient(aghURL, session), key
	}
	return s.rt, s.agh
}

// ViewerConnected re-evaluates the interval. Reopening a tab cannot force a
// fresh poll before the configured viewing interval has elapsed.
func (s *Service) ViewerConnected() {
	select {
	case s.viewerWake <- struct{}{}:
	default:
	}
}

// Wake triggers an immediate poll after a management change.
func (s *Service) Wake() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Service) Start(ctx context.Context) error {
	s.runTick(ctx)
	go s.runLogArchive(ctx)
	go func() {
		lastTick := time.Now()
		for {
			wait := time.Until(lastTick.Add(s.interval()))
			select {
			case <-ctx.Done():
				return
			case <-s.viewerWake:
				continue
			case <-time.After(wait):
			case <-s.wake:
			}
			s.runTick(ctx)
			lastTick = time.Now()
		}
	}()
	return nil
}

func (s *Service) interval() time.Duration {
	cfg, _ := s.store.GetSettings()
	if s.hub != nil && s.hub.Viewers() > 0 {
		return time.Duration(max(cfg.PollIntervalSec, 1)) * time.Second
	}
	return time.Duration(max(cfg.IdlePollSec, cfg.PollIntervalSec, 2)) * time.Second
}

func (s *Service) RefreshNow(ctx context.Context) {
	s.runTick(ctx)
	select {
	case s.logWake <- struct{}{}:
	default:
	}
}

func (s *Service) runTick(ctx context.Context) {
	s.tickMu.Lock()
	defer s.tickMu.Unlock()
	if ctx.Err() != nil {
		return
	}
	cfg, err := s.store.GetSettings()
	if err != nil {
		return
	}
	if !cfg.Configured() {
		s.mu.Lock()
		s.lastBoard, s.lastError, s.lastAghError, s.aghActive = store.RouterBoardInfo{}, "", "", false
		s.mu.Unlock()
		s.broadcastRefresh(nil)
		return
	}

	tCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	rt, agh := s.clients(cfg)

	var pt store.SystemPoint
	board, point, devs, err := rt.Collect(tCtx, s.hub != nil && s.hub.Viewers() > 0)
	if err != nil {
		s.setError(&s.lastError, "router", err)
		s.mu.Lock()
		s.lastBoard.Network = nil
		s.lastBoard.Storage, s.lastBoard.FanRPM = nil, nil
		s.lastBoard.NetworkNote = "本次路由器采集失败，网络采样已暂停"
		s.mu.Unlock()
	} else {
		s.setError(&s.lastError, "router", nil)
		pt = point
		macs := make([]string, 0, len(devs))
		for _, d := range s.applyPending(devs) {
			_ = s.store.UpsertDeviceTelemetry(d)
			macs = append(macs, d.MAC)
		}
		_ = s.store.MarkOfflineExcept(macs)
		s.mu.Lock()
		s.lastBoard = board
		s.mu.Unlock()
	}

	var newDns []store.DnsQueryRecord
	aghOn := cfg.AdGuardURL != "" || (err == nil && board.AdGuardEnabled)
	s.mu.Lock()
	s.aghActive = aghOn
	s.mu.Unlock()
	if aghOn {
		newDns = s.pollAdGuard(tCtx, cfg, agh, &pt)
	} else {
		s.setError(&s.lastAghError, "AdGuard Home", nil)
	}

	if pt.Timestamp > 0 {
		_ = s.store.InsertSystemPoint(pt)
	}
	if s.hub == nil || s.hub.Viewers() == 0 {
		return
	}
	if len(newDns) > 0 {
		s.hub.BroadcastJSON("dns_batch", newDns)
	}
	if snap, err := s.BuildSnapshot(); err == nil {
		s.hub.BroadcastJSON("snapshot", snap)
	}
}

func (s *Service) setError(field *string, source string, err error) {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	s.mu.Lock()
	changed := *field != msg
	*field = msg
	s.mu.Unlock()
	if changed && err != nil {
		log.Printf("[collector] %s poll error: %v", source, err)
	}
}

// pollAdGuard pulls new querylog rows incrementally and keeps the block ratio up to date.
func (s *Service) pollAdGuard(ctx context.Context, cfg store.Settings, agh *adguard.Client, pt *store.SystemPoint) []store.DnsQueryRecord {
	now := time.Now()
	state := &s.dnsPoll
	if state.client != agh {
		*state = adguardPollState{client: agh}
	}
	lastQuery, since := state.lastQuery, state.cursor
	blockedPct, dnsQps := state.blockedPct, state.qps
	statsDue := now.Sub(state.lastStats) >= 20*time.Second
	if statsDue {
		if st, err := agh.GetStatus(ctx); err == nil && st.ProtectionEnabled != cfg.AdGuardProtection {
			cfg.AdGuardProtection = st.ProtectionEnabled
			_ = s.store.SaveSettings(cfg)
		}
	}

	var newDns []store.DnsQueryRecord
	if !now.Before(state.retryAt) && now.Sub(lastQuery) >= time.Duration(max(cfg.AdGuardPollSec, 2))*time.Second {
		allDevs, _ := s.store.ListDevicesWithDpi()
		ipMap := make(map[string]store.Device, len(allDevs))
		for _, d := range allDevs {
			if d.IP != "" {
				ipMap[d.IP] = ResolveDeviceIdentity(d, d.TopApps, nil) // DNS rows carry the name the list shows
			}
		}
		if since == 0 {
			since = now.Add(-15 * time.Minute).UnixMilli()
		}
		elapsed := now.Sub(lastQuery).Seconds()
		if lastQuery.IsZero() || elapsed < 1 {
			elapsed = float64(max(cfg.AdGuardPollSec, 4))
		}
		// Idle polls are further apart, so ask for enough rows to cover the gap at the recent query rate.
		limit := min(500, max(cfg.AdGuardQueryLimit, int(elapsed*dnsQps*2)+20))

		records, newest, err := agh.FetchRecentQueries(ctx, since, limit, ipMap)
		s.setError(&s.lastAghError, "AdGuard Home", err)
		if err == nil {
			if len(records) > 0 {
				_ = s.store.InsertDnsQueries(records)
				newDns = records
			}
			dnsQps = float64(len(records)) / elapsed
			state.cursor = max(state.cursor, newest)
			state.lastQuery, state.qps = now, dnsQps
			state.retryAt = time.Time{}
		} else {
			state.retryAt = now.Add(time.Duration(max(30, cfg.AdGuardPollSec)) * time.Second)
		}
	}

	// Prefer our own classification (counts rewrite-to-NODATA/NXDOMAIN/0.0.0.0 as blocked) once there are samples.
	if total, blk, err := s.store.DnsBlockCounts(now.Add(-24 * time.Hour).UnixMilli()); err == nil && total >= 50 {
		blockedPct = float64(blk) * 100 / float64(total)
	} else if statsDue {
		if stats, err := agh.GetStats(ctx); err == nil && stats.NumDNSQueries > 0 {
			blockedPct = float64(stats.NumBlockedFiltering) * 100 / float64(stats.NumDNSQueries)
		}
	}
	if statsDue {
		state.lastStats, state.blockedPct = now, blockedPct
	}
	pt.DnsBlockedPct, pt.DnsQps = blockedPct, dnsQps
	if pt.Timestamp == 0 {
		pt.Timestamp = store.NowMilli()
	}
	return newDns
}

// applyPending keeps just-applied controls visible until the router reports them (or controlSettle passes).
func (s *Service) applyPending(devs []store.Device) []store.Device {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for i := range devs {
		p, ok := s.pending[devs[i].MAC]
		if !ok {
			continue
		}
		if now.After(p.until) {
			delete(s.pending, devs[i].MAC)
			continue
		}
		if p.blocked != nil {
			devs[i].Blocked = *p.blocked
		}
		if p.downKbps != nil {
			devs[i].RateLimitDownKb, devs[i].RateLimitUpKb = *p.downKbps, *p.upKbps
		}
		if p.staticIP != nil {
			devs[i].StaticIP = *p.staticIP
		}
	}
	return devs
}

func (s *Service) setPending(mac string, update func(*pendingControl)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.pending[mac]
	p.until = time.Now().Add(controlSettle)
	update(&p)
	s.pending[mac] = p
}

// ResolveDeviceIdentity applies smart auto-identification ONLY as a fallback when user Nickname or CustomIcon is empty.
// If the user has customized Nickname or CustomIcon, those custom values are strictly preserved and never overwritten.
func ResolveDeviceIdentity(dev store.Device, apps []store.DeviceAppUsage, dnsLogs []store.DnsQueryRecord) store.Device {
	var appIDs []string
	for _, a := range apps {
		appIDs = append(appIDs, a.AppID)
	}
	var domains []string
	for _, q := range dnsLogs {
		if q.ClientMAC == dev.MAC || (dev.IP != "" && q.ClientIP == dev.IP) {
			domains = append(domains, q.Domain)
			if len(domains) >= 12 {
				break
			}
		}
	}

	autoName, autoIcon := dpi.AutoIdentify(dpi.AutoIdentifyInput{
		MAC:            dev.MAC,
		Hostname:       dev.Hostname,
		Vendor:         dev.Vendor,
		ConnectionType: dev.ConnectionType,
		AppIDs:         appIDs,
		RecentDomains:  domains,
	})
	dev.AutoName, dev.AutoIcon = autoName, autoIcon

	dev.DisplayNameVal = autoName
	if strings.TrimSpace(dev.Nickname) != "" {
		dev.DisplayNameVal = dev.Nickname
	}
	dev.DisplayIcon = autoIcon
	if strings.TrimSpace(dev.CustomIcon) != "" {
		dev.DisplayIcon = dev.CustomIcon
	}
	return dev
}

func (s *Service) BuildSnapshot() (store.DashboardSnapshot, error) {
	cfg, err := s.store.GetSettings()
	if err != nil {
		return store.DashboardSnapshot{}, err
	}
	history, _ := s.store.GetRecentMetrics(50)
	var latest store.SystemPoint
	if len(history) > 0 {
		latest = history[len(history)-1]
	}
	devices, err := s.store.ListDevicesWithDpi()
	if err != nil {
		return store.DashboardSnapshot{}, err
	}
	dpiSum, _ := s.store.GetDpiSummary("", cfg.AdGuardProtection)
	recentDns, _ := s.store.ListRecentDns("", 60)
	events, _ := s.store.ListEvents("", 40)
	for i := range devices {
		devices[i] = ResolveDeviceIdentity(devices[i], devices[i].TopApps, recentDns)
	}

	s.mu.RLock()
	board, aghActive := s.lastBoard, s.aghActive
	s.mu.RUnlock()
	for i := range devices {
		board.Network.Attach(&devices[i])
	}

	// Empty tables must serialize as [] (not null) so a fresh install renders cleanly.
	if history == nil {
		history = []store.SystemPoint{}
	}
	if devices == nil {
		devices = []store.Device{}
	}
	if recentDns == nil {
		recentDns = []store.DnsQueryRecord{}
	}
	if events == nil {
		events = []store.DeviceEvent{}
	}

	return store.DashboardSnapshot{
		GeneratedAt:    store.NowMilli(),
		Configured:     cfg.Configured(),
		AdGuardEnabled: cfg.Configured() && aghActive,
		LastError:      s.LastError(),
		Board:          board,
		LatestPoint:    latest,
		History:        history,
		Devices:        devices,
		DpiSummary:     dpiSum,
		RecentDns:      recentDns,
		Events:         events,
	}, nil
}

// AttachDeviceNetwork uses the same cached sample as the dashboard, including in the detail API.
func (s *Service) AttachDeviceNetwork(dev *store.Device) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.lastBoard.Network.Attach(dev)
}

// LastError joins the latest router and AdGuard Home poll errors (empty when both are healthy).
func (s *Service) LastError() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var parts []string
	if s.lastError != "" {
		parts = append(parts, "路由器: "+s.lastError)
	}
	if s.lastAghError != "" {
		parts = append(parts, "AdGuard Home: "+s.lastAghError)
	}
	return strings.Join(parts, "；")
}

var errNotConfigured = errors.New("尚未连接路由器")

// routerFor returns the router client and the device for a control request.
func (s *Service) routerFor(mac string) (*router.Client, store.Device, error) {
	cfg, _ := s.store.GetSettings()
	if !cfg.Configured() {
		return nil, store.Device{}, errNotConfigured
	}
	dev, ok := s.store.GetDevice(mac)
	if !ok {
		return nil, store.Device{}, fmt.Errorf("未找到设备 %s", mac)
	}
	rt, _ := s.clients(cfg)
	return rt, dev, nil
}

// --- GL-native controls ---

func (s *Service) SetDeviceBlock(ctx context.Context, mac string, blocked bool) (store.DeviceEvent, error) {
	rt, dev, err := s.routerFor(mac)
	if err != nil {
		return store.DeviceEvent{}, err
	}
	hint, err := rt.SetBlocked(ctx, dev.MAC, blocked)
	if err != nil {
		return store.DeviceEvent{}, err
	}
	_ = s.store.SetDeviceBlocked(dev.MAC, blocked)
	s.setPending(dev.MAC, func(p *pendingControl) { p.blocked = &blocked })

	ev := store.DeviceEvent{EventType: "block_off", Severity: "success", Summary: "已从 GL 访问控制黑名单移除，恢复联网"}
	if blocked {
		ev = store.DeviceEvent{EventType: "block_on", Severity: "danger", Summary: "已加入 GL 访问控制黑名单，禁止联网"}
	}
	return s.recordEvent(dev, ev, hint)
}

func (s *Service) SetDeviceRateLimit(ctx context.Context, mac string, downKbps, upKbps int) (store.DeviceEvent, error) {
	rt, dev, err := s.routerFor(mac)
	if err != nil {
		return store.DeviceEvent{}, err
	}
	hint, err := rt.SetRateLimit(ctx, dev.MAC, downKbps, upKbps)
	if err != nil {
		return store.DeviceEvent{}, err
	}
	_ = s.store.SetDeviceRateLimit(dev.MAC, downKbps, upKbps)
	s.setPending(dev.MAC, func(p *pendingControl) { p.downKbps, p.upKbps = &downKbps, &upKbps })

	ev := store.DeviceEvent{EventType: "ratelimit", Severity: "success", Summary: "已移除 GL 客户端限速"}
	if downKbps > 0 || upKbps > 0 {
		ev = store.DeviceEvent{EventType: "ratelimit", Severity: "warning",
			Summary: fmt.Sprintf("已设置 GL 客户端限速：下行 %s / 上行 %s", formatKbps(downKbps), formatKbps(upKbps))}
	}
	return s.recordEvent(dev, ev, hint)
}

func formatKbps(kbps int) string {
	if kbps <= 0 {
		return "不限"
	}
	return fmt.Sprintf("%.0f Mbps", float64(kbps)/1000)
}

func (s *Service) UpdateDeviceIdentity(ctx context.Context, mac string, patch store.IdentityPatch) (store.DeviceEvent, error) {
	dev, ok := s.store.GetDevice(mac)
	if !ok {
		return store.DeviceEvent{}, fmt.Errorf("未找到设备 %s", mac)
	}
	if patch.Nickname != nil {
		if err := s.store.SetDeviceNickname(dev.MAC, *patch.Nickname); err != nil {
			return store.DeviceEvent{}, err
		}
		dev.Nickname = strings.TrimSpace(*patch.Nickname)
	}
	if patch.CustomIcon != nil {
		if icon := strings.TrimSpace(*patch.CustomIcon); icon != "" && !dpi.IsHardwareIconKey(icon) {
			return store.DeviceEvent{}, fmt.Errorf("未知的设备图标: %s", icon)
		}
		if err := s.store.SetDeviceCustomIcon(dev.MAC, *patch.CustomIcon); err != nil {
			return store.DeviceEvent{}, err
		}
		dev.CustomIcon = strings.TrimSpace(*patch.CustomIcon)
	}
	effectiveName := ResolveDeviceIdentity(dev, nil, nil).DisplayName()

	// Name and icon live only in GL.iNet Lens; a reservation is written to the router first, then recorded.
	ev := store.DeviceEvent{EventType: "identity", Severity: "info", Summary: "已更新设备信息：" + effectiveName}
	hint := ""
	if patch.Nickname != nil && *patch.Nickname == "" && patch.CustomIcon != nil && *patch.CustomIcon == "" {
		ev.Summary = "已恢复自动设备识别：" + effectiveName
	}
	if patch.StaticIP != nil && strings.TrimSpace(*patch.StaticIP) != dev.StaticIP {
		rt, _, err := s.routerFor(mac)
		if err != nil {
			return store.DeviceEvent{}, err
		}
		next := strings.TrimSpace(*patch.StaticIP)
		if hint, err = rt.SetStaticBind(ctx, dev.MAC, next, effectiveName, dev.Hostname); err != nil {
			return store.DeviceEvent{}, err
		}
		_ = s.store.SetDeviceStaticIP(dev.MAC, next)
		s.setPending(dev.MAC, func(p *pendingControl) { p.staticIP = &next })
		ev.EventType = "static_ip"
		ev.Summary = fmt.Sprintf("已在 GL 中为 %s 保留 IP %s（下次重新连接时生效）", effectiveName, next)
		if next == "" {
			ev.Summary = fmt.Sprintf("已取消 %s 的 IP 保留", effectiveName)
		}
	}
	return s.recordEvent(store.Device{MAC: dev.MAC, Nickname: effectiveName}, ev, hint)
}

func (s *Service) recordEvent(dev store.Device, ev store.DeviceEvent, hint string) (store.DeviceEvent, error) {
	ev.Timestamp = store.NowMilli()
	ev.MAC = dev.MAC
	ev.DeviceName = dev.DisplayName()
	ev.CommandHint = hint
	saved, err := s.store.InsertEvent(ev)
	s.broadcastRefresh(&saved)
	return saved, err
}

func (s *Service) SetAdGuardProtection(ctx context.Context, enabled bool) error {
	cfg, err := s.store.GetSettings()
	if err != nil {
		return err
	}
	if !cfg.Configured() {
		return errNotConfigured
	}
	_, agh := s.clients(cfg)
	if err := agh.SetProtection(ctx, enabled); err != nil {
		return err
	}
	cfg.AdGuardProtection = enabled
	if err := s.store.SaveSettings(cfg); err != nil {
		return err
	}
	s.broadcastRefresh(nil)
	return nil
}

func (s *Service) broadcastRefresh(ev *store.DeviceEvent) {
	if s.hub == nil || s.hub.Viewers() == 0 {
		return
	}
	if ev != nil {
		s.hub.BroadcastJSON("event", ev)
	}
	if snap, err := s.BuildSnapshot(); err == nil {
		s.hub.BroadcastJSON("snapshot", snap)
	}
}

// ManagementRouter reuses the active router session for on-demand administration.
func (s *Service) ManagementRouter() (*router.Client, error) {
	cfg, err := s.store.GetSettings()
	if err != nil {
		return nil, err
	}
	if !cfg.Configured() {
		return nil, errNotConfigured
	}
	rt, _ := s.clients(cfg)
	return rt, nil
}

func (s *Service) AdGuardClient() (*adguard.Client, error) {
	cfg, err := s.store.GetSettings()
	if err != nil {
		return nil, err
	}
	if !cfg.Configured() {
		return nil, errNotConfigured
	}
	_, agh := s.clients(cfg)
	return agh, nil
}

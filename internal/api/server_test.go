package api_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/YukunChow/glinet-lens/internal/api"
	"github.com/YukunChow/glinet-lens/internal/collector"
	"github.com/YukunChow/glinet-lens/internal/glinet"
	"github.com/YukunChow/glinet-lens/internal/router"
	"github.com/YukunChow/glinet-lens/internal/store"
)

const testPassword = "correct horse #1"

// fakeGL emulates the parts of a GL.iNet router's /rpc API that GL.iNet Lens uses.
type fakeGL struct {
	management func(string, map[string]any) any
	mu         sync.Mutex
	sid        string
	logins     int
	netAccel   bool
	blacklist  map[string]bool
	limits     map[string][2]int // mac -> KB/s down, up
	binds      map[string]string
	calls      []string
}

func newFakeGL() *fakeGL {
	return &fakeGL{blacklist: map[string]bool{}, limits: map[string][2]int{}, binds: map[string]string{}}
}

func (g *fakeGL) expireSession() {
	g.mu.Lock()
	g.sid = ""
	g.mu.Unlock()
}

func (g *fakeGL) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	reply := func(result any) {
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}
	fail := func(code int, msg string) {
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "error": map[string]any{"code": code, "message": msg}})
	}
	const salt, nonce = "Sgy74de/UVjMkLix", "n0nce"

	g.mu.Lock()
	defer g.mu.Unlock()
	switch req.Method {
	case "challenge":
		reply(map[string]any{"salt": salt, "alg": 5, "nonce": nonce, "hash-method": "sha256"})
	case "login":
		var p struct{ Username, Hash string }
		_ = json.Unmarshal(req.Params, &p)
		cipher, _ := glinet.Crypt("5", testPassword, salt)
		sum := sha256.Sum256([]byte("root:" + cipher + ":" + nonce))
		if p.Username != "root" || p.Hash != hex.EncodeToString(sum[:]) {
			fail(-32000, "Access denied")
			return
		}
		g.logins++
		g.sid = fmt.Sprintf("SID%d", g.logins)
		reply(map[string]any{"username": "root", "sid": g.sid})
	case "call":
		var p []json.RawMessage
		_ = json.Unmarshal(req.Params, &p)
		var sid, module, method string
		_ = json.Unmarshal(p[0], &sid)
		_ = json.Unmarshal(p[1], &module)
		_ = json.Unmarshal(p[2], &method)
		if sid == "" || sid != g.sid {
			fail(-32000, "Access denied")
			return
		}
		var args map[string]any
		if len(p) > 3 {
			_ = json.Unmarshal(p[3], &args)
		}
		g.calls = append(g.calls, module+"."+method+" "+mustJSON(args))
		reply(g.handle(module+"."+method, args))
	default:
		fail(-32601, "Method not found")
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func (g *fakeGL) handle(fn string, args map[string]any) any {
	if g.management != nil {
		if v := g.management(fn, args); v != nil {
			return v
		}
	}
	switch fn {
	case "system.get_info":
		return map[string]any{"model": "be14000", "firmware_version": "4.9.4", "cpu_num": 4,
			"board_info":       map[string]any{"hostname": "GL-BE14000", "model": "GL.iNet GL-BE14000", "openwrt_version": "OpenWrt 21.02"},
			"software_feature": map[string]any{"adguard": true}}
	case "adguardhome.get_config":
		return map[string]any{"enabled": true, "dns_enabled": true}
	case "system.get_status":
		return map[string]any{
			"system": map[string]any{"lan_ip": "192.168.8.1", "uptime": 3600.5, "netnat_enabled": g.netAccel, "cpu": map[string]any{"temperature": 47}},
			"wifi":   []any{map[string]any{"ssid": "home", "passwd": "wifi-secret"}},
		}
	case "system.get_load":
		return map[string]any{"load_average": []float64{0.4, 0.3, 0.2}, "memory_total": 2000, "memory_free": 1000, "memory_buff_cache": 200}
	case "cable.get_status":
		return map[string]any{"protocol": "pppoe", "ipv4": map[string]any{"ip": "203.0.113.7/32", "gateway": "203.0.113.1"}}
	case "black_white_list.get_config":
		return map[string]any{"mode": "black"}
	case "vlan_subnet.get_static_bind_list":
		list := []any{}
		for mac, ip := range g.binds {
			list = append(list, map[string]any{"mac": mac, "ip": ip})
		}
		return map[string]any{"static_bind_list": list}
	case "clients.get_list":
		client := func(mac, ip, name, iface string, online bool, rx int) map[string]any {
			l := g.limits[mac]
			return map[string]any{"mac": mac, "ip": ip, "name": name, "iface": iface, "online": online,
				"blocked": g.blacklist[mac], "rx": rx, "tx": rx / 10, "limit_rx": l[0], "limit_tx": l[1],
				"total_rx": "123456789", "total_tx": 1234}
		}
		return map[string]any{"clients": []any{
			client("AA:BB:CC:00:00:20", "192.168.8.20", "iPhone", "mld", true, 125000),
			client("AA:BB:CC:00:00:30", "192.168.8.30", "NAS", "cable", true, 1000),
		}}
	case "black_white_list.set_single_mac":
		mac := fmt.Sprint(args["mac"])
		g.blacklist[mac] = args["operate"] == "add"
		return map[string]any{}
	case "qos.set_speed_limit_rule":
		g.limits[fmt.Sprint(args["mac"])] = [2]int{int(args["download"].(float64)), int(args["upload"].(float64))}
		return map[string]any{}
	case "qos.remove_speed_limit_rule":
		delete(g.limits, fmt.Sprint(args["mac"]))
		return map[string]any{}
	case "vlan_subnet.add_static_bind":
		g.binds[fmt.Sprint(args["mac"])] = fmt.Sprint(args["ip"])
		return map[string]any{}
	case "vlan_subnet.remove_static_bind":
		delete(g.binds, fmt.Sprint(args["mac"]))
		return map[string]any{}
	}
	return map[string]any{}
}

// fakeAdGuard serves AdGuard Home's API behind the GL session cookie, like GL.iNet firmware does.
func fakeAdGuard(gl *fakeGL) *httptest.Server {
	mux := http.NewServeMux()
	authed := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(glinet.CookieName)
			gl.mu.Lock()
			ok := err == nil && c.Value != "" && c.Value == gl.sid
			gl.mu.Unlock()
			if !ok {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("GET /control/status", authed(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"version":"v0.107.73","running":true,"protection_enabled":true}`))
	}))
	mux.HandleFunc("GET /control/stats", authed(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"num_dns_queries":2,"num_blocked_filtering":0}`))
	}))
	mux.HandleFunc("GET /control/querylog", authed(func(w http.ResponseWriter, r *http.Request) {
		now := time.Now().UTC().Format(time.RFC3339Nano)
		fmt.Fprintf(w, `{"data":[
			{"time":%q,"client":"192.168.8.20","elapsedMs":"0.09","reason":"RewriteRule","status":"NOERROR",
			 "rules":[{"filter_list_id":7,"text":"||adcolony.com^$dnsrewrite=NOERROR;;"}],
			 "question":{"name":"wd.adcolony.com","type":"HTTPS"},"answer":[]},
			{"time":%q,"client":"192.168.8.20","elapsedMs":"12.5","reason":"NotFilteredNotFound","status":"NOERROR",
			 "question":{"name":"github.com","type":"A"},"answer":[{"type":"A","value":"140.82.114.4"}]}
		]}`, now, now)
	}))
	return httptest.NewServer(mux)
}

type harness struct {
	t   *testing.T
	url string
	gl  *fakeGL
	col *collector.Service
}

func (h *harness) do(method, path string, body any) (int, map[string]any) {
	h.t.Helper()
	var rd *bytes.Reader
	if body != nil {
		rd = bytes.NewReader([]byte(mustJSON(body)))
	} else {
		rd = bytes.NewReader(nil)
	}
	req, _ := http.NewRequest(method, h.url+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		h.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func (h *harness) snapshot() store.DashboardSnapshot {
	h.t.Helper()
	resp, err := http.Get(h.url + "/api/snapshot")
	if err != nil {
		h.t.Fatalf("snapshot: %v", err)
	}
	defer resp.Body.Close()
	var snap store.DashboardSnapshot
	_ = json.NewDecoder(resp.Body).Decode(&snap)
	return snap
}

func (h *harness) device(mac string) store.Device {
	for _, d := range h.snapshot().Devices {
		if d.MAC == mac {
			return d
		}
	}
	h.t.Fatalf("device %s missing", mac)
	return store.Device{}
}

func (h *harness) lastCall(prefix string) string {
	h.gl.mu.Lock()
	defer h.gl.mu.Unlock()
	for i := len(h.gl.calls) - 1; i >= 0; i-- {
		if strings.HasPrefix(h.gl.calls[i], prefix) {
			return h.gl.calls[i]
		}
	}
	return ""
}

func TestLensAgainstFakeGLiNet(t *testing.T) {
	st, err := store.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	hub := api.NewHub()
	col := collector.NewService(st, hub)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := col.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	ts := httptest.NewServer(api.NewServer(st, col, hub, nil).Handler())
	defer ts.Close()

	gl := newFakeGL()
	glSrv := httptest.NewServer(gl)
	defer glSrv.Close()
	agh := fakeAdGuard(gl)
	defer agh.Close()
	h := &harness{t: t, url: ts.URL, gl: gl, col: col}

	// 1. First run: nothing configured, nothing collected.
	if snap := h.snapshot(); snap.Configured || len(snap.Devices) != 0 {
		t.Fatalf("fresh install should be unconfigured and empty, got configured=%v devices=%d", snap.Configured, len(snap.Devices))
	}
	if code, _ := h.do(http.MethodPost, "/api/devices/AA:BB:CC:00:00:20/block", map[string]any{"blocked": true}); code == http.StatusOK {
		t.Fatalf("controls must fail before a router is configured")
	}

	// 2. Wrong password is reported clearly by the connection test.
	_, res := h.do(http.MethodPost, "/api/settings/test", map[string]any{"routerUrl": glSrv.URL, "routerPassword": "nope"})
	if res["routerOk"] == true || !strings.Contains(fmt.Sprint(res["routerError"]), "密码") {
		t.Fatalf("bad password should fail with a password message, got %v", res)
	}

	// 3. Configure: one router password covers the router API and its AdGuard Home.
	settings := map[string]any{"routerUrl": glSrv.URL, "routerPassword": testPassword, "adguardUrl": agh.URL, "adguardProtection": true}
	if _, res := h.do(http.MethodPost, "/api/settings/test", settings); res["routerOk"] != true || res["adguardOk"] != true {
		t.Fatalf("connection test should pass, got %v", res)
	}
	if code, _ := h.do(http.MethodPut, "/api/settings", settings); code != http.StatusOK {
		t.Fatalf("save settings: %d", code)
	}
	snap := h.snapshot()
	if !snap.Configured || !snap.AdGuardEnabled || snap.LastError != "" {
		t.Fatalf("expected a healthy configured snapshot, got configured=%v adguard=%v err=%q", snap.Configured, snap.AdGuardEnabled, snap.LastError)
	}
	if snap.Board.Model != "GL.iNet GL-BE14000" || snap.Board.FirmwareVersion != "4.9.4" || snap.Board.WanIP != "203.0.113.7" || snap.LatestPoint.TempCelsius != 47 {
		t.Fatalf("board facts not read from GL: %+v / temp %v", snap.Board, snap.LatestPoint.TempCelsius)
	}
	if len(snap.Devices) != 2 || snap.LatestPoint.WanRxBps != (125000+1000)*8 {
		t.Fatalf("expected 2 clients and summed client throughput, got %d devices, wanRx %d", len(snap.Devices), snap.LatestPoint.WanRxBps)
	}
	if d := h.device("AA:BB:CC:00:00:20"); d.ConnectionType != "wifi_mlo" || d.TotalRxBytes != 123456789 {
		t.Fatalf("client fields not mapped: %+v", d)
	}
	if snap.DpiSummary.BlockedQueries != 1 || snap.DpiSummary.TotalQueries != 2 {
		t.Fatalf("$dnsrewrite block should count: %d of %d", snap.DpiSummary.BlockedQueries, snap.DpiSummary.TotalQueries)
	}

	// 4. The password never goes back to the browser, and saving without it keeps it.
	_, view := h.do(http.MethodGet, "/api/settings", nil)
	if view["routerPassword"] != "" || view["hasPassword"] != true {
		t.Fatalf("settings must not expose the password: %v", view)
	}
	settings["routerPassword"] = ""
	h.do(http.MethodPut, "/api/settings", settings)
	if snap := h.snapshot(); snap.LastError != "" {
		t.Fatalf("empty password on save should keep the stored one, got error %q", snap.LastError)
	}

	// 5. Block through GL's access-control list.
	if code, body := h.do(http.MethodPost, "/api/devices/AA:BB:CC:00:00:20/block", map[string]any{"blocked": true}); code != http.StatusOK {
		t.Fatalf("block: %d %v", code, body)
	}
	if call := h.lastCall("black_white_list.set_single_mac"); !strings.Contains(call, `"operate":"add"`) || !strings.Contains(call, `"mode":"black"`) {
		t.Fatalf("unexpected block call: %s", call)
	}
	col.RefreshNow(ctx)
	if !h.device("AA:BB:CC:00:00:20").Blocked {
		t.Fatalf("device should read back as blocked from GL")
	}
	h.do(http.MethodPost, "/api/devices/AA:BB:CC:00:00:20/block", map[string]any{"blocked": false})
	if call := h.lastCall("black_white_list.set_single_mac"); !strings.Contains(call, `"operate":"del"`) {
		t.Fatalf("unblock should remove from the black list: %s", call)
	}

	// 6. Rate limit through GL QoS (kbit/s in, KB/s to GL).
	if code, body := h.do(http.MethodPost, "/api/devices/AA:BB:CC:00:00:30/ratelimit", map[string]any{"downKbps": 10000, "upKbps": 5000}); code != http.StatusOK {
		t.Fatalf("ratelimit: %d %v", code, body)
	}
	if call := h.lastCall("qos.set_speed_limit_rule"); !strings.Contains(call, `"download":1250`) || !strings.Contains(call, `"upload":625`) {
		t.Fatalf("unexpected limit call: %s", call)
	}
	col.RefreshNow(ctx)
	if d := h.device("AA:BB:CC:00:00:30"); d.RateLimitDownKb != 10000 || d.RateLimitUpKb != 5000 {
		t.Fatalf("limit should read back from GL, got %d/%d", d.RateLimitDownKb, d.RateLimitUpKb)
	}
	h.do(http.MethodPost, "/api/devices/AA:BB:CC:00:00:30/ratelimit", map[string]any{"downKbps": 0, "upKbps": 0})
	if h.lastCall("qos.remove_speed_limit_rule") == "" {
		t.Fatalf("0/0 should remove the GL limit rule")
	}

	// 7. Static IP reservation through GL.
	if code, body := h.do(http.MethodPost, "/api/devices/AA:BB:CC:00:00:30/identity", map[string]any{"staticIp": "192.168.8.50"}); code != http.StatusOK {
		t.Fatalf("static bind: %d %v", code, body)
	}
	if call := h.lastCall("vlan_subnet.add_static_bind"); !strings.Contains(call, `"ip":"192.168.8.50"`) {
		t.Fatalf("unexpected bind call: %s", call)
	}
	col.RefreshNow(ctx)
	if d := h.device("AA:BB:CC:00:00:30"); d.StaticIP != "192.168.8.50" {
		t.Fatalf("reservation should read back from GL, got %q", d.StaticIP)
	}

	// 8. An expired router session is renewed transparently (router API and AdGuard Home alike).
	gl.mu.Lock()
	before := gl.logins
	gl.mu.Unlock()
	gl.expireSession()
	col.RefreshNow(ctx)
	gl.mu.Lock()
	after := gl.logins
	gl.mu.Unlock()
	if snap := h.snapshot(); snap.LastError != "" || after != before+1 {
		t.Fatalf("expected one silent re-login, logins %d -> %d, error %q", before, after, snap.LastError)
	}

	// 9. With GL network acceleration on, rate limits are refused up front (GL says they would not apply).
	gl.mu.Lock()
	gl.netAccel = true
	gl.mu.Unlock()
	if code, _ := h.do(http.MethodPost, "/api/devices/AA:BB:CC:00:00:30/ratelimit", map[string]any{"downKbps": 10000}); code != http.StatusConflict {
		t.Fatalf("rate limit with network acceleration should be 409, got %d", code)
	}

	// 10. Cross-site form posts (non-JSON) are rejected.
	resp, err := http.Post(ts.URL+"/api/devices/AA:BB:CC:00:00:20/block", "text/plain", strings.NewReader(`{"blocked":true}`))
	if err != nil || resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("text/plain writes must be rejected, got %v %v", resp, err)
	}
	_ = resp.Body.Close()
}

func TestCollectorReusesLuCIBatchForExistingMetrics(t *testing.T) {
	gl := newFakeGL()
	mux := http.NewServeMux()
	mux.Handle("/rpc", gl)
	batches := 0
	mux.HandleFunc("/cgi-bin/luci/admin/ubus", func(w http.ResponseWriter, r *http.Request) {
		var raw json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Error(err)
			return
		}
		type call struct {
			ID     int
			Params []json.RawMessage
		}
		enc := json.NewEncoder(w)
		if raw[0] == '{' {
			var c call
			json.Unmarshal(raw, &c)
			body := map[string]any{"access": true}
			if string(c.Params[2]) == `"login"` {
				body = map[string]any{"ubus_rpc_session": "test-sid"}
			}
			enc.Encode(map[string]any{"id": c.ID, "result": []any{0, body}})
			return
		}
		var calls []call
		json.Unmarshal(raw, &calls)
		batches++
		var replies []any
		for _, c := range calls {
			var body any
			switch string(c.Params[2]) {
			case `"info"`:
				body = map[string]any{"uptime": 1234, "memory": map[string]int{"total": 1000, "free": 250}, "load": []int{65536, 0, 0}}
			case `"dump"`:
				body = map[string]any{"interface": []any{map[string]any{"interface": "wan", "l3_device": "eth0", "up": true, "proto": "dhcp", "ipv4-address": []any{map[string]string{"address": "192.0.2.42"}}, "route": []any{map[string]any{"target": "0.0.0.0", "mask": 0}}}}}
			case `"getNetworkDevices"`:
				body = map[string]any{"eth0": map[string]any{"up": true, "devtype": "ethernet", "stats": map[string]int{"rx_bytes": 900, "tx_bytes": 300}}}
			default:
				replies = append(replies, map[string]any{"id": c.ID, "result": []int{6}})
				continue
			}
			replies = append(replies, map[string]any{"id": c.ID, "result": []any{0, body}})
		}
		enc.Encode(replies)
	})
	ts := httptest.NewServer(mux)
	defer ts.Close()
	rt := router.NewWithLuCI(glinet.NewSession(ts.URL, testPassword), testPassword)
	for range 2 {
		board, pt, devs, err := rt.Collect(context.Background(), false)
		if err != nil || board.Network == nil || board.Network.CounterDevice != "eth0" || board.WanIP != "192.0.2.42" || pt.MemoryUsedPct != 75 || pt.CPULoad != 25 || len(devs) != 2 || pt.WAN != nil {
			t.Fatalf("unexpected source or first rate: board=%+v pt=%+v err=%v", board, pt, err)
		}
	}
	if rt.LogBootTime(context.Background()).IsZero() {
		t.Fatal("no recent uptime")
	}
	gl.mu.Lock()
	defer gl.mu.Unlock()
	joined := strings.Join(gl.calls, "\n")
	if batches != 1 || strings.Contains(joined, "system.get_load") || strings.Contains(joined, "cable.get_status") || strings.Count(joined, "system.get_status") != 1 || strings.Count(joined, "clients.get_list") != 2 {
		t.Fatal("duplicate reads or skipped GL inventory", batches, joined)
	}
}

func TestHardwarePollingBudget(t *testing.T) {
	for _, tc := range []struct {
		name      string
		hasFan    bool
		speed     any
		wantRPM   int64 // -1 means unavailable
		wantCalls int
	}{
		{"running", true, 1725, 1725, 1},
		{"stopped", true, "0", 0, 1},
		{"no sensor value", true, nil, -1, 1},
		{"no fan", false, nil, -1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gl := newFakeGL()
			fanCalls, aclCalls := 0, 0
			gl.management = func(method string, _ map[string]any) any {
				switch method {
				case "system.get_info":
					return map[string]any{"hardware_feature": map[string]bool{"fan": tc.hasFan}}
				case "system.get_status":
					return map[string]any{"system": map[string]any{"flash_total": "4096", "flash_free": 0}}
				case "black_white_list.get_config":
					aclCalls++
				case "fan.get_status":
					fanCalls++
					return map[string]any{"speed": tc.speed}
				}
				return nil
			}
			srv := httptest.NewServer(gl)
			defer srv.Close()
			c := router.New(glinet.NewSession(srv.URL, testPassword))
			for _, visible := range []bool{false, true, true, false, true} {
				before := fanCalls
				b, _, _, err := c.Collect(context.Background(), visible)
				if err != nil {
					t.Fatal(err)
				}
				if b.Storage == nil || b.Storage.FreeBytes != 0 || b.Storage.TotalBytes != 4096 {
					t.Fatalf("storage: %+v", b.Storage)
				}
				if !visible || tc.wantRPM < 0 {
					if b.FanRPM != nil {
						t.Fatalf("unexpected RPM %d", *b.FanRPM)
					}
				} else if b.FanRPM == nil || *b.FanRPM != tc.wantRPM {
					t.Fatalf("fan RPM: %v", b.FanRPM)
				}
				if !visible && fanCalls != before {
					t.Fatal("idle fan polling")
				}
			}
			if fanCalls != tc.wantCalls || aclCalls != 1 {
				t.Fatalf("fan requests = %d, ACL requests = %d", fanCalls, aclCalls)
			}
		})
	}
}

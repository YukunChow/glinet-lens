package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/YukunChow/glinet-lens/internal/store"
)

func TestWANCounterSourceAndDiscontinuities(t *testing.T) {
	now := time.Now()
	rx, tx := float64(1<<33), float64(123456)
	devices := map[string]netDevice{
		"eth2":      {Type: "ethernet", Up: true, Stats: store.InterfaceCounters{RxBytes: &rx, TxBytes: &tx}},
		"pppoe-wan": {Up: true, Stats: store.InterfaceCounters{RxBytes: &tx, TxBytes: &tx}},
	}
	view := store.NetworkDiagnostics{Uplinks: []store.Uplink{{Device: "pppoe-wan", Proto: "pppoe", LowerDevice: "eth2"}}}
	d := diagnosticsCache{netAt: now, boot: now.Add(-time.Hour)}
	d.sampleWAN(&view, devices, "router")
	if d.rate != nil || view.CounterDevice != "eth2" {
		t.Fatalf("first baseline: %+v", d.rate)
	}
	d.netAt = now.Add(2 * time.Second)
	rx += 500000
	d.sampleWAN(&view, devices, "router")
	if d.rate == nil || d.rate.RxBps != 2000000 || d.rate.TxBps != 0 {
		t.Fatalf("64-bit counter delta: %+v", d.rate)
	}
	d.netAt = d.netAt.Add(time.Second)
	rx = 10
	d.sampleWAN(&view, devices, "router")
	if d.rate != nil {
		t.Fatal("counter reset emitted a rate")
	}
	view.Uplinks[0].LowerDevice = ""
	d.netAt = d.netAt.Add(time.Second)
	d.sampleWAN(&view, devices, "router")
	if d.rate != nil || view.CounterDevice != "pppoe-wan" {
		t.Fatal("interface switch joined two baselines")
	}
	d.netAt = d.netAt.Add(time.Second)
	d.boot = d.boot.Add(time.Hour)
	d.sampleWAN(&view, devices, "router")
	if d.rate != nil {
		t.Fatal("reboot joined two baselines")
	}
}

func TestUplinkSelectionAndDHCPIdentity(t *testing.T) {
	var routes []routeInfo
	err := json.Unmarshal([]byte(`[
	{"interface":"lan","up":true,"l3_device":"br-lan","device":"eth2.2"},
	{"interface":"secondwan","up":true,"l3_device":"eth1","metric":30,"route":[{"target":"0.0.0.0","mask":0}]},
	{"interface":"wan","up":true,"device":"eth2","l3_device":"pppoe-wan","metric":10,"route":[{"target":"0.0.0.0","mask":0}]}
	]`), &routes)
	if err != nil {
		t.Fatal(err)
	}
	links := uplinks(routes)
	if len(links) != 2 || links[0].Name != "wan" || links[0].LowerDevice != "" {
		t.Fatalf("shared trunk: %+v", links)
	}
	const mac = "02:11:22:33:44:55"
	var leases leaseReply
	if err := json.Unmarshal([]byte(`{"dhcp_leases":[{"macaddr":"02:11:22:33:44:55","ipaddr":"192.0.2.8","expires":false}],"dhcp6_leases":[{"macaddr":"02:11:22:33:44:55","ip6addrs":["2001:db8::8/128"],"expires":3600}]}`), &leases); err != nil {
		t.Fatal(err)
	}
	view := store.NetworkDiagnostics{Stations: map[string][]store.WiFiLink{mac: {{Device: "ra0", Signal: -54}}}}
	leases.apply(&view, true, time.Now())
	dev := store.Device{MAC: mac, IP: "192.0.2.8", Online: true, ConnectionType: "wifi_2g"}
	view.Attach(&dev)
	if dev.Lease == nil || dev.Lease.ExpiresAt != 0 || len(dev.Leases6) != 1 || len(dev.WiFiLinks) != 1 {
		t.Fatalf("missing device readings: %+v", dev)
	}
	wired := store.Device{MAC: mac, IP: "192.0.2.9", Online: true, ConnectionType: "wired"}
	view.Attach(&wired)
	if wired.Lease != nil || len(wired.WiFiLinks) != 0 {
		t.Fatal("mismatched lease or wireless link attached")
	}
}

func TestLuCIBatchRenewsAndMatchesByID(t *testing.T) {
	logins, attempts := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var raw json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Error(err)
			return
		}
		enc := json.NewEncoder(w)
		if raw[0] == '{' {
			var req ubusRequest
			if err := json.Unmarshal(raw, &req); err != nil {
				t.Error(err)
				return
			}
			switch req.Params[2] {
			case "access":
				enc.Encode(map[string]any{"id": 1, "result": []any{0, map[string]bool{"access": true}}})
			case "login":
				logins++
				enc.Encode(map[string]any{"id": 1, "result": []any{0, map[string]any{"ubus_rpc_session": "fresh", "acls": map[string]any{"ubus": map[string][]string{"system": {"info"}, "network.interface": {"dump"}}}}}})
			default:
				t.Error("unexpected method")
			}
			return
		}
		attempts++
		var requests []ubusRequest
		if err := json.Unmarshal(raw, &requests); err != nil || len(requests) != 2 {
			t.Error("ACL filtering", err)
			return
		}
		if attempts == 1 {
			enc.Encode([]any{map[string]any{"id": 1, "error": map[string]int{"code": -32002}}, map[string]any{"id": 3, "result": []int{6}}})
		} else {
			enc.Encode([]any{map[string]any{"id": 3, "result": []any{0, map[string]string{"name": "wan"}}}, map[string]any{"id": 1, "result": []any{0, map[string]int{"uptime": 99}}}})
		}
	}))
	defer srv.Close()
	u := luciClient{endpoint: srv.URL, password: "test", http: srv.Client()}
	var system struct{ Uptime int }
	var link struct{ Name string }
	var ignored struct{}
	calls := []*ubusCall{{obj: "system", method: "info", out: &system}, {obj: "iwinfo", method: "info", out: &ignored}, {obj: "network.interface", method: "dump", out: &link}}
	if err := u.batch(context.Background(), calls); err != nil {
		t.Fatal(err)
	}
	if system.Uptime != 99 || link.Name != "wan" || calls[1].ok || logins != 2 || attempts != 2 {
		t.Fatal("wrong batch mapping or session renewal")
	}
}

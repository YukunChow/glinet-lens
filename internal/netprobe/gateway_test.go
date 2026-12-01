package netprobe

import "testing"

func TestTargetsRouterSource(t *testing.T) {
	if got := Targets("http://10.0.0.1", "http://10.0.0.2:3000")[0]; got.ID != "router" || got.Host != "10.0.0.1:80" {
		t.Fatalf("OpenWrt URL should win, got %+v", got)
	}
	if got := Targets("", "https://10.0.0.2:3000")[0]; got.Host != "10.0.0.2:3000" {
		t.Fatalf("AdGuard URL should be used when OpenWrt is empty, got %+v", got)
	}
	gw := DefaultGateway()
	t.Logf("default gateway on this host: %q", gw)
	first := Targets("", "")[0]
	if gw == "" && first.ID == "router" {
		t.Fatalf("router row should be omitted without any address, got %+v", first)
	}
	if gw != "" && first.Host != gw+":80" {
		t.Fatalf("expected gateway fallback %s:80, got %+v", gw, first)
	}
}

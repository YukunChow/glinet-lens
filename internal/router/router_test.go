package router

import (
	"encoding/json"
	"testing"
)

func TestConnectionType(t *testing.T) {
	for in, want := range map[string]string{"cable": "wired", "2.4G": "wifi_2g", "5G": "wifi_5g", "6G": "wifi_6g", "mld": "wifi_mlo", "": "wired"} {
		if got := connectionType(in); got != want {
			t.Errorf("connectionType(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFlexDecoding(t *testing.T) {
	var c glClient
	raw := `{"mac":"aa:bb:cc:00:00:01","online":1,"blocked":"true","rx":181392,"total_rx":"14938265","limit_rx":null}`
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		t.Fatal(err)
	}
	if !c.Online || !c.Blocked || c.Rx != 181392 || c.TotalRx != 14938265 || c.LimitRx != 0 {
		t.Fatalf("decoded %+v", c)
	}
}

func TestCapabilities(t *testing.T) {
	c := &Client{}
	if ok, note := c.blockCapability(); ok || note == "" {
		t.Fatalf("access control off must disable blocking with a reason")
	}
	c.cache.accessMode = "black"
	if ok, _ := c.blockCapability(); !ok {
		t.Fatalf("black list mode should allow blocking")
	}
	if ok, note := rateLimitCapability(true); ok || note == "" {
		t.Fatalf("network acceleration must disable rate limits with a reason")
	}
}

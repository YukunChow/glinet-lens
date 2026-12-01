package dpi

import "testing"

func TestAutoIdentifyHostnames(t *testing.T) {
	cases := map[string]string{
		"Mac":             "macbook",
		"Caspians-Mac":    "macbook",
		"MacBook-Pro":     "macbook",
		"JMGO-N1":         "projector",
		"AppleTV":         "tv_box",
		"HomePod-mini":    "speaker",
		"Office-HomePod":  "speaker",
		"Aqara-Hub":       "iot_hub",
		"MiBox-4":         "tv_box",
		"NUC12-WSHi7":     "mini_pc",
		"Beelink-SER7":    "mini_pc",
		"LGwebOSTV":       "tv",
		"iPhone":          "iphone",
		"DESKTOP-2FTCVM0": "pc",
	}
	for host, want := range cases {
		if _, icon := AutoIdentify(AutoIdentifyInput{Hostname: host}); icon != want {
			t.Errorf("AutoIdentify(%q) icon = %q, want %q", host, icon, want)
		}
	}
}

func TestAutoIdentifyUnnamedDevices(t *testing.T) {
	name, icon := AutoIdentify(AutoIdentifyInput{MAC: "DE:0D:4C:CD:F9:4D", ConnectionType: "wifi_mlo"})
	if name != "无线设备 F9:4D" || icon != "android" {
		t.Fatalf("unnamed Wi-Fi device = %q/%q", name, icon)
	}
	if name, _ := AutoIdentify(AutoIdentifyInput{MAC: "00:0C:29:1E:D0:F0", ConnectionType: "wired"}); name != "有线设备 D0:F0" {
		t.Fatalf("unnamed wired device = %q", name)
	}
}

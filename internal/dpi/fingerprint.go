package dpi

import (
	"strings"
)

// AutoIdentifyInput provides passive network & DNS signals to infer default Name & Icon ONLY when uncustomized.
type AutoIdentifyInput struct {
	MAC            string
	Hostname       string
	Vendor         string
	ConnectionType string
	AppIDs         []string
	RecentDomains  []string
}

// AutoIdentify infers a clean default display name and hardware icon key for a device that has NOT been customized.
// Valid icon keys: see HardwareIconKeys.
func AutoIdentify(in AutoIdentifyInput) (autoName string, autoIcon string) {
	host := strings.TrimSpace(in.Hostname)
	hostLower := strings.ToLower(host)
	vendorLower := strings.ToLower(strings.TrimSpace(in.Vendor))

	hasApp := func(id string) bool {
		for _, a := range in.AppIDs {
			if a == id {
				return true
			}
		}
		return false
	}
	hasDomainSub := func(subs ...string) bool {
		for _, dom := range in.RecentDomains {
			dl := strings.ToLower(dom)
			for _, sub := range subs {
				if strings.Contains(dl, sub) {
					return true
				}
			}
		}
		return false
	}

	// 1. Match explicit DHCP hostname patterns first (most specific model hints)
	switch {
	case hostHas(hostLower, "homepod", "home-pod"):
		return prettifyHostname(host, "HomePod"), "speaker"
	case strings.Contains(hostLower, "macbook") || strings.Contains(hostLower, "mbp") || strings.Contains(hostLower, "mba") ||
		hostLower == "mac" || strings.HasPrefix(hostLower, "mac-") || strings.HasSuffix(hostLower, "-mac") || strings.Contains(hostLower, "s-mac"):
		return prettifyHostname(host, "MacBook Pro"), "macbook"
	case strings.Contains(hostLower, "mac-studio") || strings.Contains(hostLower, "mac-mini") || strings.Contains(hostLower, "imac"):
		return prettifyHostname(host, "Mac Studio"), "mac_desktop"
	case strings.Contains(hostLower, "iphone"):
		return prettifyHostname(host, "iPhone"), "iphone"
	case strings.Contains(hostLower, "ipad"):
		return prettifyHostname(host, "iPad Pro"), "ipad"
	case strings.Contains(hostLower, "ps5") || strings.Contains(hostLower, "playstation"):
		return prettifyHostname(host, "PlayStation 5"), "ps5"
	case strings.Contains(hostLower, "switch") || strings.Contains(hostLower, "nintendo"):
		return prettifyHostname(host, "Nintendo Switch"), "switch"
	// Streaming boxes and projectors before TVs: "AppleTV" / "MiBox-TV" would otherwise match "tv".
	case hostHas(hostLower, "appletv", "apple-tv", "mibox", "mi-box", "tvbox", "tv-box", "shield", "chromecast", "firetv", "fire-tv", "roku"):
		return prettifyHostname(host, "电视盒子"), "tv_box"
	case hostHas(hostLower, "jmgo", "xgimi", "dangbei", "formovie", "fengmi", "nebula", "projector", "坚果", "极米", "当贝"):
		return prettifyHostname(host, "投影仪"), "projector"
	case strings.Contains(hostLower, "bravia") || strings.Contains(hostLower, "tv") || strings.Contains(hostLower, "lg-webos"):
		return prettifyHostname(host, "智能电视"), "tv"
	case strings.Contains(hostLower, "synology") || strings.Contains(hostLower, "ds9") || strings.Contains(hostLower, "nas"):
		return prettifyHostname(host, "Synology NAS"), "nas"
	case strings.Contains(hostLower, "roborock") || strings.Contains(hostLower, "vacuum") || strings.Contains(hostLower, "dreame"):
		return prettifyHostname(host, "扫拖机器人"), "vacuum"
	case strings.Contains(hostLower, "aqara") || strings.Contains(hostLower, "mijia") || strings.Contains(hostLower, "hub"):
		return prettifyHostname(host, "智能家居中枢"), "iot_hub"
	case hostHas(hostLower, "nuc", "minipc", "mini-pc", "beelink", "minisforum", "gmktec", "trigkey", "零刻", "铭凡"):
		return prettifyHostname(host, "Mini 主机"), "mini_pc"
	case strings.Contains(hostLower, "rog") || strings.Contains(hostLower, "workstation") || strings.Contains(hostLower, "desktop") || strings.Contains(hostLower, "win"):
		return prettifyHostname(host, "Windows 主机"), "pc"
	case strings.Contains(hostLower, "galaxy") || strings.Contains(hostLower, "pixel") || strings.Contains(hostLower, "xiaomi") || strings.Contains(hostLower, "android"):
		return prettifyHostname(host, "Android 手机"), "android"
	}

	// 2. Match DNS exclusive ecosystem probes + OUI Vendor (handles Private Randomized MACs with empty hostnames!)
	switch {
	case hasDomainSub("playstation.net", "sonyentertainmentnetwork.com") || hasApp("playstation") || strings.Contains(vendorLower, "sony interactive"):
		return fallbackName(host, "PlayStation 5"), "ps5"
	case hasDomainSub("synology.com", "quickconnect.to") || hasApp("synology") || strings.Contains(vendorLower, "synology"):
		return fallbackName(host, "Synology NAS"), "nas"
	case strings.Contains(vendorLower, "roborock"):
		return fallbackName(host, "石头扫拖机器人"), "vacuum"
	case hasDomainSub("io.mi.com", "aqara.com") || strings.Contains(vendorLower, "xiaomi"):
		if in.ConnectionType == "wifi_2g" {
			return fallbackName(host, "米家智能设备"), "iot_hub"
		}
		return fallbackName(host, "小米手机"), "android"
	case hasDomainSub("windowsupdate.com", "msftconnecttest.com") || hasApp("microsoft") || strings.Contains(vendorLower, "asrock") || strings.Contains(vendorLower, "intel"):
		return fallbackName(host, "Windows 主机"), "pc"
	case strings.Contains(vendorLower, "sony"):
		return fallbackName(host, "Sony 电视"), "tv"
	case strings.Contains(vendorLower, "apple") || hasDomainSub("icloud.com", "apple-dns.net") || hasApp("apple"):
		return fallbackName(host, "iPhone"), "iphone"
	case strings.Contains(vendorLower, "samsung"):
		return fallbackName(host, "Galaxy 手机"), "android"
	}

	// Nothing identifies it: a generic label plus the MAC tail keeps unnamed devices distinguishable.
	tail := macTail(in.MAC)
	switch {
	case in.ConnectionType == "wired":
		return fallbackName(host, "有线设备 "+tail), "pc"
	case in.ConnectionType == "wifi_2g":
		return fallbackName(host, "智能家居设备 "+tail), "iot_hub"
	case host != "":
		return prettifyHostname(host, host), "android"
	}
	return "无线设备 " + tail, "android"
}

// macTail returns the last two octets ("F9:4D") as a short, stable suffix.
func macTail(mac string) string {
	m := strings.ToUpper(strings.TrimSpace(mac))
	if len(m) >= 5 {
		return m[len(m)-5:]
	}
	return m
}

func prettifyHostname(rawHost, fallback string) string {
	h := strings.TrimSpace(rawHost)
	if h == "" || h == "*" {
		return fallback
	}
	// Replace hyphens with spaces for cleaner display when uncustomized
	cleaned := strings.ReplaceAll(h, "-", " ")
	cleaned = strings.ReplaceAll(cleaned, "_", " ")
	return cleaned
}

func fallbackName(rawHost, fallback string) string {
	if rawHost != "" && rawHost != "*" {
		return prettifyHostname(rawHost, fallback)
	}
	return fallback
}

// IsRandomizedMAC reports whether the MAC has the locally-administered bit set (iOS/Android/Windows private Wi-Fi address).
func IsRandomizedMAC(mac string) bool {
	clean := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(mac), "-", ":"), ".", ":")
	if len(clean) < 2 {
		return false
	}
	var b byte
	for _, c := range []byte(strings.ToLower(clean[:2])) {
		b <<= 4
		switch {
		case c >= '0' && c <= '9':
			b |= c - '0'
		case c >= 'a' && c <= 'f':
			b |= c - 'a' + 10
		default:
			return false
		}
	}
	return b&0x02 != 0
}

// HardwareIconKeys lists every icon key the web UI can render; custom icons outside this set are rejected.
var HardwareIconKeys = []string{
	"iphone", "macbook", "ipad", "mac_desktop", "ps5", "switch",
	"pc", "tv", "tv_box", "projector", "mini_pc", "nas", "android", "vacuum", "iot_hub", "speaker",
}

func hostHas(hostLower string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(hostLower, sub) {
			return true
		}
	}
	return false
}

// IsHardwareIconKey validates a user-selected custom icon key.
func IsHardwareIconKey(key string) bool {
	for _, k := range HardwareIconKeys {
		if k == key {
			return true
		}
	}
	return false
}

package dpi

import (
	"strings"
)

// AppSignature describes a recognized application or service ecosystem inferred from DNS queries.
type AppSignature struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Category string   `json:"category"`
	Color    string   `json:"color"`
	Icon     string   `json:"icon"`
	Suffixes []string `json:"-"`
}

// MatchResult represents the classified app/category for a DNS domain.
type MatchResult struct {
	AppID    string `json:"appId"`
	AppName  string `json:"appName"`
	Category string `json:"category"`
	Color    string `json:"color"`
	Icon     string `json:"icon"`
}

var catalog = []AppSignature{
	{
		ID:       "wechat",
		Name:     "微信 WeChat",
		Category: "即时通讯",
		Color:    "#07C160",
		Icon:     "wechat",
		Suffixes: []string{"weixin.qq.com", "wechat.com", "qpic.cn", "wx.qq.com", "tenpay.com", "servicewechat.com"},
	},
	{
		ID:       "bilibili",
		Name:     "哔哩哔哩 Bilibili",
		Category: "流媒体视频",
		Color:    "#00AEEC",
		Icon:     "bilibili",
		Suffixes: []string{"bilibili.com", "bilivideo.com", "hdslb.com", "biliapi.net", "biligame.com", "bilivideo.cn"},
	},
	{
		ID:       "youtube",
		Name:     "YouTube",
		Category: "流媒体视频",
		Color:    "#FF0033",
		Icon:     "youtube",
		Suffixes: []string{"youtube.com", "googlevideo.com", "ytimg.com", "youtu.be", "youtubei.googleapis.com"},
	},
	{
		ID:       "google",
		Name:     "Google",
		Category: "搜索与云服务",
		Color:    "#4285F4",
		Icon:     "google",
		Suffixes: []string{"google.com", "googleapis.com", "gstatic.com", "googleusercontent.com", "1e100.net"},
	},
	{
		ID:       "douyin",
		Name:     "抖音 / TikTok",
		Category: "短视频社交",
		Color:    "#FE2C55",
		Icon:     "douyin",
		Suffixes: []string{"douyin.com", "douyinvod.com", "douyinpic.com", "snssdk.com", "amemv.com", "byteimg.com", "tiktokv.com", "tiktokcdn.com", "tiktok.com"},
	},
	{
		ID:       "apple",
		Name:     "Apple iCloud",
		Category: "系统与云服务",
		Color:    "#555555",
		Icon:     "apple",
		Suffixes: []string{"icloud.com", "apple.com", "mzstatic.com", "apple-dns.net", "aaplimg.com", "cdn-apple.com", "itunes.com", "icloud-content.com"},
	},
	{
		ID:       "openai",
		Name:     "ChatGPT / OpenAI",
		Category: "AI 助手",
		Color:    "#10A37F",
		Icon:     "openai",
		Suffixes: []string{"openai.com", "chatgpt.com", "oaistatic.com", "oaiusercontent.com"},
	},
	{
		ID:       "anthropic",
		Name:     "Claude AI",
		Category: "AI 助手",
		Color:    "#D97757",
		Icon:     "anthropic",
		Suffixes: []string{"anthropic.com", "claude.ai"},
	},
	{
		ID:       "github",
		Name:     "GitHub",
		Category: "开发者服务",
		Color:    "#24292F",
		Icon:     "github",
		Suffixes: []string{"github.com", "githubusercontent.com", "githubassets.com", "githubcopilot.com"},
	},
	{
		ID:       "docker",
		Name:     "Docker / 容器镜像",
		Category: "开发者服务",
		Color:    "#2496ED",
		Icon:     "docker",
		Suffixes: []string{"docker.io", "docker.com", "ghcr.io", "quay.io"},
	},
	{
		ID:       "steam",
		Name:     "Steam",
		Category: "游戏平台",
		Color:    "#1B2838",
		Icon:     "steam",
		Suffixes: []string{"steampowered.com", "steamcommunity.com", "steamstatic.com", "steamcontent.com", "steamserver.net"},
	},
	{
		ID:       "playstation",
		Name:     "PlayStation",
		Category: "游戏平台",
		Color:    "#00439C",
		Icon:     "playstation",
		Suffixes: []string{"playstation.net", "playstation.com", "sonyentertainmentnetwork.com"},
	},
	{
		ID:       "netflix",
		Name:     "Netflix",
		Category: "流媒体视频",
		Color:    "#E50914",
		Icon:     "netflix",
		Suffixes: []string{"netflix.com", "nflxvideo.net", "nflximg.net", "nflxso.net"},
	},
	{
		ID:       "spotify",
		Name:     "Spotify",
		Category: "音乐音频",
		Color:    "#1DB954",
		Icon:     "spotify",
		Suffixes: []string{"spotify.com", "scdn.co", "spotifycdn.com"},
	},
	{
		ID:       "netease_music",
		Name:     "网易云音乐",
		Category: "音乐音频",
		Color:    "#C20C0C",
		Icon:     "netease_music",
		Suffixes: []string{"music.163.com", "music.126.net", "163yun.com"},
	},
	{
		ID:       "telegram",
		Name:     "Telegram",
		Category: "即时通讯",
		Color:    "#26A5E4",
		Icon:     "telegram",
		Suffixes: []string{"telegram.org", "t.me", "telesco.pe", "tdesktop.com", "telegram-cdn.org"},
	},
	{
		ID:       "xiaohongshu",
		Name:     "小红书",
		Category: "生活社区",
		Color:    "#FF2442",
		Icon:     "xiaohongshu",
		Suffixes: []string{"xiaohongshu.com", "xhscdn.com"},
	},
	{
		ID:       "taobao",
		Name:     "淘宝 / 阿里",
		Category: "电商购物",
		Color:    "#FF5000",
		Icon:     "taobao",
		Suffixes: []string{"taobao.com", "tmall.com", "alicdn.com", "tbcache.com", "alipay.com", "mmstat.com"},
	},
	{
		ID:       "jd",
		Name:     "京东",
		Category: "电商购物",
		Color:    "#E1251B",
		Icon:     "jd",
		Suffixes: []string{"jd.com", "360buyimg.com", "jdcloud.com"},
	},
	{
		ID:       "xiaomi_iot",
		Name:     "米家 / Aqara",
		Category: "智能家居",
		Color:    "#FF6900",
		Icon:     "xiaomi_iot",
		Suffixes: []string{"mi.com", "xiaomi.com", "xiaomi.net", "mi-img.com", "io.mi.com", "aqara.com"},
	},
	{
		ID:       "synology",
		Name:     "Synology 群晖",
		Category: "存储与备份",
		Color:    "#0B68A8",
		Icon:     "synology",
		Suffixes: []string{"synology.com", "quickconnect.to", "synology.cn"},
	},
	{
		ID:       "microsoft",
		Name:     "Microsoft",
		Category: "系统与云服务",
		Color:    "#00A4EF",
		Icon:     "microsoft",
		Suffixes: []string{"microsoft.com", "windowsupdate.com", "live.com", "office.com", "office365.com", "msftconnecttest.com", "azure.com"},
	},
	{
		ID:       "ads_tracker",
		Name:     "广告与追踪器",
		Category: "隐私拦截",
		Color:    "#D97706",
		Icon:     "ads_tracker",
		Suffixes: []string{
			"doubleclick.net", "googlesyndication.com", "google-analytics.com", "app-measurement.com",
			"adjust.com", "appsflyer.com", "umeng.com", "umengcloud.com", "miaozhen.com",
			"tanx.com", "pangolin-sdk-toutiao.com", "pglstatp-toutiao.com", "gdt.qq.com", "trace.qq.com",
			"scorecardresearch.com", "branch.io", "criteo.com", "taboola.com", "adnxs.com",
		},
	},
}

// ClassifyDomain maps a queried DNS domain to a known Application/Service with zero packet inspection overhead.
func ClassifyDomain(domain string) MatchResult {
	clean := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain), "."))
	if clean == "" {
		return MatchResult{
			AppID:    "other",
			AppName:  "其他域名",
			Category: "通用域名",
			Color:    "#71717A",
			Icon:     "globe",
		}
	}

	for _, sig := range catalog {
		for _, suffix := range sig.Suffixes {
			s := strings.TrimSpace(suffix)
			if clean == s || strings.HasSuffix(clean, "."+s) {
				return MatchResult{
					AppID:    sig.ID,
					AppName:  sig.Name,
					Category: sig.Category,
					Color:    sig.Color,
					Icon:     sig.Icon,
				}
			}
		}
	}

	if strings.Contains(clean, "adservice") || strings.Contains(clean, "telemetry") ||
		strings.Contains(clean, "beacon.") || strings.Contains(clean, "analytics.") ||
		strings.Contains(clean, "tracker.") || strings.HasPrefix(clean, "ads.") {
		return MatchResult{
			AppID:    "ads_tracker",
			AppName:  "广告与追踪器",
			Category: "隐私拦截",
			Color:    "#D97706",
			Icon:     "ads_tracker",
		}
	}

	return MatchResult{
		AppID:    "other",
		AppName:  "其他互联网服务",
		Category: "通用域名",
		Color:    "#71717A",
		Icon:     "globe",
	}
}

var ouiVendors = map[string]string{
	"F0:18:98": "Apple, Inc.",
	"BC:D0:74": "Apple, Inc.",
	"A4:83:E7": "Apple, Inc.",
	"3C:22:FB": "Apple, Inc.",
	"AC:BC:32": "Apple, Inc.",
	"D8:BB:C1": "Sony Interactive",
	"FC:34:97": "ASUSTek Computer",
	"00:11:32": "Synology Inc.",
	"54:48:E6": "Xiaomi Communications",
	"64:90:C1": "Roborock Technology",
	"70:85:C2": "ASRock / Intel PC",
	"DC:A6:32": "Raspberry Pi",
	"28:CD:C1": "Samsung Electronics",
	"E4:5F:01": "Sony Visual Products",
}

// LookupVendor resolves a friendly hardware vendor from a MAC address prefix.
func LookupVendor(mac string) string {
	upper := strings.ToUpper(strings.TrimSpace(mac))
	if len(upper) >= 8 {
		if v, ok := ouiVendors[upper[:8]]; ok {
			return v
		}
	}
	if IsRandomizedMAC(upper) {
		return "Private Wi-Fi Address"
	}
	return "Generic Network Device"
}

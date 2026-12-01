package adguard

import "testing"

func TestIsBlockedResponse(t *testing.T) {
	a := func(typ, val string) []Answer { return []Answer{{Type: typ, Value: val}} }

	cases := []struct {
		name    string
		reason  string
		rcode   string
		answers []Answer
		rules   []string
		domain  string
		want    bool
	}{
		{"plain blocklist", "FilteredBlackList", "NOERROR", a("A", "0.0.0.0"), []string{"||ads.com^"}, "ads.com", true},
		{"blocked service", "FilteredBlockedService", "NOERROR", nil, nil, "tiktok.com", true},
		{"safe search is a rewrite, not a block", "FilteredSafeSearch", "NOERROR", a("A", "216.239.38.120"), nil, "google.com", false},
		{"not filtered", "NotFilteredNotFound", "NOERROR", a("A", "1.2.3.4"), nil, "github.com", false},
		{"allowlisted", "NotFilteredWhiteList", "NOERROR", a("A", "1.2.3.4"), []string{"@@||x.com^"}, "x.com", false},

		// The case from the screenshot: Natsuki List blocks via $dnsrewrite
		{"dnsrewrite NOERROR;; (NODATA)", "RewriteRule", "NOERROR", nil, []string{"||adcolony.com^$dnsrewrite=NOERROR;;"}, "wd.adcolony.com", true},
		{"dnsrewrite NXDOMAIN", "RewriteRule", "NXDOMAIN", nil, []string{"||t.com^$dnsrewrite=NXDOMAIN;;"}, "t.com", true},
		{"dnsrewrite REFUSED short", "RewriteRule", "REFUSED", nil, []string{"||t.com^$dnsrewrite=REFUSED"}, "t.com", true},
		{"dnsrewrite to 0.0.0.0", "RewriteRule", "NOERROR", a("A", "0.0.0.0"), []string{"||t.com^$dnsrewrite=0.0.0.0"}, "t.com", true},
		{"dnsrewrite A to null", "RewriteRule", "NOERROR", a("A", "0.0.0.0"), []string{"||t.com^$dnsrewrite=NOERROR;A;0.0.0.0"}, "t.com", true},
		{"dnsrewrite with other modifiers", "RewriteRule", "NOERROR", nil, []string{"||t.com^$client=192.168.1.5,dnsrewrite=NOERROR;;"}, "t.com", true},

		// Real rewrites must stay "not blocked"
		{"dnsrewrite to LAN IP", "RewriteRule", "NOERROR", a("A", "192.168.1.1"), []string{"||nas.lan^$dnsrewrite=192.168.1.10"}, "nas.lan", false},
		{"dnsrewrite LAN IP, HTTPS query gets NODATA", "RewriteRule", "NOERROR", nil, []string{"||nas.lan^$dnsrewrite=192.168.1.10"}, "nas.lan", false},
		{"dnsrewrite CNAME", "RewriteRule", "NOERROR", a("CNAME", "edge.example.net"), []string{"||cdn.com^$dnsrewrite=NOERROR;CNAME;edge.example.net"}, "cdn.com", false},
		{"UI rewrite to LAN IP", "Rewrite", "NOERROR", a("A", "192.168.1.1"), nil, "local.adguard", false},
		{"UI rewrite, AAAA type mismatch", "Rewrite", "NOERROR", nil, nil, "local.adguard", false},
		{"UI rewrite to 0.0.0.0", "Rewrite", "NOERROR", a("A", "0.0.0.0"), nil, "ads.com", true},

		// /etc/hosts
		{"hosts null route", "RewriteEtcHosts", "NOERROR", a("A", "0.0.0.0"), []string{"0.0.0.0 ads.com"}, "ads.com", true},
		{"hosts LAN entry", "RewriteEtcHosts", "NOERROR", a("A", "192.168.1.1"), []string{"192.168.1.1 router.lan"}, "router.lan", false},
		{"localhost is never a block", "RewriteEtcHosts", "NOERROR", a("A", "127.0.0.1"), []string{"127.0.0.1 localhost"}, "localhost", false},

		// Older AGH without rule text
		{"no rule text, NXDOMAIN", "RewriteRule", "NXDOMAIN", nil, nil, "t.com", true},
		{"no rule text, empty NOERROR", "RewriteRule", "NOERROR", nil, nil, "t.com", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := IsBlockedResponse(tc.reason, tc.rcode, tc.answers, tc.rules, tc.domain)
			if got != tc.want {
				t.Fatalf("IsBlockedResponse(%q, %q, %v, %v, %q) = %v, want %v",
					tc.reason, tc.rcode, tc.answers, tc.rules, tc.domain, got, tc.want)
			}
		})
	}
}

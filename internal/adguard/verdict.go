package adguard

import (
	"net"
	"strings"
)

// Answer is one resource record from an AdGuard Home querylog entry.
type Answer struct {
	Type  string
	Value string
}

// Reasons AdGuard Home itself counts as "blocked by filters". Both the legacy and current spellings are accepted.
// FilteredSafeSearch is deliberately absent: it rewrites to the safe-search host instead of blocking.
var blockingReasons = map[string]bool{
	"FilteredBlackList":      true,
	"FilteredBlockList":      true,
	"FilteredBlockedService": true,
	"FilteredSafeBrowsing":   true,
	"FilteredParental":       true,
	"FilteredInvalid":        true,
}

// IsBlockedResponse decides whether a query was effectively blocked.
//
// AdGuard Home only counts Filtered* reasons in its "blocked by filters" stat. Many popular lists block via
// $dnsrewrite instead (e.g. `||adcolony.com^$dnsrewrite=NOERROR;;`), which AGH logs as "RewriteRule" and counts
// as not filtered, so its dashboard shows 0 blocked. Here a rewrite counts as blocked when its result is a
// blocking response: NXDOMAIN / REFUSED / SERVFAIL, an empty NOERROR (NODATA), or a null / loopback address.
// Rewrites to a real address or CNAME (e.g. local.adguard -> 192.168.1.1) are not blocked.
func IsBlockedResponse(reason, rcode string, answers []Answer, rules []string, domain string) bool {
	if blockingReasons[reason] {
		return true
	}
	switch reason {
	case "Rewrite", "RewriteEtcHosts", "RewriteRule":
	default:
		return false
	}
	if isLocalhostName(domain) {
		return false
	}

	// The rule text is the most reliable signal: it states what the list author intended.
	for _, rule := range rules {
		if verdict, ok := ruleVerdict(rule); ok {
			return verdict
		}
	}

	// No rule text (older AGH, or legacy UI rewrites): judge by the response itself.
	switch strings.ToUpper(strings.TrimSpace(rcode)) {
	case "NXDOMAIN", "REFUSED", "SERVFAIL":
		return true
	}
	if allAddressesNull(answers) {
		return true
	}
	// Filter-list $dnsrewrite rules that return an empty NOERROR are blocking rules. A UI/hosts rewrite with an empty
	// answer is usually just a type mismatch (AAAA/HTTPS query for a name only rewritten to an A record), so not blocked.
	return reason == "RewriteRule" && len(answers) == 0 && strings.EqualFold(strings.TrimSpace(rcode), "NOERROR")
}

// ruleVerdict reports (blocked, decided) for a single rule text.
func ruleVerdict(rule string) (bool, bool) {
	rule = strings.TrimSpace(rule)
	if rule == "" || strings.HasPrefix(rule, "!") || strings.HasPrefix(rule, "#") {
		return false, false
	}
	if strings.HasPrefix(rule, "@@") {
		return false, true
	}

	if idx := strings.Index(rule, "dnsrewrite="); idx >= 0 {
		value := rule[idx+len("dnsrewrite="):]
		if comma := strings.IndexByte(value, ','); comma >= 0 {
			value = value[:comma]
		}
		return dnsrewriteBlocks(value), true
	}

	// /etc/hosts syntax: "0.0.0.0 ads.example.com"
	fields := strings.Fields(rule)
	if len(fields) >= 2 {
		if ip := net.ParseIP(fields[0]); ip != nil {
			return isNullIP(ip), true
		}
	}
	return false, false
}

// dnsrewriteBlocks interprets a $dnsrewrite value: "RCODE;RRTYPE;VALUE" or the short forms "1.2.3.4" / "NXDOMAIN".
func dnsrewriteBlocks(value string) bool {
	value = strings.TrimSpace(value)
	parts := strings.SplitN(value, ";", 3)
	rcode := strings.ToUpper(strings.TrimSpace(parts[0]))

	switch rcode {
	case "NXDOMAIN", "REFUSED", "SERVFAIL":
		return true
	}
	if len(parts) == 3 && rcode == "NOERROR" {
		rrType := strings.ToUpper(strings.TrimSpace(parts[1]))
		rrValue := strings.TrimSpace(parts[2])
		if rrType == "" && rrValue == "" {
			return true // NOERROR with no records: NODATA, the client gets nothing
		}
		if rrType == "A" || rrType == "AAAA" {
			ip := net.ParseIP(rrValue)
			return ip != nil && isNullIP(ip)
		}
		return false
	}
	if ip := net.ParseIP(value); ip != nil {
		return isNullIP(ip)
	}
	return false
}

func allAddressesNull(answers []Answer) bool {
	seen := false
	for _, a := range answers {
		t := strings.ToUpper(a.Type)
		if t != "A" && t != "AAAA" {
			continue
		}
		ip := net.ParseIP(strings.TrimSpace(a.Value))
		if ip == nil || !isNullIP(ip) {
			return false
		}
		seen = true
	}
	return seen
}

func isNullIP(ip net.IP) bool {
	return ip.IsUnspecified() || ip.IsLoopback()
}

func isLocalhostName(domain string) bool {
	d := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain), "."))
	return d == "localhost" || strings.HasSuffix(d, ".localhost")
}

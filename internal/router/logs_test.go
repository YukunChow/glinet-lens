package router

import (
	"testing"
	"time"
)

func TestLogTimesAndUnstructuredMessages(t *testing.T) {
	boot := time.Now().UTC().Truncate(time.Second).Add(-time.Hour)
	line := "Thu Nov  5 21:58:23 2026 user.notice AdGuardHome[7]: \x1b[31m[error]\x1b[0m response: refused"
	sys := parseRouterLog("system", line, boot)
	if sys.Time != "2026-11-05 21:58:23" || sys.Process != "AdGuardHome[7]" || sys.Level != "notice" || sys.Facility != "user" || sys.Message != "[error] response: refused" || sys.Raw != line {
		t.Fatal(sys)
	}
	k := parseRouterLog("kernel", "<4>[   12.125] device warning", boot)
	if k.Time != boot.Add(12*time.Second).Format(time.RFC3339) || k.Uptime != "12.125" || k.Level != "warn" || k.Message != "device warning" {
		t.Fatal(k)
	}
	unknown := parseRouterLog("system", "  continuation without a date", boot)
	if unknown.Time != "" || unknown.Message != unknown.Raw {
		t.Fatal(unknown)
	}
	k = parseRouterLog("kernel", "[32.5] IN=br-lan", time.Time{})
	if k.Time != "" || k.Level != "unknown" || k.Uptime != "32.5" {
		t.Fatal(k)
	}
}

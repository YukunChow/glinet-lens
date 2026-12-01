package router

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/YukunChow/glinet-lens/internal/store"
)

// A fresh uptime sample anchors kernel-relative timestamps and distinguishes router boots.
func (c *Client) LogBootTime(ctx context.Context) time.Time {
	c.mu.Lock()
	boot, sampledAt := c.diag.boot, c.diag.netAt
	c.mu.Unlock()
	if !boot.IsZero() && time.Since(sampledAt) < 2*time.Second {
		return boot
	}
	start := time.Now()
	var st systemStatus
	if err := c.s.Call(ctx, "system", "get_status", nil, &st); err != nil || st.System.Uptime <= 0 {
		return time.Time{}
	}
	return start.Add(time.Since(start)/2 - time.Duration(st.System.Uptime*float64(time.Second)))
}

func (c *Client) ReadLogs(ctx context.Context, source string, boot time.Time) ([]store.RouterLog, error) {
	var params map[string]any
	switch source {
	case "system":
		params = map[string]any{"module": []string{"all"}}
	case "kernel":
		params = map[string]any{}
	default:
		return nil, errors.New("未知的日志来源")
	}
	var result struct {
		Log *string `json:"log"`
	}
	if err := c.s.Call(ctx, "logread", "get_"+source+"_log", params, &result); err != nil {
		return nil, err
	}
	if result.Log == nil {
		return nil, errors.New("固件未返回日志内容")
	}
	if *result.Log == "" {
		return nil, nil
	}
	lines := strings.Split(strings.TrimSuffix(*result.Log, "\n"), "\n")
	entries := make([]store.RouterLog, 0, len(lines))
	for _, line := range lines {
		entries = append(entries, parseRouterLog(source, strings.TrimSuffix(line, "\r"), boot))
	}
	return entries, nil
}

var (
	syslogLine = regexp.MustCompile(`^([A-Za-z]{3} [A-Za-z]{3} +[0-9]{1,2} [0-9:]{8} [0-9]{4}) ([\w-]+)\.([\w-]+) (.*)$`)
	kernelLine = regexp.MustCompile(`^(?:<([0-7])>)?\[ *([0-9]+(?:\.[0-9]+)?)\]\s*(.*)$`)
	ansiColor  = regexp.MustCompile(`\x1b\[[0-9;]*m`)
)

func parseRouterLog(source, line string, boot time.Time) store.RouterLog {
	clean := ansiColor.ReplaceAllString(line, "")
	e := store.RouterLog{Raw: line, Level: "unknown", Message: clean}
	if source == "system" {
		m := syslogLine.FindStringSubmatch(clean)
		if m == nil {
			return e
		}
		e.Time = m[1]
		if stamp, err := time.Parse(time.ANSIC, m[1]); err == nil {
			// Syslog supplies no UTC offset. Keep the router's own date and time.
			e.Time = stamp.Format("2006-01-02 15:04:05")
		}
		e.Facility, e.Level, e.Message = m[2], m[3], m[4]
		if tag, body, ok := strings.Cut(m[4], ":"); ok && !strings.ContainsAny(tag, " \t") {
			e.Process, e.Message = tag, strings.TrimPrefix(body, " ")
		}
		return e
	}

	e.Process = "kernel"
	m := kernelLine.FindStringSubmatch(clean)
	if m == nil {
		return e
	}
	e.Uptime, e.Message = m[2], m[3]
	if seconds, err := strconv.ParseFloat(e.Uptime, 64); err == nil && !boot.IsZero() && seconds <= time.Since(boot).Seconds()+5 {
		e.Time = boot.Add(time.Duration(seconds * float64(time.Second))).UTC().Format(time.RFC3339)
	}
	if m[1] != "" {
		levels := [...]string{"emerg", "alert", "crit", "err", "warn", "notice", "info", "debug"}
		e.Level = levels[m[1][0]-'0']
	} else if strings.HasPrefix(e.Message, "WiFi@WARN.") {
		e.Level = "warn"
	}
	return e
}

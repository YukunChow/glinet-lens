package store

import (
	"strings"
	"time"
)

// TimeWindow includes From and excludes Until. Zero bounds are open.
type TimeWindow struct{ From, Until time.Time }

type HistoryQuery struct {
	Window               TimeWindow
	BeforeTime, BeforeID int64
	MAC, AppID, Verdict  string
	Limit                int
}

// Event and DNS records can share a millisecond or arrive out of order.
func (h HistoryQuery) selectTail(macColumn string) (string, []any) {
	var terms []string
	var args []any
	if !h.Window.From.IsZero() {
		terms = append(terms, "timestamp >= ?")
		args = append(args, ceilTimestamp(h.Window.From, time.Millisecond).UnixMilli())
	}
	if !h.Window.Until.IsZero() {
		terms = append(terms, "timestamp < ?")
		args = append(args, ceilTimestamp(h.Window.Until, time.Millisecond).UnixMilli())
	}
	if h.MAC != "" {
		terms = append(terms, macColumn+" = ?")
		args = append(args, strings.ToUpper(h.MAC))
	}
	if h.AppID != "" {
		terms = append(terms, "app_id = ?")
		args = append(args, h.AppID)
	}
	if h.Verdict != "" {
		terms = append(terms, "blocked = ?")
		args = append(args, h.Verdict == "blocked")
	}
	if h.BeforeID > 0 {
		terms = append(terms, "(timestamp,id) < (?,?)")
		args = append(args, h.BeforeTime, h.BeforeID)
	}
	tail := ""
	if len(terms) > 0 {
		tail = " WHERE " + strings.Join(terms, " AND ")
	}
	return tail + " ORDER BY timestamp DESC,id DESC LIMIT ?", append(args, h.Limit)
}

// For a discrete event time, round both >= and < query bounds up to the stored precision.
func ceilTimestamp(t time.Time, precision time.Duration) time.Time {
	floor := t.Truncate(precision)
	if floor.Before(t) {
		return floor.Add(precision)
	}
	return floor
}
func logTimeBound(t time.Time, source string) string {
	t = ceilTimestamp(t, time.Second)
	if source == "system" {
		return t.Format(time.DateTime)
	}
	return t.UTC().Format(time.RFC3339)
}

package api

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/YukunChow/glinet-lens/internal/store"
)

// Syslog supplies only the router's wall clock. Absolute timestamps are used for
// kernel estimates, device events and DNS; never apply the controller's time zone to syslog.
func queryWindow(q url.Values, wall bool) (store.TimeWindow, error) {
	var window store.TimeWindow
	layout := time.RFC3339
	if wall {
		layout = "2006-01-02T15:04:05"
	}
	for key, dest := range map[string]*time.Time{"from": &window.From, "to": &window.Until} {
		if raw := q.Get(key); raw != "" {
			t, err := time.Parse(layout, raw)
			if err != nil || t.IsZero() {
				return window, errors.New("时间范围格式无效")
			}
			*dest = t
		}
	}
	if !window.From.IsZero() && !window.Until.IsZero() && !window.From.Before(window.Until) {
		return window, errors.New("结束时间必须晚于开始时间")
	}
	return window, nil
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	window, err := queryWindow(q, false)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	const pageSize = 50
	h := store.HistoryQuery{Window: window, Limit: pageSize + 1}
	if raw := q.Get("before"); raw != "" {
		ts, id, _ := strings.Cut(raw, ".")
		var e1, e2 error
		h.BeforeTime, e1 = strconv.ParseInt(ts, 10, 64)
		h.BeforeID, e2 = strconv.ParseInt(id, 10, 64)
		if e1 != nil || e2 != nil || h.BeforeID <= 0 {
			writeErr(w, 400, "无效的分页游标")
			return
		}
	}
	var entries any
	var next string
	switch r.PathValue("kind") {
	case "events":
		rows, err := s.store.EventHistory(r.Context(), h)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		if len(rows) > pageSize {
			last := rows[pageSize-1]
			next = historyCursor(last.Timestamp, last.ID)
			rows = rows[:pageSize]
		}
		entries = rows
	case "dns":
		h.AppID, h.Verdict = q.Get("app"), q.Get("verdict")
		if h.Verdict != "" && h.Verdict != "allowed" && h.Verdict != "blocked" {
			writeErr(w, 400, "无效的 DNS 状态")
			return
		}
		rows, err := s.store.DNSHistory(r.Context(), h)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		if len(rows) > pageSize {
			last := rows[pageSize-1]
			next = historyCursor(last.Timestamp, last.ID)
			rows = rows[:pageSize]
		}
		entries = rows
	default:
		writeErr(w, 404, "未知的历史记录")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries, "nextBefore": next})
}
func historyCursor(timestamp, id int64) string {
	return strconv.FormatInt(timestamp, 10) + "." + strconv.FormatInt(id, 10)
}

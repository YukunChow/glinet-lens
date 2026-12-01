package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/YukunChow/glinet-lens/internal/api"
	"github.com/YukunChow/glinet-lens/internal/collector"
	"github.com/YukunChow/glinet-lens/internal/store"
)

func TestHistoryWindowAndCursor(t *testing.T) {
	st, err := store.New(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	cfg := store.Settings{RouterURL: "http://router"}
	if err := st.SaveSettings(cfg); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(api.NewServer(st, collector.NewService(st, nil), nil, nil).Handler())
	defer ts.Close()
	t0 := time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC)
	var dns []store.DnsQueryRecord
	for i := 0; i < 54; i++ {
		at := t0
		if i == 52 {
			at = t0.Add(-time.Minute)
		}
		if i == 53 {
			at = t0.Add(time.Minute)
		}
		_, err = st.InsertEvent(store.DeviceEvent{Timestamp: at.UnixMilli()})
		if err != nil {
			t.Fatal(err)
		}
		dns = append(dns, store.DnsQueryRecord{Timestamp: at.UnixMilli(), AppID: "test", Blocked: true})
	}
	if err := st.InsertDnsQueries(dns); err != nil {
		t.Fatal(err)
	}
	type record struct {
		ID   int64
		Time string
	}
	get := func(path string, params url.Values, code int) ([]record, string) {
		t.Helper()
		res, err := http.Get(ts.URL + "/api/" + path + "?" + params.Encode())
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != code {
			t.Fatalf("%s status %d, want %d", path, res.StatusCode, code)
		}
		var page struct {
			Entries    []record
			NextBefore any
		}
		if err = json.NewDecoder(res.Body).Decode(&page); err != nil {
			t.Fatal(err)
		}
		cursor, _ := page.NextBefore.(string)
		return page.Entries, cursor
	}
	for _, kind := range []string{"events", "dns"} {
		path := "history/" + kind
		q := url.Values{"from": {"2026-11-01T12:00:00+04:00"}, "to": {"2026-11-01T12:01:00+04:00"}}
		if kind == "dns" {
			q.Set("app", "test")
			q.Set("verdict", "blocked")
		}
		first, cursor := get(path, q, 200)
		if len(first) != 50 || cursor == "" {
			t.Fatalf("%s first page %d", kind, len(first))
		}
		q.Set("before", cursor)
		second, cursor := get(path, q, 200)
		if len(second) != 2 || cursor != "" || second[0].ID >= first[49].ID {
			t.Fatalf("%s second page %v", kind, second)
		}
		q.Set("before", "invalid")
		get(path, q, 400)
		q.Del("before")
		q.Set("to", q.Get("from"))
		get(path, q, 400)
	}
	for _, source := range []string{"system", "kernel"} {
		wall := source == "system"
		layout := time.RFC3339
		if wall {
			layout = time.DateTime
		}
		rows := []store.RouterLog{{Raw: "no timestamp"}, {Raw: "pre", Time: t0.Add(-time.Second).Format(layout)}, {Raw: "match", Time: t0.Format(layout), Message: "match", Level: "warn"}, {Raw: "end", Time: t0.Add(time.Minute).Format(layout)}}
		if err := st.ArchiveRouterLogs(context.Background(), cfg.RouterURL, source, 1, time.Now(), rows); err != nil {
			t.Fatal(err)
		}
		from, to := "2026-11-01T12:00:00+04:00", "2026-11-01T12:01:00+04:00"
		if wall {
			from, to = "2026-11-01T08:00:00", "2026-11-01T08:01:00"
		}
		q := url.Values{"source": {source}, "from": {from}, "to": {to}}
		filtered, _ := get("router-logs", q, 200)
		if len(filtered) != 1 || filtered[0].Time != rows[2].Time {
			t.Fatalf("%s window %v", source, filtered)
		}
		q.Del("from")
		filtered, _ = get("router-logs", q, 200)
		if len(filtered) != 2 {
			t.Fatalf("%s open start %v", source, filtered)
		}
		q.Set("q", "match")
		q.Set("level", "warn")
		filtered, _ = get("router-logs", q, 200)
		if len(filtered) != 1 {
			t.Fatal(filtered)
		}
		q.Set("from", "bogus")
		get("router-logs", q, 400)
	}
}

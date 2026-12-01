package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestRouterLogArchiveSurvivesRotationRestartAndReboot(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "archive.db")
	open := func() *Store {
		st, err := New(path)
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	st := open()
	defer func() { st.Close() }()
	now := time.Now()
	const router = "http://router"
	save := func(boot int64, lines ...string) {
		t.Helper()
		var entries []RouterLog
		for _, line := range lines {
			entries = append(entries, RouterLog{Raw: line, Message: line, Level: "notice", Process: "dns[3]"})
		}
		if err := st.ArchiveRouterLogs(ctx, router, "system", boot, now, entries); err != nil {
			t.Fatal(err)
		}
	}
	list := func(before int64, limit int) RouterLogPage {
		t.Helper()
		p, err := st.ListRouterLogs(ctx, router, "system", "notice", "DNS", TimeWindow{}, before, limit)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	save(100, "A", "A", "B", "A")
	save(101, "A", "B", "A", "C", "C")
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	st = open()
	save(100, "A", "B", "A", "C", "C")
	save(100, "C", "C", "D")
	newer := list(0, 3)
	if len(newer.Entries) != 3 || newer.Entries[0].Message != "D" || newer.NextBefore == 0 {
		t.Fatal(newer)
	}
	save(700, "C", "C", "D") // New boot, even identical startup lines are new events.
	older := list(newer.NextBefore, 20)
	if len(older.Entries) != 4 || older.Entries[0].Message != "A" || older.NextBefore != 0 {
		t.Fatal(older)
	}
	if err := st.RouterLogFailure(ctx, router, "system", errors.New("offline")); err != nil {
		t.Fatal(err)
	}
	if p := list(0, 20); len(p.Entries) != 10 || p.Error != "offline" || p.LastSync != now.UnixMilli() {
		t.Fatal(p)
	}
	save(700, "C", "C", "D")
	if p := list(0, 20); p.Error != "" || len(p.Entries) != 10 {
		t.Fatal(p)
	}
	if p, err := st.ListRouterLogs(ctx, "another-router", "system", "", "", TimeWindow{}, 0, 20); err != nil || len(p.Entries) != 0 {
		t.Fatal("router isolation", p, err)
	}
	now = now.Add(RouterLogRetention + time.Hour)
	if err := st.PruneRouterLogs(ctx, now); err != nil {
		t.Fatal(err)
	}
	save(700, "C", "C", "D", "E")
	if p := list(0, 20); len(p.Entries) != 1 || p.Entries[0].Message != "E" {
		t.Fatal("retention replayed old rows", p)
	}
}

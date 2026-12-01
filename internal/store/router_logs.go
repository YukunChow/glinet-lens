package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"strings"
	"time"
)

const RouterLogRetention = 30 * 24 * time.Hour

type RouterLog struct {
	ID       int64  `json:"id"`
	Time     string `json:"time"` // Router wall time for syslog, RFC3339 estimate for kernel.
	Uptime   string `json:"uptime,omitempty"`
	Level    string `json:"level"`
	Facility string `json:"facility,omitempty"`
	Process  string `json:"process"`
	Message  string `json:"message"`
	Raw      string `json:"-"` // Original line used to match overlapping ring-buffer snapshots.
}

type RouterLogPage struct {
	Entries    []RouterLog `json:"entries"`
	NextBefore int64       `json:"nextBefore"`
	LastSync   int64       `json:"lastSync"`
	Error      string      `json:"error"`
}

const routerLogSchema = `
CREATE TABLE IF NOT EXISTS router_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	router TEXT NOT NULL, source TEXT NOT NULL, archived_at INTEGER NOT NULL,
	log_time TEXT NOT NULL, uptime TEXT NOT NULL, level TEXT NOT NULL, facility TEXT NOT NULL,
	process TEXT NOT NULL, message TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_router_logs_page ON router_logs(router, source, id);
CREATE INDEX IF NOT EXISTS idx_router_logs_time ON router_logs(router,source,log_time);
CREATE INDEX IF NOT EXISTS idx_router_logs_expiry ON router_logs(archived_at);
CREATE TABLE IF NOT EXISTS router_log_cursors (
	router TEXT NOT NULL, source TEXT NOT NULL, fingerprint BLOB, boot_at INTEGER NOT NULL DEFAULT 0,
	last_sync INTEGER NOT NULL DEFAULT 0, error TEXT NOT NULL DEFAULT '', PRIMARY KEY(router, source)
);`

func (s *Store) PruneRouterLogs(ctx context.Context, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM router_logs WHERE archived_at < ?`, now.Add(-RouterLogRetention).UnixMilli())
	return err
}

func (s *Store) RouterLogFailure(ctx context.Context, router, source string, cause error) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO router_log_cursors(router,source,error) VALUES(?,?,?)
		ON CONFLICT(router,source) DO UPDATE SET error=excluded.error`, router, source, cause.Error())
	return err
}

// ArchiveRouterLogs commits new rows and the exact ring-buffer checkpoint together.
// Content alone is not an event ID: identical lines can legitimately occur in the same second.
func (s *Store) ArchiveRouterLogs(ctx context.Context, router, source string, bootAt int64, now time.Time, entries []RouterLog) error {
	var keys strings.Builder
	for _, entry := range entries {
		sum := sha256.Sum256([]byte(entry.Raw))
		keys.Write(sum[:])
	}
	current := keys.String()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var previous []byte
	var previousBoot int64
	err = tx.QueryRowContext(ctx, `SELECT fingerprint,boot_at FROM router_log_cursors WHERE router=? AND source=?`,
		router, source).Scan(&previous, &previousBoot)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	// Uptime is sampled over HTTP, so allow a few seconds of timing jitter.
	overlap := 0
	if bootAt == 0 || previousBoot == 0 || (bootAt >= previousBoot-5 && bootAt <= previousBoot+5) {
		overlap = logOverlap(string(previous), current)
	}
	if overlap < len(entries) {
		insert, err := tx.PrepareContext(ctx, `INSERT INTO router_logs(router,source,archived_at,log_time,uptime,level,facility,process,message)
			VALUES(?,?,?,?,?,?,?,?,?)`)
		if err != nil {
			return err
		}
		defer insert.Close()
		for _, e := range entries[overlap:] {
			if _, err := insert.ExecContext(ctx, router, source, now.UnixMilli(), e.Time, e.Uptime, e.Level, e.Facility, e.Process, e.Message); err != nil {
				return err
			}
		}
	}
	if bootAt == 0 {
		bootAt = previousBoot
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO router_log_cursors(router,source,fingerprint,boot_at,last_sync,error)
		VALUES(?,?,?,?,?,'') ON CONFLICT(router,source) DO UPDATE SET fingerprint=excluded.fingerprint,
		boot_at=excluded.boot_at,last_sync=excluded.last_sync,error=''`, router, source, []byte(current), bootAt, now.UnixMilli())
	if err != nil {
		return err
	}
	return tx.Commit()
}

// Find the longest suffix of the last snapshot that is a prefix of this one.
// KMP handles repeated lines in linear time even after the head of the buffer rotates away.
func logOverlap(previous, current string) int {
	const size = sha256.Size
	n := len(current) / size
	if n == 0 || len(previous) == 0 {
		return 0
	}
	if previous == current {
		return n
	}
	key := func(i int) string { return current[i*size : (i+1)*size] }
	prefix := make([]int, n)
	advance := func(matched int, next string) int {
		for matched > 0 && (matched == n || key(matched) != next) {
			matched = prefix[matched-1]
		}
		if key(matched) == next {
			return matched + 1
		}
		return matched
	}
	for i := 1; i < n; i++ {
		prefix[i] = advance(prefix[i-1], key(i))
	}
	matched := 0
	for len(previous) >= size {
		matched = advance(matched, previous[:size])
		previous = previous[size:]
	}
	return matched
}

func (s *Store) ListRouterLogs(ctx context.Context, router, source, level, search string, window TimeWindow, before int64, limit int) (RouterLogPage, error) {
	page := RouterLogPage{Entries: []RouterLog{}}
	err := s.db.QueryRowContext(ctx, `SELECT last_sync,error FROM router_log_cursors WHERE router=? AND source=?`,
		router, source).Scan(&page.LastSync, &page.Error)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return page, err
	}
	query := `SELECT id, log_time, uptime, level, facility, process, message FROM router_logs WHERE router=? AND source=?`
	args := []any{router, source}
	if !window.From.IsZero() || !window.Until.IsZero() {
		// Unstamped lines remain visible in the unfiltered archive.
		query += " AND log_time GLOB '[0-9][0-9][0-9][0-9]-*'"
	}
	if !window.From.IsZero() {
		query += " AND log_time >= ?"
		args = append(args, logTimeBound(window.From, source))
	}
	if !window.Until.IsZero() {
		query += " AND log_time < ?"
		args = append(args, logTimeBound(window.Until, source))
	}
	if before > 0 {
		query += ` AND id < ?`
		args = append(args, before)
	}
	if level != "" {
		query += ` AND level = ?`
		args = append(args, level)
	}
	if search != "" {
		query += ` AND (instr(lower(process),lower(?)) > 0 OR instr(lower(message),lower(?)) > 0)`
		args = append(args, search, search)
	}
	query += ` ORDER BY id DESC LIMIT ?`
	args = append(args, limit+1)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		var e RouterLog
		if err := rows.Scan(&e.ID, &e.Time, &e.Uptime, &e.Level, &e.Facility, &e.Process, &e.Message); err != nil {
			return page, err
		}
		if len(page.Entries) == limit {
			page.NextBefore = page.Entries[limit-1].ID
			break
		}
		page.Entries = append(page.Entries, e)
	}
	return page, rows.Err()
}

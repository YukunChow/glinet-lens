package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestHistoricalClientTotalsRemainSeparateAfterUpgrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE system_metrics(timestamp INTEGER PRIMARY KEY, cpu_load REAL, memory_used_pct REAL,temp_celsius REAL,wan_rx_bps INTEGER,wan_tx_bps INTEGER,online_devices INTEGER,conntrack INTEGER,dns_qps REAL,dns_blocked_pct REAL);
	INSERT INTO system_metrics VALUES(?,0,0,0,900,700,1,0,0,0)`, NowMilli()-1000)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	st, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	pt := SystemPoint{Timestamp: NowMilli(), WanRxBps: 100, WAN: &WANRate{Device: "eth2", Timestamp: NowMilli(), RxBps: 300}}
	if err := st.InsertSystemPoint(pt); err != nil {
		t.Fatal(err)
	}
	rows, err := st.GetRecentMetrics(10)
	if err != nil || len(rows) != 2 || rows[0].WAN != nil || rows[0].WanRxBps != 900 || rows[1].WAN == nil || rows[1].WAN.RxBps != 300 {
		t.Fatal(rows, err)
	}
}

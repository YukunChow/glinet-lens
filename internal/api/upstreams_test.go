package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"

	"github.com/YukunChow/glinet-lens/internal/api"
	"github.com/YukunChow/glinet-lens/internal/collector"
	"github.com/YukunChow/glinet-lens/internal/store"
)

func TestAdGuardUpstreamEditor(t *testing.T) {
	gl := httptest.NewServer(newFakeGL())
	defer gl.Close()
	fields := map[string]any{"upstream_dns": []string{"[/test/]192.0.2.1"}, "bootstrap_dns": []string{"192.0.2.2"}, "fallback_dns": []string{}, "upstream_mode": "parallel", "ratelimit": 25, "upstream_dns_file": ""}
	var mu sync.Mutex
	writes := 0
	agh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie("Admin-Token"); err != nil {
			w.WriteHeader(401)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch r.Method + " " + r.URL.Path {
		case "GET /control/dns_info":
			_ = json.NewEncoder(w).Encode(fields)
		case "POST /control/dns_config":
			var patch map[string]any
			_ = json.NewDecoder(r.Body).Decode(&patch)
			if len(patch) != 1 || patch["upstream_dns"] == nil {
				t.Errorf("unexpected fields %v", patch)
			}
			if patch["upstream_dns"].([]any)[0] == "invalid" {
				http.Error(w, "invalid upstream", 400)
				return
			}
			writes++
			for k, v := range patch {
				fields[k] = v
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer agh.Close()
	st, err := store.New(filepath.Join(t.TempDir(), "upstreams.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.SaveSettings(store.Settings{RouterURL: gl.URL, RouterPassword: testPassword, AdGuardURL: agh.URL}); err != nil {
		t.Fatal(err)
	}
	col := collector.NewService(st, nil)
	server := httptest.NewServer(api.NewServer(st, col, nil, nil).Handler())
	defer server.Close()
	h := harness{t: t, url: server.URL}
	const path = "/api/manage/adguard-upstreams"
	get := func() map[string]any {
		t.Helper()
		code, res := h.do("GET", path, nil)
		if code != 200 {
			t.Fatal(code, res)
		}
		return res
	}
	change := func(rev any, server string, want int) {
		t.Helper()
		code, res := h.do("POST", path, map[string]any{"operation": "save", "revision": rev, "value": map[string]any{"upstream_dns": []string{server}}})
		if code != want {
			t.Fatal(code, res)
		}
	}
	first := get()
	if _, ok := first["data"].(map[string]any)["ratelimit"]; ok {
		t.Fatal("unexpected DNS fields exposed")
	}
	change(first["revision"], "invalid", 400)
	change(first["revision"], "tls://resolver.example", 200)
	next := get()
	if next["revision"] == first["revision"] || next["data"].(map[string]any)["upstream_dns"].([]any)[0] != "tls://resolver.example" {
		t.Fatal(next)
	}
	change(first["revision"], "192.0.2.1", 409)
	mu.Lock()
	fields["upstream_dns_file"] = "/etc/managed-upstreams"
	mu.Unlock()
	change(get()["revision"], "192.0.2.1", 400)
	mu.Lock()
	defer mu.Unlock()
	if writes != 1 || fields["ratelimit"] != 25 {
		t.Fatal("unexpected write or unrelated change")
	}
}

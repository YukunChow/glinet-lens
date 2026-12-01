package api

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/YukunChow/glinet-lens/internal/adguard"
	"github.com/YukunChow/glinet-lens/internal/collector"
	"github.com/YukunChow/glinet-lens/internal/dpi"
	"github.com/YukunChow/glinet-lens/internal/glinet"
	"github.com/YukunChow/glinet-lens/internal/netprobe"
	"github.com/YukunChow/glinet-lens/internal/router"
	"github.com/YukunChow/glinet-lens/internal/store"
)

type Server struct {
	store     *store.Store
	collector *collector.Service
	hub       *Hub
	webFS     fs.FS
}

func NewServer(st *store.Store, col *collector.Service, hub *Hub, webFS fs.FS) *Server {
	return &Server{
		store:     st,
		collector: col,
		hub:       hub,
		webFS:     webFS,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/snapshot", s.handleSnapshot)
	mux.HandleFunc("GET /api/history/{kind}", s.handleHistory)
	mux.HandleFunc("GET /api/router-logs", s.handleRouterLogs)
	mux.HandleFunc("GET /api/ws", s.handleWS)

	mux.HandleFunc("GET /api/devices/{mac}/detail", s.handleDeviceDetail)
	mux.HandleFunc("POST /api/devices/{mac}/block", s.handleDeviceBlock)
	mux.HandleFunc("POST /api/devices/{mac}/ratelimit", s.handleDeviceRateLimit)
	mux.HandleFunc("POST /api/devices/{mac}/identity", s.handleDeviceIdentity)

	mux.HandleFunc("GET /api/manage/adguard-upstreams", s.handleUpstreams)
	mux.HandleFunc("POST /api/manage/adguard-upstreams", s.handleUpstreams)
	mux.HandleFunc("POST /api/adguard/protection", s.handleAdGuardProtection)

	mux.HandleFunc("GET /api/settings", s.handleGetSettings)
	mux.HandleFunc("PUT /api/settings", s.handleSaveSettings)
	mux.HandleFunc("POST /api/settings/test", s.handleTestConnection)

	mux.HandleFunc("GET /api/manage/{section}", s.handleManagement)
	mux.HandleFunc("POST /api/manage/{section}", s.handleManagement)

	mux.HandleFunc("GET /api/netprobe", s.handleNetProbe)

	if s.webFS != nil {
		mux.Handle("/", s.spaHandler(s.webFS))
	}

	return requireJSONWrites(mux)
}

// handleNetProbe streams NDJSON: first the target list, then one line per finished probe, in completion order.
// Each probe has its own timeout, so a slow or blocked site never holds back the others.
func (s *Server) handleNetProbe(w http.ResponseWriter, r *http.Request) {
	cfg, _ := s.store.GetSettings()
	targets := netprobe.Targets(cfg.RouterURL)

	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	rc := http.NewResponseController(w)
	enc := json.NewEncoder(w)

	_ = enc.Encode(map[string]any{"type": "targets", "targets": targets})
	_ = rc.Flush()

	netprobe.Run(r.Context(), targets, func(res netprobe.Result) {
		_ = enc.Encode(map[string]any{"type": "result", "result": res})
		_ = rc.Flush()
	})
	_ = enc.Encode(map[string]any{"type": "done"})
	_ = rc.Flush()
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"lastError": s.collector.LastError(),
		"timestamp": store.NowMilli(),
	})
}

func (s *Server) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	snap, err := s.collector.BuildSnapshot()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	snap, _ := s.collector.BuildSnapshot()
	if s.hub.ServeWS(w, r, snap) {
		s.collector.ViewerConnected()
	}
}

func (s *Server) handleRouterLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	source := q.Get("source")
	if source == "" {
		source = "system"
	}
	if source != "system" && source != "kernel" {
		writeErr(w, http.StatusBadRequest, "未知的日志来源")
		return
	}
	var before int64
	if raw := q.Get("before"); raw != "" {
		var err error
		before, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || before <= 0 {
			writeErr(w, http.StatusBadRequest, "无效的分页游标")
			return
		}
	}
	window, err := queryWindow(q, source == "system")
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	cfg, err := s.store.GetSettings()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	page, err := s.store.ListRouterLogs(r.Context(), glinet.NormalizeBaseURL(cfg.RouterURL), source,
		q.Get("level"), strings.TrimSpace(q.Get("q")), window, before, 50)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, page)
}

func (s *Server) handleDeviceDetail(w http.ResponseWriter, r *http.Request) {
	mac, _ := url.PathUnescape(r.PathValue("mac"))
	cfg, _ := s.store.GetSettings()
	dev, ok := s.store.GetDevice(mac)
	if !ok {
		writeErr(w, http.StatusNotFound, "设备不存在")
		return
	}
	dpiSum, _ := s.store.GetDpiSummary(dev.MAC, cfg.AdGuardProtection)
	dnsLogs, _ := s.store.ListRecentDns(dev.MAC, 50)
	events, _ := s.store.ListEvents(dev.MAC, 30)
	dev = collector.ResolveDeviceIdentity(dev, dpiSum.TopApps, dnsLogs)
	s.collector.AttachDeviceNetwork(&dev)

	writeJSON(w, http.StatusOK, map[string]any{
		"device":     dev,
		"dpiSummary": dpiSum,
		"recentDns":  dnsLogs,
		"events":     events,
	})
}

func (s *Server) handleDeviceBlock(w http.ResponseWriter, r *http.Request) {
	mac, _ := url.PathUnescape(r.PathValue("mac"))
	var body struct {
		Blocked bool `json:"blocked"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "无效的请求参数")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()

	ev, err := s.collector.SetDeviceBlock(ctx, mac, body.Blocked)
	if err != nil {
		writeControlErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "event": ev})
}

func (s *Server) handleDeviceRateLimit(w http.ResponseWriter, r *http.Request) {
	mac, _ := url.PathUnescape(r.PathValue("mac"))
	var body struct {
		DownKbps int `json:"downKbps"`
		UpKbps   int `json:"upKbps"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "无效的请求参数")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()

	ev, err := s.collector.SetDeviceRateLimit(ctx, mac, body.DownKbps, body.UpKbps)
	if err != nil {
		writeControlErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "event": ev})
}

func (s *Server) handleDeviceIdentity(w http.ResponseWriter, r *http.Request) {
	mac, _ := url.PathUnescape(r.PathValue("mac"))
	var patch store.IdentityPatch
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeErr(w, http.StatusBadRequest, "无效的请求参数")
		return
	}
	if patch.CustomIcon != nil {
		if icon := strings.TrimSpace(*patch.CustomIcon); icon != "" && !dpi.IsHardwareIconKey(icon) {
			writeErr(w, http.StatusBadRequest, "未知的设备图标: "+icon)
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()

	ev, err := s.collector.UpdateDeviceIdentity(ctx, mac, patch)
	if err != nil {
		writeControlErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "event": ev})
}

func (s *Server) handleAdGuardProtection(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "无效的请求参数")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()

	if err := s.collector.SetAdGuardProtection(ctx, body.Enabled); err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "enabled": body.Enabled})
}

// settingsView is what the browser sees: the router password never leaves the server.
type settingsView struct {
	store.Settings
	HasPassword bool `json:"hasPassword"`
}

func viewOf(cfg store.Settings) settingsView {
	v := settingsView{Settings: cfg, HasPassword: cfg.RouterPassword != ""}
	v.RouterPassword = ""
	return v
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.store.GetSettings()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, viewOf(cfg))
}

// incomingSettings decodes a settings form; an empty password means "keep the saved one".
func (s *Server) incomingSettings(r *http.Request) (store.Settings, error) {
	var cfg store.Settings
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		return cfg, err
	}
	cfg.RouterURL = glinet.NormalizeBaseURL(cfg.RouterURL)
	cfg.AdGuardURL = strings.TrimRight(strings.TrimSpace(cfg.AdGuardURL), "/")
	if cfg.RouterPassword == "" {
		if saved, err := s.store.GetSettings(); err == nil && saved.RouterURL == cfg.RouterURL {
			cfg.RouterPassword = saved.RouterPassword
		}
	}
	return cfg, nil
}

func (s *Server) handleSaveSettings(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.incomingSettings(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "无效的配置格式")
		return
	}
	if err := s.store.SaveSettings(cfg); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.collector.RefreshNow(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "settings": viewOf(cfg)})
}

// handleTestConnection logs in to the GL.iNet router and checks its bundled AdGuard Home, without saving anything.
func (s *Server) handleTestConnection(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.incomingSettings(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "无效的配置格式")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	res := map[string]any{"routerOk": false, "adguardOk": false}
	if cfg.RouterURL == "" {
		res["routerError"] = "请填写路由器地址"
		writeJSON(w, http.StatusOK, res)
		return
	}
	session := glinet.NewSession(cfg.RouterURL, cfg.RouterPassword)
	rt := router.New(session)
	board, _, devs, err := rt.Collect(ctx, false)
	if err != nil {
		res["routerError"] = err.Error()
		writeJSON(w, http.StatusOK, res)
		return
	}
	res["routerOk"] = true
	res["model"] = board.Model
	res["firmware"] = board.FirmwareVersion
	res["clients"] = len(devs)

	aghURL := cfg.AdGuardURL
	if aghURL == "" {
		aghURL = adguard.DefaultURL(session.Base())
	}
	switch {
	case cfg.AdGuardURL == "" && !board.AdGuardEnabled:
		res["adguardError"] = "路由器上的 AdGuard Home 未开启（GL 后台「应用程序 → AdGuard Home」），DNS 分析不可用"
	default:
		if st, err := adguard.NewClient(aghURL, session).GetStatus(ctx); err != nil {
			res["adguardError"] = err.Error()
		} else {
			res["adguardOk"] = true
			res["adguardVersion"] = st.Version
		}
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) spaHandler(distFS fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(distFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if f, err := distFS.Open(path); err == nil {
			_ = f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}
		// Fallback to index.html for client-side routing
		r2 := new(http.Request)
		*r2 = *r
		r2.URL = new(url.URL)
		*r2.URL = *r.URL
		r2.URL.Path = "/"
		fileServer.ServeHTTP(w, r2)
	})
}

// requireJSONWrites rejects state-changing requests that are not application/json. The API sends no CORS headers,
// so a foreign web page cannot make the browser send such a request (it would need a preflight that fails): this
// keeps other sites from flipping controls or reading settings through a user's open GL.iNet Lens.
func requireJSONWrites(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && strings.HasPrefix(r.URL.Path, "/api/") {
			if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				writeErr(w, http.StatusUnsupportedMediaType, "请求必须是 application/json")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// writeControlErr reports a failed router write: 409 when the router/login cannot do it, 502 when the router failed.
func writeControlErr(w http.ResponseWriter, err error) {
	if errors.Is(err, collector.ErrUnsupported) {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeErr(w, http.StatusBadGateway, err.Error())
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{
		"ok":    false,
		"error": msg,
	})
}

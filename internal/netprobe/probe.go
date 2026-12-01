// Package netprobe measures one-shot latency from the controller to the router and a few well-known sites.
// Nothing is stored: results are streamed to the caller as each probe finishes.
package netprobe

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Target is one latency probe.
type Target struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Host  string `json:"host"`
	Kind  string `json:"kind"` // "lan" (TCP connect to the router) or "web" (warm HTTPS round-trip)
	url   string
}

// Result is one finished probe. Ms is the best sample; Status is "ok", "timeout" or "error".
type Result struct {
	ID     string  `json:"id"`
	Ms     float64 `json:"ms"`
	Status string  `json:"status"`
	Error  string  `json:"error,omitempty"`
}

// PerTargetTimeout caps each probe so a blocked site (e.g. Google without a proxy) only marks its own row as timed out.
const PerTargetTimeout = 5 * time.Second

var webTargets = []Target{
	{ID: "cloudflare", Label: "Cloudflare", Host: "cp.cloudflare.com", url: "https://cp.cloudflare.com/generate_204"},
	{ID: "google", Label: "Google", Host: "www.gstatic.com", url: "https://www.gstatic.com/generate_204"},
	{ID: "amazon", Label: "Amazon", Host: "aws.amazon.com", url: "https://aws.amazon.com/favicon.ico"},
	{ID: "github", Label: "GitHub", Host: "github.com", url: "https://github.com/favicon.ico"},
	{ID: "apple", Label: "Apple", Host: "www.apple.com", url: "https://www.apple.com/library/test/success.html"},
	{ID: "baidu", Label: "百度", Host: "www.baidu.com", url: "https://www.baidu.com/favicon.ico"},
}

// Targets returns the router probe followed by the web probes. The router address comes from the first configured
// URL (OpenWrt, then AdGuard Home, which usually runs on the router), else the system default gateway.
// With none of those available the router row is omitted.
func Targets(routerURLs ...string) []Target {
	out := make([]Target, 0, len(webTargets)+1)
	if addr := routerAddr(routerURLs...); addr != "" {
		out = append(out, Target{ID: "router", Label: "当前网络", Host: addr, Kind: "lan"})
	}
	for _, t := range webTargets {
		t.Kind = "web"
		out = append(out, t)
	}
	return out
}

// Run probes every target concurrently and calls emit as each one finishes (emit is never called concurrently).
func Run(ctx context.Context, targets []Target, emit func(Result)) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, t := range targets {
		wg.Add(1)
		go func(t Target) {
			defer wg.Done()
			pctx, cancel := context.WithTimeout(ctx, PerTargetTimeout)
			defer cancel()

			var d time.Duration
			var err error
			if t.Kind == "lan" {
				d, err = tcpRTT(pctx, t.Host)
			} else {
				d, err = httpRTT(pctx, t.url)
			}

			res := Result{ID: t.ID, Status: "ok", Ms: float64(d.Microseconds()) / 1000.0}
			if err != nil {
				res.Ms = 0
				res.Status = "error"
				res.Error = shortErr(err)
				if errors.Is(err, context.DeadlineExceeded) || isTimeout(err) {
					res.Status = "timeout"
					res.Error = ""
				}
			}
			mu.Lock()
			emit(res)
			mu.Unlock()
		}(t)
	}
	wg.Wait()
}

// tcpRTT takes the best of three TCP handshakes: one round trip on a LAN, no ICMP privileges needed.
func tcpRTT(ctx context.Context, addr string) (time.Duration, error) {
	var best time.Duration
	var lastErr error
	dialer := &net.Dialer{}
	for i := 0; i < 3; i++ {
		start := time.Now()
		conn, err := dialer.DialContext(ctx, "tcp", addr)
		if err != nil && errors.Is(err, syscall.ECONNREFUSED) {
			// A RST is still a full round trip from the router: the host is up, just not listening on that port.
			if d := time.Since(start); best == 0 || d < best {
				best = d
			}
			continue
		}
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				break
			}
			continue
		}
		d := time.Since(start)
		_ = conn.Close()
		if best == 0 || d < best {
			best = d
		}
	}
	if best == 0 {
		if lastErr == nil {
			lastErr = errors.New("no sample")
		}
		return 0, lastErr
	}
	return best, nil
}

// httpRTT warms a connection (DNS + TCP + TLS) and then times two requests on it, returning the faster one.
// That is close to a ping: one round trip plus server think time, and it also works through transparent proxies.
func httpRTT(ctx context.Context, rawURL string) (time.Duration, error) {
	tr := &http.Transport{
		Proxy:               nil,
		DialContext:         (&net.Dialer{Timeout: 3 * time.Second}).DialContext,
		TLSHandshakeTimeout: 3 * time.Second,
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
		ForceAttemptHTTP2:   true,
		MaxIdleConnsPerHost: 1,
		DisableCompression:  true,
	}
	defer tr.CloseIdleConnections()
	client := &http.Client{
		Transport:     tr,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	do := func() (time.Duration, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return 0, err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; netprobe)")
		start := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			return 0, err
		}
		d := time.Since(start) // headers received; body is drained only to keep the connection reusable
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		_ = resp.Body.Close()
		return d, nil
	}

	if _, err := do(); err != nil {
		return 0, err
	}
	var best time.Duration
	for i := 0; i < 2; i++ {
		d, err := do()
		if err != nil {
			break
		}
		if best == 0 || d < best {
			best = d
		}
	}
	if best == 0 {
		return 0, errors.New("no sample")
	}
	return best, nil
}

func routerAddr(routerURLs ...string) string {
	for _, raw := range routerURLs {
		u, err := url.Parse(strings.TrimSpace(raw))
		if err != nil || u.Hostname() == "" {
			continue
		}
		port := u.Port()
		if port == "" {
			port = "80"
			if u.Scheme == "https" {
				port = "443"
			}
		}
		return net.JoinHostPort(u.Hostname(), port)
	}
	if gw := DefaultGateway(); gw != "" {
		return net.JoinHostPort(gw, "80")
	}
	return ""
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

func shortErr(err error) string {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "connection refused"):
		return "拒绝连接"
	case strings.Contains(msg, "no such host"):
		return "解析失败"
	case strings.Contains(msg, "network is unreachable"), strings.Contains(msg, "no route to host"):
		return "不可达"
	case strings.Contains(msg, "certificate"):
		return "证书异常"
	case strings.Contains(msg, "reset"):
		return "连接被重置"
	}
	return "失败"
}

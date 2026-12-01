package adguard

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/YukunChow/glinet-lens/internal/dpi"
	"github.com/YukunChow/glinet-lens/internal/glinet"
	"github.com/YukunChow/glinet-lens/internal/store"
)

// Client wraps AdGuard Home's HTTP control API for zero-overhead DNS DPI and filtering control.
// Client reads the AdGuard Home that GL.iNet bundles on the router. GL puts it behind the router's own admin login,
// so requests carry the shared GL session as the Admin-Token cookie (no separate AdGuard account exists).
type Client struct {
	upstreamMu sync.Mutex
	baseURL    string
	session    *glinet.Session
}

// NewClient talks to AdGuard Home at baseURL (normally http://<router>:3000) using the router session.
func NewClient(baseURL string, session *glinet.Session) *Client {
	return &Client{baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"), session: session}
}

// DefaultURL is where GL.iNet firmware serves AdGuard Home for a given router admin URL.
func DefaultURL(routerBase string) string {
	u, err := url.Parse(routerBase)
	if err != nil || u.Hostname() == "" {
		return ""
	}
	host := u.Hostname()
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return "http://" + host + ":3000"
}

type StatusResponse struct {
	Version           string `json:"version"`
	Running           bool   `json:"running"`
	ProtectionEnabled bool   `json:"protection_enabled"`
	DNSPort           int    `json:"dns_port"`
}

type StatsResponse struct {
	NumDNSQueries       int     `json:"num_dns_queries"`
	NumBlockedFiltering int     `json:"num_blocked_filtering"`
	AvgProcessingTime   float64 `json:"avg_processing_time"` // seconds in AGH
}

type responseError struct {
	code    int
	message string
}

func (e *responseError) Error() string {
	return fmt.Sprintf("AdGuard Home HTTP %d: %s", e.code, e.message)
}

// do sends a request with the router session, logging in again once if AdGuard Home rejects it.
func (c *Client) do(ctx context.Context, method, path string, payload []byte) ([]byte, error) {
	if c.baseURL == "" || c.session == nil {
		return nil, errors.New("未配置 AdGuard Home")
	}
	for attempt := 0; attempt < 2; attempt++ {
		sid, err := c.session.SID(ctx)
		if err != nil {
			return nil, err
		}
		var body io.Reader
		if payload != nil {
			body = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
		if err != nil {
			return nil, err
		}
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		req.AddCookie(&http.Cookie{Name: glinet.CookieName, Value: sid})
		resp, err := c.session.HTTPClient().Do(req)
		if err != nil {
			return nil, fmt.Errorf("连接 AdGuard Home 失败: %w", err)
		}
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		switch {
		case resp.StatusCode == http.StatusOK:
			return b, nil
		case (resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusFound) && attempt == 0:
			c.session.Invalidate(sid) // expired router session: log in again and retry once
			continue
		case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusFound:
			return nil, errors.New("AdGuard Home 拒绝了路由器会话 (401)")
		}
		return nil, &responseError{resp.StatusCode, strings.TrimSpace(string(b))}
	}
	return nil, errors.New("AdGuard Home 请求失败")
}

func (c *Client) doGet(ctx context.Context, path string, out any) error {
	b, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	if out != nil {
		return json.Unmarshal(b, out)
	}
	return nil
}

func (c *Client) GetStatus(ctx context.Context) (StatusResponse, error) {
	var st StatusResponse
	err := c.doGet(ctx, "/control/status", &st)
	return st, err
}

func (c *Client) GetStats(ctx context.Context) (StatsResponse, error) {
	var st StatsResponse
	err := c.doGet(ctx, "/control/stats", &st)
	return st, err
}

func (c *Client) SetProtection(ctx context.Context, enabled bool) error {
	payload, _ := json.Marshal(map[string]any{"enabled": enabled})
	_, err := c.do(ctx, http.MethodPost, "/control/protection", payload)
	return err
}

type rawQueryLog struct {
	Data []struct {
		Time      string          `json:"time"`
		Client    string          `json:"client"`
		ElapsedMs json.RawMessage `json:"elapsedMs"`
		Reason    string          `json:"reason"`
		Status    string          `json:"status"` // DNS rcode of the response, e.g. NOERROR / NXDOMAIN
		Rule      string          `json:"rule"`   // deprecated single-rule field (older AGH)
		Rules     []struct {
			Text string `json:"text"`
		} `json:"rules"`
		Upstream   string `json:"upstream"`
		ClientInfo *struct {
			Name string `json:"name"`
		} `json:"client_info"`
		Question struct {
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"question"`
		Answer []struct {
			Value any    `json:"value"`
			Type  string `json:"type"`
		} `json:"answer"`
	} `json:"data"`
}

// FetchRecentQueries pulls recent DNS queries from AdGuard Home, correlates LAN IP -> Device MAC/Name, and classifies Apps via DPI.
func (c *Client) FetchRecentQueries(
	ctx context.Context,
	sinceUnixMs int64,
	limit int,
	ipToDevice map[string]store.Device,
) ([]store.DnsQueryRecord, int64, error) {
	if limit <= 0 {
		limit = 80
	}
	if limit > 500 {
		limit = 500
	}
	var ql rawQueryLog
	if err := c.doGet(ctx, fmt.Sprintf("/control/querylog?limit=%d", limit), &ql); err != nil {
		return nil, sinceUnixMs, err
	}

	newest := sinceUnixMs
	var out []store.DnsQueryRecord

	// Iterate oldest-to-newest so SQLite auto-increment matches chronological order
	for i := len(ql.Data) - 1; i >= 0; i-- {
		item := ql.Data[i]
		ts := time.Now().UnixMilli()
		if parsed, err := time.Parse(time.RFC3339Nano, item.Time); err == nil {
			ts = parsed.UnixMilli()
		}
		if ts <= sinceUnixMs {
			continue
		}
		if ts > newest {
			newest = ts
		}

		domain := strings.TrimSuffix(item.Question.Name, ".")
		if domain == "" {
			continue
		}

		var elapsed float64
		if len(item.ElapsedMs) > 0 {
			var asStr string
			if err := json.Unmarshal(item.ElapsedMs, &asStr); err == nil {
				elapsed, _ = strconv.ParseFloat(asStr, 64)
			} else {
				_ = json.Unmarshal(item.ElapsedMs, &elapsed)
			}
		}

		var ruleTexts []string
		for _, r := range item.Rules {
			if t := strings.TrimSpace(r.Text); t != "" {
				ruleTexts = append(ruleTexts, t)
			}
		}
		if len(ruleTexts) == 0 && strings.TrimSpace(item.Rule) != "" {
			ruleTexts = append(ruleTexts, strings.TrimSpace(item.Rule))
		}
		var answers []Answer
		for _, a := range item.Answer {
			if a.Value != nil {
				answers = append(answers, Answer{Type: a.Type, Value: fmt.Sprintf("%v", a.Value)})
			}
		}
		blocked := IsBlockedResponse(item.Reason, item.Status, answers, ruleTexts, domain)
		firstRule := ""
		if len(ruleTexts) > 0 {
			firstRule = ruleTexts[0]
		}
		match := dpi.ClassifyDomain(domain)

		devMAC := ""
		devName := item.Client
		if d, ok := ipToDevice[item.Client]; ok {
			devMAC = d.MAC
			devName = d.DisplayName()
		} else if item.ClientInfo != nil && item.ClientInfo.Name != "" {
			devName = item.ClientInfo.Name
		}

		ansStr := ""
		if len(item.Answer) > 0 && item.Answer[0].Value != nil {
			ansStr = fmt.Sprintf("%v", item.Answer[0].Value)
		}

		qType := item.Question.Type
		if qType == "" {
			qType = "A"
		}

		out = append(out, store.DnsQueryRecord{
			Timestamp:  ts,
			ClientIP:   item.Client,
			ClientMAC:  devMAC,
			DeviceName: devName,
			Domain:     domain,
			QueryType:  qType,
			Blocked:    blocked,
			Reason:     item.Reason,
			Rule:       firstRule,
			Upstream:   item.Upstream,
			ElapsedMs:  elapsed,
			Answer:     ansStr,
			AppID:      match.AppID,
			AppName:    match.AppName,
			Category:   match.Category,
			AppColor:   match.Color,
			AppIcon:    match.Icon,
		})
	}

	return out, newest, nil
}

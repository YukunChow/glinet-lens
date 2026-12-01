package router

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"time"

	"github.com/YukunChow/glinet-lens/internal/glinet"
)

// Only the collector constructs this client, after GL authentication. The management
// origin is fixed to the configured router and HTTP redirects are disabled by Session.
func NewWithLuCI(s *glinet.Session, password string) *Client {
	c := New(s)
	u, err := url.Parse(s.Base())
	if err == nil && u.Hostname() != "" && password != "" {
		if u.Port() == "" {
			u.Host = net.JoinHostPort(u.Hostname(), "8080")
		}
		u.Path = "/cgi-bin/luci/admin/ubus"
		c.luci = &luciClient{endpoint: u.String(), password: password, http: s.HTTPClient()}
	}
	return c
}

type luciClient struct {
	endpoint, password, sid string
	http                    *http.Client
	acl                     map[string][]string
	files                   map[string][]string
}

type ubusRequest struct {
	Version string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

type ubusReply struct {
	ID     int               `json:"id"`
	Result []json.RawMessage `json:"result"`
	Error  *struct {
		Code int `json:"code"`
	} `json:"error"`
}

func request(id int, sid, obj, method string, params any) ubusRequest {
	if params == nil {
		params = struct{}{}
	}
	return ubusRequest{"2.0", id, "call", []any{sid, obj, method, params}}
}

func (r ubusReply) decode(out any) bool {
	return r.Error == nil && len(r.Result) == 2 && string(r.Result[0]) == "0" && string(r.Result[1]) != "null" && json.Unmarshal(r.Result[1], out) == nil
}

func (u *luciClient) post(ctx context.Context, body, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.endpoint, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := u.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("LuCI HTTP %d", resp.StatusCode)
	}
	const maxSize = 4 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil {
		return err
	}
	if len(data) > maxSize {
		return errors.New("LuCI 响应过大")
	}
	return json.Unmarshal(data, out)
}

func (u *luciClient) login(ctx context.Context) error {
	const anonymous = "00000000000000000000000000000000"
	// Verify the expected service prior to sending credentials to a secondary web port.
	var reply ubusReply
	if err := u.post(ctx, request(1, anonymous, "session", "access", map[string]string{"scope": "ubus", "object": "session", "function": "login"}), &reply); err != nil {
		return err
	}
	var probe struct{ Access bool }
	if !reply.decode(&probe) || !probe.Access {
		return errors.New("LuCI 未提供会话登录")
	}
	reply = ubusReply{}
	if err := u.post(ctx, request(1, anonymous, "session", "login", map[string]string{"username": glinet.AdminUser, "password": u.password}), &reply); err != nil {
		return err
	}
	var session struct {
		SID string `json:"ubus_rpc_session"`
		ACL struct {
			Ubus  map[string][]string `json:"ubus"`
			Files map[string][]string `json:"file"`
		} `json:"acls"`
	}
	if !reply.decode(&session) || session.SID == "" {
		return errors.New("LuCI 登录未成功")
	}
	u.sid, u.acl, u.files = session.SID, session.ACL.Ubus, session.ACL.Files
	return nil
}

func allowed(acl map[string][]string, obj, method string) bool {
	if acl == nil {
		return true
	} // Older rpcd replies may omit the ACL listing.
	for pattern, methods := range acl {
		if match, _ := path.Match(pattern, obj); match {
			for _, m := range methods {
				if ok, _ := path.Match(m, method); ok {
					return true
				}
			}
		}
	}
	return false
}

type ubusCall struct {
	readPath    string // Additional rpcd file ACL check for the two fixed conntrack counters.
	obj, method string
	params, out any
	ok          bool
}

// A missing method affects only its own result. Match responses by ID because batch order is unspecified.
func (u *luciClient) batch(ctx context.Context, calls []*ubusCall) error {
	for attempt := 0; attempt < 2; attempt++ {
		if u.sid == "" {
			if err := u.login(ctx); err != nil {
				return err
			}
		}
		var requests []ubusRequest
		for i, c := range calls {
			c.ok = false
			if allowed(u.acl, c.obj, c.method) && (c.readPath == "" || allowed(u.files, c.readPath, "read")) {
				requests = append(requests, request(i+1, u.sid, c.obj, c.method, c.params))
			}
		}
		if len(requests) == 0 {
			// An inventory-only account can legitimately have no fast methods.
			return nil
		}
		var replies []ubusReply
		if err := u.post(ctx, requests, &replies); err != nil {
			u.sid = ""
			return err
		}
		ok, denied := 0, 0
		for _, r := range replies {
			if r.ID < 1 || r.ID > len(calls) {
				continue
			}
			if r.decode(calls[r.ID-1].out) {
				calls[r.ID-1].ok = true
				ok++
			}
			if (r.Error != nil && (r.Error.Code == -32002 || r.Error.Code == -32000)) || (len(r.Result) > 0 && string(r.Result[0]) == "6") {
				denied++
			}
		}
		if ok > 0 {
			return nil
		}
		if denied != len(requests) {
			break
		}
		u.sid = ""
	}
	return errors.New("LuCI 没有返回可用的只读数据")
}

const (
	networkInterval   = 5 * time.Second
	wirelessInterval  = 15 * time.Second
	inventoryInterval = time.Minute
)

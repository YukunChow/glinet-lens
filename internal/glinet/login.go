package glinet

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// CookieName is the cookie GL.iNet's bundled web services (e.g. AdGuard Home on :3000) accept as the admin session.
const CookieName = "Admin-Token"

// AdminUser is the only account GL.iNet's admin panel has.
const AdminUser = "root"

var (
	// ErrNotGLiNet means the address does not answer like a GL.iNet admin panel.
	ErrNotGLiNet = errors.New("这个地址不是 GL.iNet 路由器的管理后台")
	// ErrBadPassword means the router rejected the admin password.
	ErrBadPassword = errors.New("GL.iNet 登录失败：管理密码不正确")
	errSession     = errors.New("GL.iNet session rejected")
)

// APIError is an error code returned by a GL.iNet API method.
type APIError struct {
	Module, Method string
	Code           int
	Message        string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("GL.iNet %s.%s 返回错误 %d: %s", e.Module, e.Method, e.Code, e.Message)
}

// NormalizeBaseURL turns what people paste ("192.168.8.1", "http://192.168.8.1/#/clients") into the admin origin.
func NormalizeBaseURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" {
		return strings.TrimRight(s, "/")
	}
	scheme := u.Scheme
	if scheme != "https" {
		scheme = "http"
	}
	host := u.Hostname()
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if p := u.Port(); p != "" && p != "80" && p != "443" {
		host += ":" + p
	}
	return scheme + "://" + host
}

// Session is a logged-in GL.iNet admin session shared by everything that talks to the router.
// It logs in lazily and transparently logs in again when the router expires the session.
type Session struct {
	base     string
	password string
	hc       *http.Client

	mu  sync.Mutex
	sid string
}

func NewSession(baseURL, password string) *Session {
	return &Session{
		base:     NormalizeBaseURL(baseURL),
		password: password,
		hc: &http.Client{
			Timeout: 8 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig:     &tls.Config{InsecureSkipVerify: true}, // routers use self-signed certificates
				MaxIdleConnsPerHost: 4,
				IdleConnTimeout:     90 * time.Second,
			},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// Base is the admin origin, e.g. http://192.168.8.1.
func (s *Session) Base() string { return s.base }

// HTTPClient is shared so AdGuard Home requests reuse the same connection pool settings.
func (s *Session) HTTPClient() *http.Client { return s.hc }

// SID returns a valid session id, logging in if needed.
func (s *Session) SID(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sid != "" {
		return s.sid, nil
	}
	sid, err := s.login(ctx)
	if err != nil {
		return "", err
	}
	s.sid = sid
	return sid, nil
}

// Invalidate drops a rejected session unless another poll already replaced it.
func (s *Session) Invalidate(sid string) {
	s.mu.Lock()
	if s.sid == sid {
		s.sid = ""
	}
	s.mu.Unlock()
}

// Call invokes module.method and decodes the result into out (if non-nil), re-logging in once on a rejected session.
func (s *Session) Call(ctx context.Context, module, method string, params, out any) error {
	for attempt := 0; attempt < 2; attempt++ {
		sid, err := s.SID(ctx)
		if err != nil {
			return err
		}
		raw, err := s.rpc(ctx, "call", []any{sid, module, method, orEmpty(params)}, module, method)
		if errors.Is(err, errSession) {
			s.Invalidate(sid)
			continue
		}
		if err != nil {
			return err
		}
		if out != nil && len(raw) > 0 {
			return json.Unmarshal(raw, out)
		}
		return nil
	}
	return errors.New("GL.iNet 会话失效，重新登录后仍被拒绝")
}

func (s *Session) login(ctx context.Context) (string, error) {
	if s.base == "" {
		return "", errors.New("尚未配置路由器地址")
	}
	raw, err := s.rpc(ctx, "challenge", map[string]any{"username": AdminUser}, "", "challenge")
	if err != nil {
		return "", err
	}
	var ch struct {
		Salt       string `json:"salt"`
		Alg        int    `json:"alg"`
		Nonce      string `json:"nonce"`
		HashMethod string `json:"hash-method"`
	}
	if err := json.Unmarshal(raw, &ch); err != nil || ch.Nonce == "" {
		return "", ErrNotGLiNet
	}
	cipher, err := Crypt(strconv.Itoa(ch.Alg), s.password, ch.Salt)
	if err != nil {
		return "", err
	}
	var h hash.Hash
	switch ch.HashMethod {
	case "sha512":
		h = sha512.New()
	case "sha256":
		h = sha256.New()
	default:
		h = md5.New()
	}
	h.Write([]byte(AdminUser + ":" + cipher + ":" + ch.Nonce))

	raw, err = s.rpc(ctx, "login", map[string]any{"username": AdminUser, "hash": hex.EncodeToString(h.Sum(nil))}, "", "login")
	if err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) || errors.Is(err, errSession) {
			return "", ErrBadPassword
		}
		return "", err
	}
	var res struct {
		SID string `json:"sid"`
	}
	if err := json.Unmarshal(raw, &res); err != nil || res.SID == "" {
		return "", ErrBadPassword
	}
	return res.SID, nil
}

type rpcReply struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (s *Session) rpc(ctx context.Context, method string, params any, module, fn string) (json.RawMessage, error) {
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.base+"/rpc", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接路由器失败: %w", err)
	}
	defer resp.Body.Close()
	const maxReply = 8 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxReply+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxReply {
		return nil, errors.New("路由器响应超过 8 MiB")
	}
	var reply rpcReply
	if resp.StatusCode != http.StatusOK {
		return nil, ErrNotGLiNet
	}
	if err := json.Unmarshal(raw, &reply); err != nil {
		if module != "logread" {
			return nil, ErrNotGLiNet
		}
		// Some GL firmware emits literal control bytes inside JSON log strings.
		if err := json.Unmarshal(escapeLogControls(raw), &reply); err != nil {
			return nil, fmt.Errorf("无法读取路由器日志响应: %w", err)
		}
	}
	if reply.Error != nil {
		// -32000 "Access denied" is what GL returns for an expired or unknown session.
		if reply.Error.Code == -32000 || reply.Error.Code == -32002 {
			return nil, errSession
		}
		return nil, &APIError{Module: module, Method: fn, Code: reply.Error.Code, Message: reply.Error.Message}
	}
	return reply.Result, nil
}

func escapeLogControls(raw []byte) []byte {
	const hexDigits = "0123456789abcdef"
	out := make([]byte, 0, len(raw))
	inString, escaped := false, false
	for _, b := range raw {
		if inString && b < 0x20 {
			out = append(out, '\\', 'u', '0', '0', hexDigits[b>>4], hexDigits[b&15])
		} else {
			out = append(out, b)
		}
		if escaped {
			escaped = false
		} else if b == '"' {
			inString = !inString
		} else if inString && b == '\\' {
			escaped = true
		}
	}
	return out
}

func orEmpty(params any) any {
	if params == nil {
		return map[string]any{}
	}
	return params
}

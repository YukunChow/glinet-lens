package adguard

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type UpstreamConfig struct {
	Servers   []string `json:"upstream_dns"`
	Bootstrap []string `json:"bootstrap_dns"`
	Fallback  []string `json:"fallback_dns"`
	Mode      *string  `json:"upstream_mode"`
	File      string   `json:"upstream_dns_file"`
}

type UpstreamPage struct {
	Revision string         `json:"revision"`
	Data     UpstreamConfig `json:"data"`
}

// A missing field is untouched. An explicitly empty list has AdGuard's native reset/clear semantics.
type UpstreamPatch struct {
	Servers   *[]string `json:"upstream_dns,omitempty"`
	Bootstrap *[]string `json:"bootstrap_dns,omitempty"`
	Fallback  *[]string `json:"fallback_dns,omitempty"`
	Mode      *string   `json:"upstream_mode,omitempty"`
}

var ErrUpstreamsChanged = errors.New("上游配置已变化，请刷新后重试")
var ErrInvalidUpstreams = errors.New("上游配置无效")

func (c *Client) Upstreams(ctx context.Context) (UpstreamPage, error) {
	var data UpstreamConfig
	if err := c.doGet(ctx, "/control/dns_info", &data); err != nil {
		return UpstreamPage{}, err
	}
	if data.Servers == nil && data.File == "" && data.Bootstrap == nil && data.Mode == nil {
		return UpstreamPage{}, errors.New("AdGuard Home 未返回上游配置")
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return UpstreamPage{}, err
	}
	sum := sha256.Sum256(append([]byte(c.baseURL+"\x00"), raw...))
	return UpstreamPage{Revision: fmt.Sprintf("%x", sum), Data: data}, nil
}
func (c *Client) SaveUpstreams(ctx context.Context, revision string, patch UpstreamPatch) error {
	c.upstreamMu.Lock()
	defer c.upstreamMu.Unlock()
	current, err := c.Upstreams(ctx)
	if err != nil {
		return err
	}
	if current.Revision != revision {
		return ErrUpstreamsChanged
	}
	if patch.Servers != nil && current.Data.File != "" {
		return fmt.Errorf("%w：主上游由路由器上的文件管理", ErrInvalidUpstreams)
	}
	if patch.Mode != nil && (current.Data.Mode == nil || (*patch.Mode != "load_balance" && *patch.Mode != "parallel" && *patch.Mode != "fastest_addr")) {
		return fmt.Errorf("%w：不支持此选择策略", ErrInvalidUpstreams)
	}
	for _, list := range []*[]string{patch.Servers, patch.Bootstrap, patch.Fallback} {
		if list == nil {
			continue
		}
		for _, line := range *list {
			if strings.TrimSpace(line) == "" || strings.ContainsAny(line, "\r\n\x00") {
				return fmt.Errorf("%w：每行填写一个上游条目", ErrInvalidUpstreams)
			}
		}
	}
	if patch.Servers == nil && patch.Bootstrap == nil && patch.Fallback == nil && patch.Mode == nil {
		return fmt.Errorf("%w：没有待保存的修改", ErrInvalidUpstreams)
	}
	body, err := json.Marshal(patch)
	if err != nil {
		return err
	}
	_, err = c.do(ctx, http.MethodPost, "/control/dns_config", body)
	var rejected *responseError
	if errors.As(err, &rejected) && rejected.code == http.StatusBadRequest {
		return fmt.Errorf("%w：%s", ErrInvalidUpstreams, rejected.message)
	}
	return err
}

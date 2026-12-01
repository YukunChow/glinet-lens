// On-demand configuration reads and writes through the GL administration API.
package router

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

var (
	ErrInvalidChange  = errors.New("配置无效")
	ErrStaleConfig    = errors.New("路由器配置已变化，请刷新后重试")
	ErrUnknownSection = errors.New("未知的管理页面")
)

type ManagementPage struct {
	Revision string `json:"revision"`
	Data     any    `json:"data"`
}

type ManagementChange struct {
	Revision  string          `json:"revision"`
	Operation string          `json:"operation"`
	ID        string          `json:"id,omitempty"`
	IDs       []string        `json:"ids,omitempty"`
	Value     json.RawMessage `json:"value,omitempty"`
}

func invalid(msg string) error { return fmt.Errorf("%w：%s", ErrInvalidChange, msg) }

func decodeValue(raw json.RawMessage, dst any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) || d.Decode(dst) != nil || d.Decode(new(any)) != io.EOF {
		return invalid("请求字段或类型错误")
	}
	return nil
}

// Some GL methods put errors inside the JSON-RPC result.
func (c *Client) managementCall(ctx context.Context, module, method string, params, out any) error {
	var raw json.RawMessage
	if err := c.s.Call(ctx, module, method, params, &raw); err != nil {
		return err
	}
	if len(raw) > 0 && raw[0] == '{' {
		var status struct {
			Code    int    `json:"err_code"`
			Message string `json:"err_msg"`
		}
		if err := json.Unmarshal(raw, &status); err != nil {
			return err
		}
		if status.Code != 0 {
			return fmt.Errorf("路由器拒绝了 %s（%d）%s", method, status.Code, status.Message)
		}
	}
	if out == nil {
		return nil
	}
	if len(raw) == 0 || string(raw) == "null" {
		return errors.New("路由器未返回配置")
	}
	return json.Unmarshal(raw, out)
}

func (c *Client) ReadManagement(ctx context.Context, section string) (ManagementPage, error) {
	var data any
	var err error
	switch section {
	case "port-forwards", "acl":
		data, err = c.firewallRules(ctx, section)
	case "acceleration":
		data, err = c.acceleration(ctx)
	case "wifi-schedules":
		data, err = c.wifiTimers(ctx)
	case "reboot-schedule":
		var timer RebootSchedule
		err = c.managementCall(ctx, "timer", "get_reboot", nil, &timer)
		if err == nil && timer.Enable == nil {
			err = errors.New("固件未返回重启计划")
		}
		data = timer
	default:
		return ManagementPage{}, ErrUnknownSection
	}
	if err != nil {
		return ManagementPage{}, err
	}
	body, err := json.Marshal(data)
	if err != nil {
		return ManagementPage{}, err
	}
	rev := sha256.Sum256(append([]byte(c.s.Base()+"\x00"+section+"\x00"), body...))
	return ManagementPage{Revision: fmt.Sprintf("%x", rev), Data: data}, nil
}

// Re-read before writing. Two dashboards using this controller cannot overwrite one another
// with an old list or repeat a successful add after losing its response.
func (c *Client) ChangeManagement(ctx context.Context, section string, change ManagementChange) error {
	c.managementMu.Lock()
	defer c.managementMu.Unlock()
	page, err := c.ReadManagement(ctx, section)
	if err != nil {
		return err
	}
	if change.Revision != page.Revision {
		return ErrStaleConfig
	}
	switch data := page.Data.(type) {
	case FirewallRules:
		return c.changeFirewall(ctx, section, data, change)
	case Acceleration:
		enabled, err := change.enabled("save")
		if err != nil {
			return err
		}
		if enabled && len(data.Blockers) > 0 {
			return invalid("请先关闭 " + strings.Join(data.Blockers, "、"))
		}
		err = c.managementCall(ctx, "network", "set_netnat_config", map[string]any{"enable": enabled, "actype": data.Type, "wifi_reload": data.Reload}, nil)
		if err == nil {
			c.mu.Lock()
			c.cache.statusAt = time.Time{}
			c.mu.Unlock()
		}
		return err
	case RebootSchedule:
		var next RebootSchedule
		if change.Operation != "save" || decodeValue(change.Value, &next) != nil || next.Enable == nil {
			return invalid("无效的重启计划")
		}
		if !*next.Enable {
			return c.managementCall(ctx, "timer", "set_reboot", map[string]bool{"enable": false}, nil)
		}
		if !validWeek(next.Week) || !validClock(next.Hour, next.Min) {
			return invalid("请选择星期和有效的重启时间")
		}
		return c.managementCall(ctx, "timer", "set_reboot", next, nil)
	case []WiFiSchedule:
		return c.changeWiFiTimer(ctx, data, change)
	}
	return ErrUnknownSection
}

func (m ManagementChange) enabled(operation string) (bool, error) {
	var value struct {
		Enabled *bool `json:"enabled"`
	}
	if m.Operation != operation || decodeValue(m.Value, &value) != nil || value.Enabled == nil {
		return false, invalid("缺少开关状态")
	}
	return *value.Enabled, nil
}

type Acceleration struct {
	Enabled  *bool    `json:"enable"`
	Type     int      `json:"actype"`
	Reload   bool     `json:"wifi_reload"`
	Blockers []string `json:"blockers"`
}

func (c *Client) acceleration(ctx context.Context) (Acceleration, error) {
	var cfg struct {
		Acceleration
		QoS       bool     `json:"qos_enabled"`
		Conflicts []string `json:"conflict_features"`
	}
	if err := c.managementCall(ctx, "network", "get_netnat_config", nil, &cfg); err != nil {
		return Acceleration{}, err
	}
	if cfg.Enabled == nil {
		return Acceleration{}, errors.New("固件未返回加速状态")
	}
	var status struct {
		System struct {
			SQM      bool `json:"sqm_enabled"`
			Priority bool `json:"prio_enabled"`
			Content  bool `json:"content_protection_enabled"`
			Flow     bool `json:"flow_statistics_enabled"`
		} `json:"system"`
		Service []struct {
			Name   string
			Status flexBool
		} `json:"service"`
	}
	if err := c.managementCall(ctx, "system", "get_status", nil, &status); err != nil {
		return Acceleration{}, err
	}
	cfg.Blockers = []string{}
	for _, feature := range []struct {
		active bool
		name   string
	}{{cfg.QoS, "客户端限速"}, {status.System.SQM, "SQM"}, {status.System.Priority, "QoS"}, {status.System.Content, "内容保护"}, {status.System.Flow, "流量统计"}} {
		if feature.active {
			cfg.Blockers = append(cfg.Blockers, feature.name)
		}
	}
	for _, svc := range status.Service {
		if !bool(svc.Status) {
			continue
		}
		if svc.Name == "parental_control" {
			cfg.Blockers = append(cfg.Blockers, "家长控制")
		}
		if svc.Name == "mptun" && slices.Contains(cfg.Conflicts, svc.Name) {
			cfg.Blockers = append(cfg.Blockers, "AstroWarp")
		}
	}
	slices.Sort(cfg.Blockers)
	return cfg.Acceleration, nil
}

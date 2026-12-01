package router

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type RebootSchedule struct {
	Enable *bool  `json:"enable"`
	Week   []int  `json:"week,omitempty"`
	Hour   string `json:"hour,omitempty"`
	Min    string `json:"min,omitempty"`
}
type WiFiSchedule struct {
	Band    string `json:"band"`
	Guest   *int   `json:"guest"`
	Func    string `json:"func"`
	Enable  *bool  `json:"enable"`
	Week    []int  `json:"week,omitempty"`
	OnHour  string `json:"turnon_hour,omitempty"`
	OnMin   string `json:"turnon_min,omitempty"`
	OffHour string `json:"turnoff_hour,omitempty"`
	OffMin  string `json:"turnoff_min,omitempty"`
}

func (c *Client) wifiTimers(ctx context.Context) ([]WiFiSchedule, error) {
	var config map[string]json.RawMessage
	if err := c.managementCall(ctx, "timer", "get_wifi", nil, &config); err != nil {
		return nil, err
	}
	var rows []WiFiSchedule
	if err := json.Unmarshal(config["wifi"], &rows); err != nil || rows == nil {
		return nil, errors.New("固件未返回 Wi-Fi 计划")
	}
	visible := []WiFiSchedule{}
	for _, row := range rows {
		var active string
		_ = json.Unmarshal(config["wifi_func_"+strings.ToLower(row.Band)], &active)
		if row.Func == "turn_onoff" && row.Func == active && row.Guest != nil && row.Enable != nil {
			visible = append(visible, row)
		}
	}
	return visible, nil
}
func validWeek(days []int) bool {
	seen := [7]bool{}
	for _, d := range days {
		if d < 0 || d > 6 || seen[d] {
			return false
		}
		seen[d] = true
	}
	return len(days) > 0
}
func validClock(h, m string) bool {
	_, err := time.Parse("15:04", h+":"+m)
	return len(h) == 2 && len(m) == 2 && err == nil
}
func (c *Client) changeWiFiTimer(ctx context.Context, rows []WiFiSchedule, m ManagementChange) error {
	var next WiFiSchedule
	if m.Operation != "save" || decodeValue(m.Value, &next) != nil || next.Enable == nil || next.Guest == nil || next.Func != "turn_onoff" {
		return invalid("无效的 Wi-Fi 计划")
	}
	var band []WiFiSchedule
	found := false
	for _, row := range rows {
		if row.Band != next.Band {
			continue
		}
		if *row.Guest == *next.Guest {
			found = true
			if *next.Enable {
				if !validWeek(next.Week) || !validClock(next.OnHour, next.OnMin) || !validClock(next.OffHour, next.OffMin) || next.OnHour+next.OnMin == next.OffHour+next.OffMin {
					return invalid("请选择星期，并设置不同的开启与关闭时间")
				}
				row = next
			} else {
				row.Enable = next.Enable
			}
		}
		if !*row.Enable {
			row = WiFiSchedule{Band: row.Band, Guest: row.Guest, Enable: row.Enable, Func: row.Func}
		}
		band = append(band, row)
	}
	if !found {
		return invalid("该频段或访客网络未提供定时开关")
	}
	// GL updates one band at a time, carrying the companion main/guest schedule.
	return c.managementCall(ctx, "timer", "set_wifi", map[string]any{"wifi": band}, nil)
}

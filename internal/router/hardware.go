package router

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/YukunChow/glinet-lens/internal/store"
)

// Optional readings can be numbers or numeric strings. A missing or malformed
// sensor reading must not discard the rest of the system status.
func hardwareReading(raw json.RawMessage) *int64 {
	value, err := strconv.ParseInt(strings.Trim(string(raw), `"`), 10, 64)
	if err != nil || value < 0 {
		return nil
	}
	return &value
}

func (s systemStatus) storage() *store.StorageUsage {
	total, free := hardwareReading(s.System.FlashTotal), hardwareReading(s.System.FlashFree)
	if total == nil || free == nil || *total == 0 || *free > *total {
		return nil
	}
	return &store.StorageUsage{TotalBytes: *total, FreeBytes: *free}
}

// The native GL overview uses fan.get_status speed as RPM. Read it only for
// visible dashboards and share the result across all viewers.
func (c *Client) fanRPM(ctx context.Context, now time.Time, viewing bool) *int64 {
	if !viewing || !bool(c.cache.info.HardwareFeature.Fan) {
		return nil
	}
	if now.Before(c.cache.fanNext) {
		return c.cache.fanRPM
	}
	var fan struct{ Speed json.RawMessage }
	readCtx, cancel := context.WithTimeout(ctx, 600*time.Millisecond)
	defer cancel()
	c.cache.fanRPM = nil
	if err := c.s.Call(readCtx, "fan", "get_status", nil, &fan); err == nil {
		c.cache.fanRPM = hardwareReading(fan.Speed)
	}
	c.cache.fanNext = now.Add(time.Minute)
	if c.cache.fanRPM == nil {
		c.cache.fanNext = now.Add(infoRefresh)
	}
	return c.cache.fanRPM
}

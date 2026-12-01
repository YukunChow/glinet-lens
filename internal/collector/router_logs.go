package collector

import (
	"context"
	"log"
	"time"

	"github.com/YukunChow/glinet-lens/internal/router"
)

const logPollInterval = time.Minute

// A full log buffer can be several hundred KiB. Read it on its own schedule,
// including when no dashboard is open, without blocking device or DNS polls.
func (s *Service) runLogArchive(ctx context.Context) {
	ticker := time.NewTicker(logPollInterval)
	defer ticker.Stop()
	var lastClient *router.Client
	syncLogs := func(force bool) {
		cfg, err := s.store.GetSettings()
		if err != nil || !cfg.Configured() {
			lastClient = nil
			return
		}
		rt, _ := s.clients(cfg)
		if !force && rt == lastClient {
			return
		}
		lastClient = rt
		boot := rt.LogBootTime(ctx)
		var bootAt int64
		if !boot.IsZero() {
			bootAt = boot.Unix()
		}
		for _, source := range []string{"system", "kernel"} {
			entries, err := rt.ReadLogs(ctx, source, boot)
			if err == nil {
				err = s.store.ArchiveRouterLogs(ctx, rt.Session().Base(), source, bootAt, time.Now(), entries)
			}
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				log.Printf("[collector] %s log archive: %v", source, err)
				if err := s.store.RouterLogFailure(ctx, rt.Session().Base(), source, err); err != nil {
					log.Printf("[collector] log archive status: %v", err)
				}
			}
		}
	}
	scheduledPoll := func() {
		if err := s.store.PruneRouterLogs(ctx, time.Now()); err != nil && ctx.Err() == nil {
			log.Printf("[collector] log archive retention: %v", err)
		}
		syncLogs(true)
	}
	scheduledPoll()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			scheduledPoll()
		case <-s.logWake:
			syncLogs(false)
		}
	}
}

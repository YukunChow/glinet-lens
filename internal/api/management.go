package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/YukunChow/glinet-lens/internal/router"
)

func (s *Server) handleManagement(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	rt, err := s.collector.ManagementRouter()
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	section := r.PathValue("section")
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	if r.Method == http.MethodPost {
		var change router.ManagementChange
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
		d.DisallowUnknownFields()
		if d.Decode(&change) != nil || d.Decode(new(any)) != io.EOF || change.Revision == "" {
			writeErr(w, http.StatusBadRequest, "无效的配置请求")
			return
		}
		err = rt.ChangeManagement(ctx, section, change)
		if err == nil {
			if section == "acceleration" {
				s.collector.Wake()
			}
			writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
			return
		}
	} else {
		var page router.ManagementPage
		page, err = rt.ReadManagement(ctx, section)
		if err == nil {
			writeJSON(w, http.StatusOK, page)
			return
		}
	}
	code := http.StatusBadGateway
	switch {
	case errors.Is(err, router.ErrInvalidChange):
		code = http.StatusBadRequest
	case errors.Is(err, router.ErrStaleConfig):
		code = http.StatusConflict
	case errors.Is(err, router.ErrUnknownSection):
		code = http.StatusNotFound
	}
	writeErr(w, code, err.Error())
}

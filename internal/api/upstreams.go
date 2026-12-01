package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/YukunChow/glinet-lens/internal/adguard"
)

func (s *Server) handleUpstreams(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	client, err := s.collector.AdGuardClient()
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	if r.Method != http.MethodPost {
		page, err := client.Upstreams(r.Context())
		if err != nil {
			writeErr(w, http.StatusBadGateway, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, page)
		return
	}
	var change struct {
		Operation string                `json:"operation"`
		Revision  string                `json:"revision"`
		Value     adguard.UpstreamPatch `json:"value"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if d.Decode(&change) != nil || d.Decode(new(any)) != io.EOF || change.Operation != "save" || change.Revision == "" {
		writeErr(w, http.StatusBadRequest, "无效的上游修改")
		return
	}
	err = client.SaveUpstreams(r.Context(), change.Revision, change.Value)
	switch {
	case errors.Is(err, adguard.ErrUpstreamsChanged):
		writeErr(w, http.StatusConflict, err.Error())
	case errors.Is(err, adguard.ErrInvalidUpstreams):
		writeErr(w, http.StatusBadRequest, err.Error())
	case err != nil:
		writeErr(w, http.StatusBadGateway, err.Error())
	default:
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

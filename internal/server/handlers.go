package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func buildSnapshot(svc app.Service) core.APISnapshotResponse {
	snap := svc.Snapshot()
	ids := make([]string, len(snap.Downloads))
	for i, dl := range snap.Downloads {
		ids[i] = dl.ID
	}
	canDelete := svc.CanDeleteFilesBatch(ids)
	downloads := make([]core.APIDownloadView, 0, len(snap.Downloads))
	for _, dl := range snap.Downloads {
		allowed := false
		if canDelete != nil {
			allowed = canDelete[dl.ID]
		}
		downloads = append(downloads, core.APIDownloadView{
			Download:       dl,
			CanDeleteFiles: allowed,
		})
	}
	health := snap.Health
	health.Aria2Message = core.SanitizeText(health.Aria2Message)
	health.YtDlpMessage = core.SanitizeText(health.YtDlpMessage)
	health.YtDlpOutdated = core.IsYtDlpOutdated(health.YtDlpMessage, time.Now().UTC(), core.YtDlpMaxAgeDays)
	health.YtDlpLatestVersion = core.SanitizeText(health.YtDlpLatestVersion)
	health.FFmpegMessage = core.SanitizeText(health.FFmpegMessage)
	health.HistoryWarning = core.SanitizeText(health.HistoryWarning)
	return core.APISnapshotResponse{
		Downloads: downloads,
		Stats:     snap.Stats,
		Health:    health,
		Config:    maskConfig(snap.Config),
	}
}

func validJobID(id string) bool {
	return id != "" && len(id) <= maxJobIDLength && strings.TrimSpace(id) == id && core.SanitizeText(id) == id
}

type mergeCounter interface {
	ActiveMergeCount() int
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	var uptime int
	if !s.startedAt.IsZero() {
		uptime = int(time.Since(s.startedAt).Seconds())
		if uptime < 0 {
			uptime = 0
		}
	}
	var activeMerges int
	if mc, ok := s.svc.(mergeCounter); ok {
		activeMerges = mc.ActiveMergeCount()
	}
	writeJSON(w, http.StatusOK, core.APIHealthResponse{
		Status:        "ok",
		Program:       s.opts.Program,
		Version:       s.opts.Version,
		APIVersion:    APIVersion,
		AuthRequired:  s.AuthRequired(),
		Bind:          s.BoundAddr(),
		HasActiveJobs: s.svc.HasActiveJobs(),
		Pid:           s.opts.PID,
		Managed:       s.opts.Managed,
		UptimeSeconds: uptime,
		ActiveMerges:  activeMerges,
	})
}

func (s *Server) handleShutdown(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, okResponse{OK: true})
	s.requestShutdown()
}

func (s *Server) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, buildSnapshot(s.svc))
}

func (s *Server) handleThemes(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, core.Themes())
}

func (s *Server) handleClassify(w http.ResponseWriter, r *http.Request) {
	var req classifyRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	writeJSON(w, http.StatusOK, core.ClassifyInput(req.Input, req.Engine))
}

func requireMethod(method string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.Header().Set("Allow", method)
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		next(w, r)
	}
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, maskConfig(s.svc.Snapshot().Config))
	case http.MethodPut:
		s.handleUpdateConfig(w, r)
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPut)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) allowLocalPaths() bool {
	return core.IsLoopbackHost(hostFromAddr(s.BoundAddr()))
}

func (s *Server) handleUpdateConfig(w http.ResponseWriter, r *http.Request) {
	var req updateConfigRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	s.configUpdateMu.Lock()
	defer s.configUpdateMu.Unlock()
	cfg := req.Config
	currentCfg := s.svc.Snapshot().Config
	if !s.allowLocalPaths() {
		if strings.TrimSpace(cfg.DownloadDir) != strings.TrimSpace(currentCfg.DownloadDir) ||
			strings.TrimSpace(cfg.YtDlpCookiesFile) != strings.TrimSpace(currentCfg.YtDlpCookiesFile) ||
			strings.TrimSpace(cfg.ExternalRPCURL) != strings.TrimSpace(currentCfg.ExternalRPCURL) {
			writeError(w, http.StatusForbidden, "filesystem path and RPC endpoint settings cannot be modified on non-loopback servers")
			return
		}
	}
	if req.ClearExternalRPCSecret {
		cfg.ExternalRPCSecret = ""
	} else if strings.TrimSpace(cfg.ExternalRPCSecret) == "" &&
		strings.TrimSpace(cfg.ExternalRPCURL) == strings.TrimSpace(currentCfg.ExternalRPCURL) {
		cfg.ExternalRPCSecret = currentCfg.ExternalRPCSecret
	}
	if err := s.svc.UpdateConfig(cfg); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, maskConfig(s.svc.Snapshot().Config))
}

func (s *Server) handleDownloads(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleListDownloads(w, r)
	case http.MethodPost:
		s.handleAdd(w, r)
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleListDownloads(w http.ResponseWriter, r *http.Request) {
	snap := buildSnapshot(s.svc)
	statusFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	queryFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	offset := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("offset")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			offset = n
		}
	}
	limit := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}

	filtered := make([]core.APIDownloadView, 0, len(snap.Downloads))
	for _, dl := range snap.Downloads {
		if statusFilter != "" && strings.ToLower(string(dl.Status)) != statusFilter {
			continue
		}
		if queryFilter != "" {
			if !strings.Contains(strings.ToLower(dl.Title), queryFilter) &&
				!strings.Contains(strings.ToLower(dl.Source), queryFilter) &&
				!strings.Contains(strings.ToLower(dl.ID), queryFilter) {
				continue
			}
		}
		filtered = append(filtered, dl)
	}
	total := len(filtered)
	if offset >= len(filtered) {
		filtered = []core.APIDownloadView{}
	} else {
		filtered = filtered[offset:]
		if limit > 0 && limit < len(filtered) {
			filtered = filtered[:limit]
		}
	}
	writeJSON(w, http.StatusOK, core.APIDownloadsListResponse{
		Downloads: filtered,
		Total:     total,
		Offset:    offset,
		Limit:     limit,
	})
}

func (s *Server) handleGetDownload(w http.ResponseWriter, r *http.Request) {
	id, ok := s.requireJobID(w, r)
	if !ok {
		return
	}
	dl, found := s.svc.GetDownload(id)
	if !found {
		writeError(w, http.StatusNotFound, "download not found")
		return
	}
	writeJSON(w, http.StatusOK, core.APIDownloadView{
		Download:       dl,
		CanDeleteFiles: s.svc.CanDeleteFiles(id),
	})
}

func (s *Server) handleAdd(w http.ResponseWriter, r *http.Request) {
	var req core.APIAddRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	media := req.Media.MediaOptions
	if req.Media.UseAria2Downloader != nil {
		media.UseAria2Downloader = *req.Media.UseAria2Downloader
	}
	if req.Media.Subtitles != nil {
		media.Subtitles = *req.Media.Subtitles
	}
	added, err := s.svc.Add(core.AddRequest{
		Input:                 req.Input,
		Dir:                   req.Dir,
		Engine:                req.Engine,
		Media:                 media,
		Title:                 req.Title,
		TotalBytes:            req.TotalBytes,
		Format:                req.Format,
		UseAria2DownloaderSet: req.Media.UseAria2Downloader != nil,
		SubtitlesSet:          req.Media.Subtitles != nil,
		DisallowLocalPaths:    !s.allowLocalPaths(),
	})
	if added == nil {
		added = []core.Download{}
	}
	resp := core.APIAddResponse{Downloads: added}
	if err != nil {
		msg := core.SanitizeText(err.Error())
		if len(added) == 0 {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		resp.Error = msg
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleProbe(w http.ResponseWriter, r *http.Request) {
	var req core.APIProbeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	rawURL := strings.TrimSpace(req.URL)
	if rawURL == "" {
		writeError(w, http.StatusBadRequest, "url cannot be empty")
		return
	}
	result, err := s.svc.ProbeMedia(r.Context(), rawURL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	result.Title = core.SanitizeText(result.Title)
	result.Ext = core.SanitizeText(result.Ext)
	result.WebpageURL = core.SanitizeText(result.WebpageURL)
	if result.Formats == nil {
		result.Formats = []core.MediaFormat{}
	} else {
		for i := range result.Formats {
			result.Formats[i].FormatNote = core.SanitizeText(result.Formats[i].FormatNote)
			result.Formats[i].Resolution = core.SanitizeText(result.Formats[i].Resolution)
			result.Formats[i].VCodec = core.SanitizeText(result.Formats[i].VCodec)
			result.Formats[i].ACodec = core.SanitizeText(result.Formats[i].ACodec)
			result.Formats[i].Ext = core.SanitizeText(result.Formats[i].Ext)
		}
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleRefreshHealth(w http.ResponseWriter, r *http.Request) {
	s.svc.RefreshHealth()
	writeJSON(w, http.StatusOK, buildSnapshot(s.svc))
}

func (s *Server) handleUpdateYtDlp(w http.ResponseWriter, r *http.Request) {
	res, err := s.svc.UpdateYtDlp(r.Context())
	res.Message = core.SanitizeText(res.Message)
	res.Version = core.SanitizeText(res.Version)
	if err != nil && res.Message == "" {
		res.Message = core.SanitizeText(err.Error())
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleProbeDirect(w http.ResponseWriter, r *http.Request) {
	var req core.APIProbeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	rawURL := strings.TrimSpace(req.URL)
	if rawURL == "" {
		writeError(w, http.StatusBadRequest, "url cannot be empty")
		return
	}
	if err := app.CheckLocalSourceAllowed(rawURL, !s.allowLocalPaths()); err != nil {
		if errors.Is(err, app.ErrLocalPathForbidden) {
			writeError(w, http.StatusForbidden, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	result, err := s.svc.ProbeDirect(r.Context(), rawURL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	result.FileName = core.SanitizeText(result.FileName)
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) requireJobID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("id")
	if !validJobID(id) {
		writeError(w, http.StatusBadRequest, "invalid download id")
		return "", false
	}
	if !s.svc.HasDownload(id) {
		writeError(w, http.StatusNotFound, "download not found")
		return "", false
	}
	return id, true
}

func writeActionError(w http.ResponseWriter, err error) {
	if errors.Is(err, app.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeError(w, http.StatusBadRequest, err.Error())
}

func (s *Server) handleJobAction(action func(string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := s.requireJobID(w, r)
		if !ok {
			return
		}
		if err := action(id); err != nil {
			writeActionError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, okResponse{OK: true})
	}
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := s.requireJobID(w, r)
	if !ok {
		return
	}
	var req core.APIDeleteRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.DeleteFiles && !s.svc.CanDeleteFiles(id) {
		writeError(w, http.StatusForbidden, "cannot delete files for remote external aria2 job")
		return
	}
	if err := s.svc.Remove(id, req.DeleteFiles); err != nil {
		writeActionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, okResponse{OK: true})
}

func (s *Server) handleClear(w http.ResponseWriter, r *http.Request) {
	var req core.APIClearRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	var statuses []core.Status
	switch req.Scope {
	case core.ClearScopeCompleted:
		statuses = []core.Status{core.StatusCompleted}
	case core.ClearScopeFailed:
		statuses = []core.Status{core.StatusFailed, core.StatusCanceled}
	case core.ClearScopeAll:
		statuses = []core.Status{core.StatusCompleted, core.StatusFailed, core.StatusCanceled}
	default:
		writeError(w, http.StatusBadRequest, "scope must be completed, failed, or all")
		return
	}
	cleared, err := s.svc.ClearByStatus(statuses...)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, core.APIClearResponse{Cleared: cleared})
}

func (s *Server) handleRetryAll(w http.ResponseWriter, r *http.Request) {
	retried, err := s.svc.RetryAllFailed()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, core.APIRetryAllResponse{Retried: retried})
}

func (s *Server) handlePriority(w http.ResponseWriter, r *http.Request) {
	id, ok := s.requireJobID(w, r)
	if !ok {
		return
	}
	var req core.APIPriorityRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Delta != -1 && req.Delta != 1 {
		writeError(w, http.StatusBadRequest, "delta must be -1 or 1")
		return
	}
	if err := s.svc.MovePriority(id, req.Delta); err != nil {
		writeActionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, okResponse{OK: true})
}

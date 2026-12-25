package server

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/app"
	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

type errorResponse struct {
	Error string `json:"error"`
}

type healthResponse struct {
	Status       string `json:"status"`
	Program      string `json:"program"`
	Version      string `json:"version"`
	APIVersion   int    `json:"api_version"`
	AuthRequired bool   `json:"auth_required"`
	Bind         string `json:"bind"`
}

type downloadView struct {
	core.Download
	CanDeleteFiles bool `json:"can_delete_files"`
}

type configResponse struct {
	core.Config
	ExternalRPCSecretSet bool `json:"external_rpc_secret_set"`
}

type updateConfigRequest struct {
	core.Config
	ExternalRPCSecretSet   *bool `json:"external_rpc_secret_set,omitempty"`
	ClearExternalRPCSecret bool  `json:"clear_external_rpc_secret,omitempty"`
}

func maskConfig(cfg core.Config) configResponse {
	hasSecret := strings.TrimSpace(cfg.ExternalRPCSecret) != ""
	cfg.ExternalRPCSecret = ""
	return configResponse{
		Config:               cfg,
		ExternalRPCSecretSet: hasSecret,
	}
}

type snapshotResponse struct {
	Downloads []downloadView    `json:"downloads"`
	Stats     core.GlobalStats  `json:"stats"`
	Health    core.EngineHealth `json:"health"`
	Config    configResponse    `json:"config"`
}

type addMediaRequest struct {
	core.MediaOptions
	UseAria2Downloader *bool `json:"use_aria2_downloader,omitempty"`
	Subtitles          *bool `json:"subtitles,omitempty"`
}

type addRequest struct {
	Input  string          `json:"input"`
	Dir    string          `json:"dir"`
	Engine core.Engine     `json:"engine"`
	Media  addMediaRequest `json:"media"`
}

type addResponse struct {
	Downloads []core.Download `json:"downloads"`
	Error     string          `json:"error,omitempty"`
}

type probeRequest struct {
	URL string `json:"url"`
}

type classifyRequest struct {
	Input  string      `json:"input"`
	Engine core.Engine `json:"engine"`
}

type deleteRequest struct {
	DeleteFiles bool `json:"delete_files"`
}

type clearRequest struct {
	Scope string `json:"scope"`
}

type clearResponse struct {
	Cleared int `json:"cleared"`
}

type retryAllResponse struct {
	Retried int `json:"retried"`
}

type priorityRequest struct {
	Delta int `json:"delta"`
}

type okResponse struct {
	OK bool `json:"ok"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"encode response failed"}` + "\n"))
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n'))
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: core.SanitizeText(message)})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if ct := strings.TrimSpace(r.Header.Get("Content-Type")); ct != "" {
		mediaType, _, err := mime.ParseMediaType(ct)
		if err != nil || !strings.EqualFold(mediaType, "application/json") {
			writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
			return false
		}
	} else {
		writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, core.MaxBodyBytes)
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(10 * time.Second))
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return false
		}
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return false
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		writeError(w, http.StatusBadRequest, "unexpected trailing JSON data")
		return false
	}
	return true
}

func buildSnapshot(svc app.Service) snapshotResponse {
	snap := svc.Snapshot()
	downloads := make([]downloadView, 0, len(snap.Downloads))
	for _, dl := range snap.Downloads {
		downloads = append(downloads, downloadView{
			Download:       dl,
			CanDeleteFiles: svc.CanDeleteFiles(dl.ID),
		})
	}
	health := snap.Health
	health.Aria2Message = core.SanitizeText(health.Aria2Message)
	health.YtDlpMessage = core.SanitizeText(health.YtDlpMessage)
	health.YtDlpOutdated = core.IsYtDlpOutdated(health.YtDlpMessage, time.Now().UTC(), core.YtDlpMaxAgeDays)
	health.FFmpegMessage = core.SanitizeText(health.FFmpegMessage)
	health.HistoryWarning = core.SanitizeText(health.HistoryWarning)
	return snapshotResponse{
		Downloads: downloads,
		Stats:     snap.Stats,
		Health:    health,
		Config:    maskConfig(snap.Config),
	}
}

func validJobID(id string) bool {
	return id != "" && len(id) <= 128 && strings.TrimSpace(id) == id && core.SanitizeText(id) == id
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		Status:       "ok",
		Program:      s.opts.Program,
		Version:      s.opts.Version,
		APIVersion:   APIVersion,
		AuthRequired: s.AuthRequired(),
		Bind:         s.BoundAddr(),
	})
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
	return IsLoopbackHost(hostFromAddr(s.BoundAddr()))
}

func (s *Server) handleUpdateConfig(w http.ResponseWriter, r *http.Request) {
	var req updateConfigRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	cfg := req.Config
	currentCfg := s.svc.Snapshot().Config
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

func (s *Server) handleAdd(w http.ResponseWriter, r *http.Request) {
	var req addRequest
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
		UseAria2DownloaderSet: req.Media.UseAria2Downloader != nil,
		SubtitlesSet:          req.Media.Subtitles != nil,
		DisallowLocalPaths:    !s.allowLocalPaths(),
	})
	if added == nil {
		added = []core.Download{}
	}
	resp := addResponse{Downloads: added}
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
	var req probeRequest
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

func (s *Server) handleProbeDirect(w http.ResponseWriter, r *http.Request) {
	var req probeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	rawURL := strings.TrimSpace(req.URL)
	if rawURL == "" {
		writeError(w, http.StatusBadRequest, "url cannot be empty")
		return
	}
	if !s.allowLocalPaths() {
		kind, _, classErr := core.ClassifySource(rawURL, core.EngineAuto)
		if classErr == nil && (kind == core.SourceTorrentFile || kind == core.SourceMetalinkFile) {
			writeError(w, http.StatusForbidden, "local torrent and metalink paths are only allowed on loopback requests")
			return
		}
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
	var req deleteRequest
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
	var req clearRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	var statuses []core.Status
	switch req.Scope {
	case "completed":
		statuses = []core.Status{core.StatusCompleted}
	case "failed":
		statuses = []core.Status{core.StatusFailed, core.StatusCanceled}
	case "all":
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
	writeJSON(w, http.StatusOK, clearResponse{Cleared: cleared})
}

func (s *Server) handleRetryAll(w http.ResponseWriter, r *http.Request) {
	retried, err := s.svc.RetryAllFailed()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, retryAllResponse{Retried: retried})
}

func (s *Server) handlePriority(w http.ResponseWriter, r *http.Request) {
	id, ok := s.requireJobID(w, r)
	if !ok {
		return
	}
	var req priorityRequest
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

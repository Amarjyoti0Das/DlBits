// Package server exposes the OpenAPI /api/v1 HTTP/JSON and Delta SSE API
// over Unix domain sockets, loopback TCP, or TLS with Bearer token auth.
package server

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/api/gen"
	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	DefaultHost       = "127.0.0.1"
	DefaultPort       = 7654
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 5 * time.Second
	sseKeepalive      = 15 * time.Second
	sseWriteTimeout   = 10 * time.Second
)

// Options configures an API Server instance.
type Options struct {
	Program       string
	Version       string
	Addr          string
	SocketPath    string
	Token         string
	TLSCertFile   string
	TLSKeyFile    string
	TLSSelfSigned bool
	TLSStateDir   string
	Stdout        io.Writer
	OnShutdown    func()
}

// Server serves /api/v1 REST and Delta SSE endpoints.
type Server struct {
	svc        app.Service
	opts       Options
	hub        *Hub
	tokenHash  [sha256.Size]byte
	probeLimit *rateLimiter
	authLimit  *rateLimiter
	handler    http.Handler
	mu         sync.RWMutex
	boundAddr  string
	sseClients atomic.Int64
}

// New validates options and initializes the Server and its Delta SSE broadcast Hub.
func New(svc app.Service, opts Options) (*Server, error) {
	if svc == nil {
		return nil, errors.New("server requires a service")
	}
	opts.Program = core.SanitizeText(strings.TrimSpace(opts.Program))
	if opts.Program == "" {
		opts.Program = core.AppDirName
	}
	opts.Version = core.SanitizeText(strings.TrimSpace(opts.Version))
	opts.Addr = strings.TrimSpace(opts.Addr)
	opts.Token = strings.TrimSpace(opts.Token)
	if opts.Token == "" {
		tok, err := GenerateToken()
		if err != nil {
			return nil, err
		}
		opts.Token = tok
	}
	s := &Server{
		svc:        svc,
		opts:       opts,
		hub:        NewHub(svc),
		tokenHash:  sha256.Sum256([]byte(opts.Token)),
		probeLimit: newRateLimiter(30, time.Minute),
		authLimit:  newRateLimiter(60, time.Minute),
	}
	s.handler = s.buildHandler()
	return s, nil
}

// Token returns the effective Bearer token protecting this server.
func (s *Server) Token() string { return s.opts.Token }

// Handler returns the root http.Handler (useful for httptest).
func (s *Server) Handler() http.Handler { return s.handler }

// BoundAddr returns the active TCP bind address.
func (s *Server) BoundAddr() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.boundAddr != "" {
		return s.boundAddr
	}
	return s.opts.Addr
}

// SSEClientCount returns the number of currently connected SSE clients.
func (s *Server) SSEClientCount() int64 { return s.sseClients.Load() }

// Run starts the SSE hub and listens on TCP (with optional TLS) and/or Unix socket.
func (s *Server) Run(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	s.hub.Start()
	defer s.hub.Stop()

	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	httpServer := &http.Server{
		Handler:           s.handler,
		BaseContext:       func(net.Listener) context.Context { return runCtx },
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       60 * time.Second,
	}

	var listeners []net.Listener
	scheme := "http"
	if s.opts.TLSCertFile != "" && s.opts.TLSKeyFile != "" {
		cert, err := tls.LoadX509KeyPair(s.opts.TLSCertFile, s.opts.TLSKeyFile)
		if err != nil {
			return fmt.Errorf("load TLS cert: %w", err)
		}
		httpServer.TLSConfig = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
		scheme = "https"
	} else if s.opts.TLSSelfSigned {
		cert, err := LoadOrCreateSelfSignedTLS(s.opts.TLSStateDir)
		if err != nil {
			return fmt.Errorf("generate self-signed TLS cert: %w", err)
		}
		httpServer.TLSConfig = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
		scheme = "https"
	}

	if s.opts.Addr != "" {
		ln, err := net.Listen("tcp", s.opts.Addr)
		if err != nil {
			return err
		}
		addr := ln.Addr().String()
		s.mu.Lock()
		s.boundAddr = addr
		s.mu.Unlock()
		if httpServer.TLSConfig != nil {
			ln = tls.NewListener(ln, httpServer.TLSConfig)
		}
		listeners = append(listeners, ln)
		if s.opts.Stdout != nil {
			_, _ = fmt.Fprintf(s.opts.Stdout, "%s: serving on %s://%s%s\n", s.opts.Program, scheme, addr, gen.APIPrefix)
		}
	}

	if s.opts.SocketPath != "" {
		_ = os.MkdirAll(filepath.Dir(s.opts.SocketPath), 0o700)
		_ = os.Remove(s.opts.SocketPath)
		uln, err := net.Listen("unix", s.opts.SocketPath)
		if err == nil {
			_ = os.Chmod(s.opts.SocketPath, 0o600)
			listeners = append(listeners, uln)
			defer func() { _ = os.Remove(s.opts.SocketPath) }()
		}
	}

	if len(listeners) == 0 {
		return errors.New("no listeners configured")
	}

	errCh := make(chan error, len(listeners))
	for _, ln := range listeners {
		l := ln
		go func() {
			err := httpServer.Serve(l)
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				errCh <- err
			}
		}()
	}

	select {
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		_ = httpServer.Shutdown(shutCtx)
		return nil
	case err := <-errCh:
		return err
	}
}

func (s *Server) buildHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+gen.RouteHealth, s.handleHealth)
	mux.HandleFunc("POST "+gen.RouteHealthRefresh, s.handleRefreshHealth)
	mux.HandleFunc("GET "+gen.RouteThemes, s.handleThemes)
	mux.HandleFunc("POST "+gen.RouteClassify, s.handleClassify)
	mux.HandleFunc("GET "+gen.RouteConfig, s.handleGetConfig)
	mux.HandleFunc("PATCH "+gen.RouteConfig, s.handlePatchConfig)
	mux.HandleFunc("GET "+gen.RouteJobs, s.handleListJobs)
	mux.HandleFunc("POST "+gen.RouteJobs, s.handleAddJobs)
	mux.HandleFunc("GET "+gen.RouteJobs+"/{id}", s.handleGetJob)
	mux.HandleFunc("DELETE "+gen.RouteJobs+"/{id}", s.handleDeleteJob)
	mux.HandleFunc("POST "+gen.RouteJobs+"/{id}/pause", s.handleJobAction(s.svc.Pause))
	mux.HandleFunc("POST "+gen.RouteJobs+"/{id}/resume", s.handleJobAction(s.svc.Resume))
	mux.HandleFunc("POST "+gen.RouteJobs+"/{id}/cancel", s.handleJobAction(s.svc.Cancel))
	mux.HandleFunc("POST "+gen.RouteJobs+"/{id}/retry", s.handleJobAction(s.svc.Retry))
	mux.HandleFunc("POST "+gen.RouteJobs+"/{id}/priority", s.handlePriority)
	mux.HandleFunc("GET "+gen.RouteJobs+"/{id}/logs", s.handleJobLogs)
	mux.HandleFunc("POST "+gen.RouteJobsRetryAll, s.handleRetryAll)
	mux.HandleFunc("POST "+gen.RouteJobsClear, s.handleClear)
	mux.HandleFunc("POST "+gen.RouteProbeMedia, s.handleProbeMedia)
	mux.HandleFunc("POST "+gen.RouteProbeDirect, s.handleProbeDirect)
	mux.HandleFunc("POST "+gen.RouteCapture, s.handleCapture)
	mux.HandleFunc("GET "+gen.RouteEvents, s.handleEvents)
	mux.HandleFunc("POST "+gen.RouteDaemonShutdown, s.handleShutdown)
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		cfg := s.svc.Snapshot().Config
		if applyCORS(w, r, cfg.Server.CORSOrigins) {
			return
		}
		// Unix socket connections are already protected by filesystem permissions (0600).
		if r.RemoteAddr != "@" && r.RemoteAddr != "" && !strings.HasPrefix(r.RemoteAddr, "unix") {
			if !constantTimeBearerCheck(r, s.tokenHash) {
				peer := peerIP(r)
				if !s.authLimit.allow(peer) {
					writeError(w, http.StatusTooManyRequests, "too many authentication attempts")
					return
				}
				w.Header().Set("WWW-Authenticate", "Bearer")
				writeError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}

func peerIP(r *http.Request) string {
	if r.RemoteAddr == "" || r.RemoteAddr == "@" {
		return "127.0.0.1"
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func isPeerLoopback(r *http.Request) bool {
	if r.RemoteAddr == "" || r.RemoteAddr == "@" || strings.HasPrefix(r.RemoteAddr, "unix") {
		return true
	}
	return core.IsLoopbackHost(peerIP(r))
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, gen.ErrorResponse{Error: core.SanitizeText(msg)})
}

func decodeJSON(r *http.Request, out any) error {
	defer func() { _ = r.Body.Close() }()
	// Forward-compatible decoding: unknown fields are intentionally allowed for rolling upgrades.
	dec := json.NewDecoder(io.LimitReader(r.Body, core.MaxBodyBytes))
	return dec.Decode(out)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, gen.HealthResponse{
		Status:       "ok",
		Program:      s.opts.Program,
		Version:      s.opts.Version,
		APIVersion:   gen.APIVersion,
		AuthRequired: true,
		Addr:         s.BoundAddr(),
	})
}

func (s *Server) handleRefreshHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.RefreshHealth())
}

func (s *Server) handleThemes(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, core.Themes())
}

func (s *Server) handleClassify(w http.ResponseWriter, r *http.Request) {
	var req gen.ClassifyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, core.ClassifyInput(req.Input, core.Engine(req.Engine)))
}

func (s *Server) handleGetConfig(w http.ResponseWriter, _ *http.Request) {
	cfg := s.svc.Snapshot().Config
	masked, hasSecret := cfg.MaskSecrets()
	writeJSON(w, http.StatusOK, map[string]any{
		"config":                  masked,
		"external_rpc_secret_set": hasSecret,
	})
}

func (s *Server) handlePatchConfig(w http.ResponseWriter, r *http.Request) {
	var patch core.ConfigPatch
	if err := decodeJSON(r, &patch); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := s.svc.UpdateConfig(patch)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"config": updated})
}

func (s *Server) handleListJobs(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.Snapshot())
}

func (s *Server) handleGetJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	job, ok := s.svc.Job(id)
	if !ok {
		writeError(w, http.StatusNotFound, "job not found")
		return
	}
	writeJSON(w, http.StatusOK, job)
}

func (s *Server) handleAddJobs(w http.ResponseWriter, r *http.Request) {
	var req gen.AddJobsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	jobs, err := s.svc.Add(core.AddRequest{
		Input:      req.Input,
		Dir:        req.Dir,
		Engine:     core.Engine(req.Engine),
		OutputName: req.OutputName,
		Category:   req.Category,
		Media: core.MediaOptions{
			Preset:      core.MediaPreset(req.Preset),
			FormatID:    req.FormatID,
			AudioFormat: req.AudioFormat,
			CookiesFile: req.CookiesFile,
		},
		UseAria2Set:        req.UseAria2,
		SubtitlesSet:       req.Subtitles,
		PlaylistSet:        req.Playlist,
		DisallowLocalPaths: !isPeerLoopback(r),
	})
	if err != nil && len(jobs) == 0 {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	resp := map[string]any{"jobs": jobs}
	if err != nil {
		resp["error"] = core.SanitizeText(err.Error())
		writeJSON(w, http.StatusMultiStatus, resp)
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleCapture(w http.ResponseWriter, r *http.Request) {
	s.handleAddJobs(w, r)
}

func (s *Server) handleDeleteJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	delFiles := strings.EqualFold(r.URL.Query().Get("delete_files"), "true")
	err := s.svc.Delete(id, delFiles)
	if errors.Is(err, app.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": id})
}

func (s *Server) handleJobAction(fn func(string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		err := fn(id)
		if errors.Is(err, app.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

func (s *Server) handlePriority(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req gen.PriorityRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.svc.SetPriority(id, req.Delta); err != nil {
		if errors.Is(err, app.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleJobLogs(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	since, _ := strconv.ParseUint(r.URL.Query().Get("since_seq"), 10, 64)
	logs, err := s.svc.JobLogs(id, since)
	if errors.Is(err, app.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"logs": logs})
}

func (s *Server) handleRetryAll(w http.ResponseWriter, _ *http.Request) {
	n, err := s.svc.RetryAll()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, gen.CountResponse{Count: n})
}

func (s *Server) handleClear(w http.ResponseWriter, r *http.Request) {
	var req gen.ClearRequest
	_ = decodeJSON(r, &req)
	n, err := s.svc.Clear(req.Scope)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, gen.CountResponse{Count: n})
}

func (s *Server) handleProbeMedia(w http.ResponseWriter, r *http.Request) {
	if !s.probeLimit.allow(peerIP(r)) {
		writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
		return
	}
	var req gen.ProbeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.svc.ProbeMedia(r.Context(), req.URL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleProbeDirect(w http.ResponseWriter, r *http.Request) {
	if !s.probeLimit.allow(peerIP(r)) {
		writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
		return
	}
	var req gen.ProbeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.svc.ProbeDirect(r.Context(), req.URL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	s.sseClients.Add(1)
	defer s.sseClients.Add(-1)

	var lastSeq uint64
	if raw := strings.TrimSpace(r.Header.Get("Last-Event-ID")); raw != "" {
		lastSeq, _ = strconv.ParseUint(raw, 10, 64)
	}

	ch, replay, gap := s.hub.Subscribe(lastSeq)
	defer s.hub.Unsubscribe(ch)

	rc := http.NewResponseController(w)
	writeRaw := func(payload []byte) error {
		_ = rc.SetWriteDeadline(time.Now().Add(sseWriteTimeout))
		if _, err := w.Write(payload); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	if err := writeRaw([]byte("retry: 1000\n\n")); err != nil {
		return
	}

	if lastSeq == 0 || gap {
		snap := s.svc.Snapshot()
		payload, err := formatSSE(app.DeltaEvent{Seq: snap.Seq, Kind: app.DeltaSnapshot, Snapshot: &snap})
		if err != nil || writeRaw(payload) != nil {
			return
		}
	} else {
		for _, ev := range replay {
			if writeRaw(ev.payload) != nil {
				return
			}
		}
	}

	ticker := time.NewTicker(sseKeepalive)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev, open := <-ch:
			if !open {
				return
			}
			if writeRaw(ev.payload) != nil {
				return
			}
		case <-ticker.C:
			if writeRaw([]byte(": keepalive\n\n")) != nil {
				return
			}
		}
	}
}

func (s *Server) handleShutdown(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusAccepted, map[string]any{"ok": true})
	if s.opts.OnShutdown != nil {
		go func() {
			time.Sleep(50 * time.Millisecond)
			s.opts.OnShutdown()
		}()
	}
}

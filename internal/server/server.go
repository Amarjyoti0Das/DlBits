package server

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	DefaultHost          = core.DefaultHost
	DefaultPort          = core.DefaultPort
	APIVersion           = 1
	apiPrefix            = core.APIPrefix + "/"
	readHeaderTimeout    = 5 * time.Second
	shutdownTimeout      = 5 * time.Second
	maxIdleCheckInterval = 5 * time.Second
	minIdleCheckInterval = 50 * time.Millisecond
	maxTokenLength       = 256
	maxHeaderBytes       = 64 << 10
)

type Options struct {
	Program         string
	Version         string
	Addr            string
	Token           string
	Stdout          io.Writer
	Logger          *slog.Logger
	IdleTimeout     time.Duration
	AllowShutdown   bool
	AllowShellHooks bool
	Managed         bool
	PID             int
	OnReady         func(boundAddr string)
}

type Server struct {
	svc            app.Service
	opts           Options
	startedAt      time.Time
	tokenHash      [sha256.Size]byte
	handler        http.Handler
	mu             sync.RWMutex
	configUpdateMu sync.Mutex
	boundAddr      string
	sseClients     atomic.Int64
	lastActivity   atomic.Int64
	shutdownOnce   sync.Once
	shutdownCh     chan struct{}
}

func ValidateOptions(opts Options) (Options, error) {
	opts.Program = core.SanitizeText(opts.Program)
	if opts.Program == "" {
		opts.Program = core.AppDirName
	}
	opts.Version = core.SanitizeText(opts.Version)
	opts.Addr = strings.TrimSpace(opts.Addr)
	if opts.Addr == "" {
		return opts, errors.New("server address cannot be empty")
	}
	opts.Token = strings.TrimSpace(opts.Token)
	if err := validateToken(opts.Token); err != nil {
		return opts, err
	}
	if opts.Token == "" && !core.IsLoopbackHost(hostFromAddr(opts.Addr)) {
		return opts, errors.New("non-loopback bind requires --token")
	}
	return opts, nil
}

func New(svc app.Service, opts Options) (*Server, error) {
	if svc == nil {
		return nil, errors.New("server requires a service")
	}
	var err error
	opts, err = ValidateOptions(opts)
	if err != nil {
		return nil, err
	}

	s := &Server{
		svc:        svc,
		opts:       opts,
		startedAt:  time.Now(),
		shutdownCh: make(chan struct{}),
	}
	s.touchActivity()
	if opts.Token != "" {
		s.tokenHash = sha256.Sum256([]byte(opts.Token))
	}
	s.handler = s.routes()
	return s, nil
}

func (s *Server) touchActivity() {
	s.lastActivity.Store(time.Now().UnixNano())
}

func (s *Server) requestShutdown() {
	s.shutdownOnce.Do(func() {
		close(s.shutdownCh)
	})
}

func (s *Server) Handler() http.Handler {
	return s.handler
}

func (s *Server) BoundAddr() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.boundAddr != "" {
		return s.boundAddr
	}
	return s.opts.Addr
}

func (s *Server) AuthRequired() bool {
	return s.opts.Token != ""
}

func (s *Server) Run(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	listener, err := net.Listen("tcp", s.opts.Addr)
	if err != nil {
		return err
	}
	addr := listener.Addr().String()
	if s.opts.Token == "" && !core.IsLoopbackHost(hostFromAddr(addr)) {
		_ = listener.Close()
		return errors.New("non-loopback bind requires --token")
	}
	s.mu.Lock()
	s.boundAddr = addr
	s.mu.Unlock()
	s.touchActivity()
	if s.opts.OnReady != nil {
		s.opts.OnReady(addr)
	}
	if s.opts.Stdout != nil {
		_, _ = fmt.Fprintf(s.opts.Stdout, "%s: serving on http://%s%s\n", s.opts.Program, addr, core.APIPrefix)
	}
	if s.opts.Logger != nil {
		s.opts.Logger.Info("server started", "addr", addr, "version", s.opts.Version, "auth_required", s.AuthRequired())
	}

	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()
	if s.opts.IdleTimeout > 0 {
		go s.watchIdle(runCtx)
	}
	httpServer := &http.Server{
		Handler:           s.handler,
		BaseContext:       func(net.Listener) context.Context { return runCtx },
		ReadHeaderTimeout: readHeaderTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
		IdleTimeout:       idleTimeout,
	}
	httpServer.RegisterOnShutdown(cancelRun)
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- httpServer.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		return shutdownHTTPServer(httpServer, serveErr)
	case <-s.shutdownCh:
		return shutdownHTTPServer(httpServer, serveErr)
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func shutdownHTTPServer(httpServer *http.Server, serveErr <-chan error) error {
	shutCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	shutErr := httpServer.Shutdown(shutCtx)
	err := <-serveErr
	if shutErr != nil {
		return shutErr
	}
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) watchIdle(ctx context.Context) {
	interval := s.opts.IdleTimeout / 2
	if interval > maxIdleCheckInterval {
		interval = maxIdleCheckInterval
	}
	if interval < minIdleCheckInterval {
		interval = minIdleCheckInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.shutdownCh:
			return
		case <-ticker.C:
			if s.sseClients.Load() > 0 || s.svc.HasActiveJobs() {
				s.touchActivity()
				continue
			}
			idleFor := time.Since(time.Unix(0, s.lastActivity.Load()))
			if idleFor >= s.opts.IdleTimeout {
				s.requestShutdown()
				return
			}
		}
	}
}

type headerTrackingWriter struct {
	http.ResponseWriter
	wroteHeader bool
}

func (w *headerTrackingWriter) WriteHeader(code int) {
	w.wroteHeader = true
	w.ResponseWriter.WriteHeader(code)
}

func (w *headerTrackingWriter) Write(p []byte) (int, error) {
	w.wroteHeader = true
	return w.ResponseWriter.Write(p)
}

func (w *headerTrackingWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *headerTrackingWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(apiPrefix+core.RouteHealth, requireMethod(http.MethodGet, s.handleHealth))
	mux.HandleFunc(apiPrefix+core.RouteThemes, requireMethod(http.MethodGet, s.handleThemes))
	mux.HandleFunc(apiPrefix+core.RouteClassify, requireMethod(http.MethodPost, s.handleClassify))
	mux.HandleFunc(apiPrefix+core.RouteSnapshot, requireMethod(http.MethodGet, s.handleSnapshot))
	mux.HandleFunc(apiPrefix+core.RouteEvents, requireMethod(http.MethodGet, s.handleEvents))
	mux.HandleFunc(apiPrefix+core.RouteNotificationsStream, requireMethod(http.MethodGet, s.handleNotificationsStream))
	mux.HandleFunc(apiPrefix+core.RouteConfig, s.handleConfig)
	mux.HandleFunc(apiPrefix+core.RouteDownloads, s.handleDownloads)
	mux.HandleFunc(apiPrefix+core.RouteDownloads+"/{id}", requireMethod(http.MethodGet, s.handleGetDownload))
	mux.HandleFunc(apiPrefix+core.RouteHealthRefresh, requireMethod(http.MethodPost, s.handleRefreshHealth))
	mux.HandleFunc(apiPrefix+core.RouteYtdlpUpdate, requireMethod(http.MethodPost, s.handleUpdateYtDlp))
	mux.HandleFunc(apiPrefix+core.RouteProbe, requireMethod(http.MethodPost, s.handleProbe))
	mux.HandleFunc(apiPrefix+core.RouteProbeDirect, requireMethod(http.MethodPost, s.handleProbeDirect))
	mux.HandleFunc(apiPrefix+core.RouteRetryAll, requireMethod(http.MethodPost, s.handleRetryAll))
	mux.HandleFunc(apiPrefix+core.RouteClear, requireMethod(http.MethodPost, s.handleClear))
	mux.HandleFunc(apiPrefix+core.RouteDownloads+"/{id}/"+core.ActionPause, requireMethod(http.MethodPost, s.handleJobAction(s.svc.Pause)))
	mux.HandleFunc(apiPrefix+core.RouteDownloads+"/{id}/"+core.ActionResume, requireMethod(http.MethodPost, s.handleJobAction(s.svc.Resume)))
	mux.HandleFunc(apiPrefix+core.RouteDownloads+"/{id}/"+core.ActionCancel, requireMethod(http.MethodPost, s.handleJobAction(s.svc.Cancel)))
	mux.HandleFunc(apiPrefix+core.RouteDownloads+"/{id}/"+core.ActionRetry, requireMethod(http.MethodPost, s.handleJobAction(s.svc.Retry)))
	mux.HandleFunc(apiPrefix+core.RouteDownloads+"/{id}/"+core.ActionDelete, requireMethod(http.MethodPost, s.handleDelete))
	mux.HandleFunc(apiPrefix+core.RouteDownloads+"/{id}/"+core.ActionPriority, requireMethod(http.MethodPost, s.handlePriority))
	mux.HandleFunc(apiPrefix+core.RouteDownloads+"/{id}/"+core.ActionSpeedLimit, requireMethod(http.MethodPost, s.handleSpeedLimit))
	mux.HandleFunc(apiPrefix+core.RouteRules, s.handleRules)
	mux.HandleFunc(apiPrefix+core.RouteSchedules, s.handleSchedules)
	mux.HandleFunc(apiPrefix+core.RouteHooks, s.handleHooks)
	mux.HandleFunc(apiPrefix+core.RouteProbePlaylist, requireMethod(http.MethodPost, s.handleProbePlaylist))
	if s.opts.AllowShutdown {
		mux.HandleFunc(apiPrefix+core.RouteShutdown, requireMethod(http.MethodPost, s.handleShutdown))
	}
	var webUISub fs.FS
	if webUIFiles != nil {
		webUISub, _ = fs.Sub(webUIFiles, "webui")
	}
	webUI := s.webUIHandler(webUISub)
	mux.Handle("/", webUI)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tw := &headerTrackingWriter{ResponseWriter: w}
		defer func() {
			if rec := recover(); rec != nil {
				if s.opts.Logger != nil {
					s.opts.Logger.Error("http handler panic", "panic", rec, "path", r.URL.Path)
				}
				if !tw.wroteHeader {
					writeError(tw, http.StatusInternalServerError, "internal server error")
				}
			}
		}()
		w = tw
		w.Header().Set(core.HeaderXContentTypeOptions, core.ContentTypeOptionsNoSniff)
		w.Header().Set(core.HeaderCacheControl, core.CacheControlNoStore)
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		isStaticAsset := (r.Method == http.MethodGet || r.Method == http.MethodHead) && isWebUIAsset(webUISub, r.URL.Path)
		if s.opts.Token == "" {
			if !core.IsLoopbackHost(hostFromAddr(r.Host)) {
				writeError(w, http.StatusForbidden, "forbidden host")
				return
			}
			if isCrossOriginRequest(r) {
				writeError(w, http.StatusForbidden, "forbidden cross-origin request")
				return
			}
		}
		if !isStaticAsset && !s.authorized(r) {
			w.Header().Set(core.HeaderWWWAuthenticate, core.AuthSchemeBearer)
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		s.touchActivity()
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) authorized(r *http.Request) bool {
	if s.opts.Token == "" {
		return true
	}
	scheme, presented, ok := strings.Cut(strings.TrimSpace(r.Header.Get(core.HeaderAuthorization)), " ")
	if !ok || !strings.EqualFold(strings.TrimSpace(scheme), core.AuthSchemeBearer) {
		return false
	}
	gotSum := sha256.Sum256([]byte(strings.TrimSpace(presented)))
	return subtle.ConstantTimeCompare(s.tokenHash[:], gotSum[:]) == 1
}

func isCrossOriginRequest(r *http.Request) bool {
	if strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")), "cross-site") {
		return true
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return false
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return true
	}
	if !core.IsLoopbackHost(hostFromAddr(parsed.Host)) {
		return true
	}
	return !strings.EqualFold(parsed.Host, r.Host)
}

func hostFromAddr(addr string) string {
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	return strings.Trim(addr, "[]")
}

func validateToken(token string) error {
	if token == "" {
		return nil
	}
	if len(token) > maxTokenLength {
		return fmt.Errorf("token cannot exceed %d characters", maxTokenLength)
	}
	if core.HasControlRune(token) {
		return errors.New("token cannot contain control characters")
	}
	return nil
}

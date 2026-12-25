package server

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/app"
	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

const (
	DefaultHost       = "127.0.0.1"
	DefaultPort       = 7654
	APIVersion        = 1
	apiPrefix         = "/api/v1/"
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 5 * time.Second
	maxTokenLength    = 256
)

type Options struct {
	Program string
	Version string
	Addr    string
	Token   string
	Stdout  io.Writer
}

type Server struct {
	svc       app.Service
	opts      Options
	handler   http.Handler
	mu        sync.RWMutex
	boundAddr string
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
	if opts.Token == "" && !IsLoopbackHost(hostFromAddr(opts.Addr)) {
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

	s := &Server{svc: svc, opts: opts}
	s.handler = s.routes()
	return s, nil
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
	if s.opts.Token == "" && !IsLoopbackHost(hostFromAddr(addr)) {
		_ = listener.Close()
		return errors.New("non-loopback bind requires --token")
	}
	s.mu.Lock()
	s.boundAddr = addr
	s.mu.Unlock()
	if s.opts.Stdout != nil {
		_, _ = fmt.Fprintf(s.opts.Stdout, "%s: serving on http://%s/api/v1\n", s.opts.Program, addr)
	}

	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()
	httpServer := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqCtx, cancelReq := context.WithCancel(r.Context())
			stop := context.AfterFunc(runCtx, cancelReq)
			defer func() {
				stop()
				cancelReq()
			}()
			s.handler.ServeHTTP(w, r.WithContext(reqCtx))
		}),
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       60 * time.Second,
	}
	httpServer.RegisterOnShutdown(cancelRun)
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- httpServer.Serve(listener)
	}()

	select {
	case <-ctx.Done():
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
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(apiPrefix+"health", requireMethod(http.MethodGet, s.handleHealth))
	mux.HandleFunc(apiPrefix+"themes", requireMethod(http.MethodGet, s.handleThemes))
	mux.HandleFunc(apiPrefix+"classify", requireMethod(http.MethodPost, s.handleClassify))
	mux.HandleFunc(apiPrefix+"snapshot", requireMethod(http.MethodGet, s.handleSnapshot))
	mux.HandleFunc(apiPrefix+"events", requireMethod(http.MethodGet, s.handleEvents))
	mux.HandleFunc(apiPrefix+"config", s.handleConfig)
	mux.HandleFunc(apiPrefix+"downloads", requireMethod(http.MethodPost, s.handleAdd))
	mux.HandleFunc(apiPrefix+"health/refresh", requireMethod(http.MethodPost, s.handleRefreshHealth))
	mux.HandleFunc(apiPrefix+"probe", requireMethod(http.MethodPost, s.handleProbe))
	mux.HandleFunc(apiPrefix+"probe-direct", requireMethod(http.MethodPost, s.handleProbeDirect))
	mux.HandleFunc(apiPrefix+"retry-all", requireMethod(http.MethodPost, s.handleRetryAll))
	mux.HandleFunc(apiPrefix+"clear", requireMethod(http.MethodPost, s.handleClear))
	mux.HandleFunc(apiPrefix+"downloads/{id}/pause", requireMethod(http.MethodPost, s.handleJobAction(s.svc.Pause)))
	mux.HandleFunc(apiPrefix+"downloads/{id}/resume", requireMethod(http.MethodPost, s.handleJobAction(s.svc.Resume)))
	mux.HandleFunc(apiPrefix+"downloads/{id}/cancel", requireMethod(http.MethodPost, s.handleJobAction(s.svc.Cancel)))
	mux.HandleFunc(apiPrefix+"downloads/{id}/retry", requireMethod(http.MethodPost, s.handleJobAction(s.svc.Retry)))
	mux.HandleFunc(apiPrefix+"downloads/{id}/delete", requireMethod(http.MethodPost, s.handleDelete))
	mux.HandleFunc(apiPrefix+"downloads/{id}/priority", requireMethod(http.MethodPost, s.handlePriority))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if s.opts.Token == "" {
			if !IsLoopbackHost(hostFromAddr(r.Host)) {
				writeError(w, http.StatusForbidden, "forbidden host")
				return
			}
			if isCrossOriginRequest(r) {
				writeError(w, http.StatusForbidden, "forbidden cross-origin request")
				return
			}
		}
		if !s.authorized(r) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) authorized(r *http.Request) bool {
	if s.opts.Token == "" {
		return true
	}
	scheme, presented, ok := strings.Cut(strings.TrimSpace(r.Header.Get("Authorization")), " ")
	if !ok || !strings.EqualFold(strings.TrimSpace(scheme), "Bearer") {
		return false
	}
	wantSum := sha256.Sum256([]byte(s.opts.Token))
	gotSum := sha256.Sum256([]byte(strings.TrimSpace(presented)))
	return subtle.ConstantTimeCompare(wantSum[:], gotSum[:]) == 1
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
	return !IsLoopbackHost(hostFromAddr(parsed.Host))
}

func IsLoopbackHost(raw string) bool {
	return core.IsLoopbackHost(strings.Trim(strings.TrimSpace(raw), "[]"))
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
	for _, r := range token {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			return errors.New("token cannot contain control characters")
		}
	}
	return nil
}

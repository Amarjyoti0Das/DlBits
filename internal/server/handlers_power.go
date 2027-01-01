package server

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (s *Server) powerService() (app.PowerFeaturesService, bool) {
	ps, ok := s.svc.(app.PowerFeaturesService)
	return ps, ok
}

func handlePowerList[T any](
	s *Server,
	w http.ResponseWriter,
	r *http.Request,
	feature string,
	get func(app.PowerFeaturesService) []T,
	validate func(T) (int, error),
	set func(app.PowerFeaturesService, []T) error,
) {
	ps, ok := s.powerService()
	if !ok {
		writeError(w, http.StatusNotImplemented, feature+" not supported")
		return
	}
	switch r.Method {
	case http.MethodGet:
		items := get(ps)
		if items == nil {
			items = []T{}
		}
		writeJSON(w, http.StatusOK, items)
	case http.MethodPut:
		var items []T
		if !decodeJSON(w, r, &items) {
			return
		}
		for _, item := range items {
			if status, err := validate(item); err != nil {
				writeError(w, status, err.Error())
				return
			}
		}
		if err := set(ps, items); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, items)
	default:
		w.Header().Set("Allow", "GET, PUT")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleRules(w http.ResponseWriter, r *http.Request) {
	handlePowerList(
		s, w, r, "routing rules",
		func(ps app.PowerFeaturesService) []core.RoutingRule { return ps.Rules() },
		func(rule core.RoutingRule) (int, error) {
			if err := core.ValidateRoutingRule(rule); err != nil {
				return http.StatusBadRequest, err
			}
			if !s.allowLocalPaths() && strings.TrimSpace(rule.Dir) != "" {
				baseDir := s.svc.Snapshot().Config.DownloadDir
				if !app.IsPathConfinedToDir(baseDir, rule.Dir) {
					return http.StatusForbidden, errRuleDirNotConfined
				}
			}
			return 0, nil
		},
		func(ps app.PowerFeaturesService, rules []core.RoutingRule) error { return ps.SetRules(rules) },
	)
}

func (s *Server) handleSchedules(w http.ResponseWriter, r *http.Request) {
	handlePowerList(
		s, w, r, "bandwidth schedules",
		func(ps app.PowerFeaturesService) []core.BandwidthSchedule { return ps.Schedules() },
		func(sc core.BandwidthSchedule) (int, error) {
			if err := core.ValidateBandwidthSchedule(sc); err != nil {
				return http.StatusBadRequest, err
			}
			return 0, nil
		},
		func(ps app.PowerFeaturesService, scheds []core.BandwidthSchedule) error {
			return ps.SetSchedules(scheds)
		},
	)
}

func (s *Server) handleHooks(w http.ResponseWriter, r *http.Request) {
	handlePowerList(
		s, w, r, "hooks",
		func(ps app.PowerFeaturesService) []core.HookConfig { return ps.Hooks() },
		func(h core.HookConfig) (int, error) {
			if err := core.ValidateHookConfig(h); err != nil {
				return http.StatusBadRequest, err
			}
			if strings.TrimSpace(h.Command) != "" {
				if !s.allowLocalPaths() {
					return http.StatusForbidden, errShellHooksRemote
				}
				if !s.opts.AllowShellHooks {
					return http.StatusForbidden, errShellHooksFlag
				}
			}
			return 0, nil
		},
		func(ps app.PowerFeaturesService, hooks []core.HookConfig) error { return ps.SetHooks(hooks) },
	)
}

var (
	errRuleDirNotConfined = errors.New("routing rule directory must be within configured download_dir on non-loopback servers")
	errShellHooksRemote   = errors.New("shell command hooks are not allowed on non-loopback servers")
	errShellHooksFlag     = errors.New("shell command hooks require --allow-shell-hooks")
)

func (s *Server) handleSpeedLimit(w http.ResponseWriter, r *http.Request) {
	ps, ok := s.powerService()
	if !ok {
		writeError(w, http.StatusNotImplemented, "per-job speed limit not supported")
		return
	}
	id, ok := s.requireJobID(w, r)
	if !ok {
		return
	}
	var req core.APISpeedLimitRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.BytesPerSec < 0 {
		writeError(w, http.StatusBadRequest, "bytes_per_sec must be >= 0")
		return
	}
	if err := ps.SetJobSpeedLimit(id, req.BytesPerSec); err != nil {
		writeActionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, okResponse{OK: true})
}

func (s *Server) handleProbePlaylist(w http.ResponseWriter, r *http.Request) {
	ps, ok := s.powerService()
	if !ok {
		writeError(w, http.StatusNotImplemented, "playlist probing not supported")
		return
	}
	var req core.APIProbeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	target := strings.TrimSpace(req.URL)
	if target == "" {
		writeError(w, http.StatusBadRequest, "url cannot be empty")
		return
	}
	if err := app.CheckLocalSourceAllowed(target, !s.allowLocalPaths()); err != nil {
		if errors.Is(err, app.ErrLocalPathForbidden) {
			writeError(w, http.StatusForbidden, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := ps.ProbePlaylist(r.Context(), target)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

package ytdlp

import (
	"strings"
	"sync"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	probeTimeout              = 60 * time.Second
	maxProbeStdoutBytes       = 16 * 1024 * 1024
	maxProbeStderrBytes       = 8 * 1024
	signalGracePeriod         = 2 * time.Second
	scannerInitBufSize        = 64 * 1024
	scannerMaxBufSize         = 1024 * 1024
	minYtDlpJSRuntimesVersion = "2025.11.12"
)

type Runner struct {
	ytDlpBin  string
	ffmpegBin string
	aria2Bin  string

	verMu         sync.Mutex
	verCache      map[string]string
	jsOnce        sync.Once
	jsRuntime     string
	probeCache    *probeCache
	probeFlightMu sync.Mutex
	probeFlights  map[string]*probeFlight
}

type probeFlight struct {
	done chan struct{}
	res  core.ProbeResult
	err  error
}

func (r *Runner) cachedJSRuntime() string {
	r.jsOnce.Do(func() {
		r.jsRuntime = detectJSRuntime()
	})
	return r.jsRuntime
}

func ytDlpSupportsJSRuntimes(version string) bool {
	v := strings.TrimSpace(version)
	if len(v) < len(minYtDlpJSRuntimesVersion) {
		return false
	}
	parsed, err := time.Parse("2006.01.02", v[:len(minYtDlpJSRuntimesVersion)])
	if err != nil {
		return false
	}
	minDate, err := time.Parse("2006.01.02", minYtDlpJSRuntimesVersion)
	if err != nil {
		return false
	}
	return !parsed.Before(minDate)
}

func (r *Runner) cachedJSRuntimeArg() string {
	rt := r.cachedJSRuntime()
	if rt == "" {
		return ""
	}
	bin, prefixArgs, err := r.resolveYtDlp()
	if err != nil {
		return ""
	}
	ver := r.cachedVersion(r.ytdlpCacheKey(bin, prefixArgs))
	if !ytDlpSupportsJSRuntimes(ver) {
		return ""
	}
	return "--js-runtimes=" + rt
}

func NewRunner(ytDlpBin, ffmpegBin, aria2Bin string) *Runner {
	if strings.TrimSpace(ytDlpBin) == "" {
		ytDlpBin = core.YtDlpBinary
	}
	if strings.TrimSpace(ffmpegBin) == "" {
		ffmpegBin = core.FFmpegBinary
	}
	if strings.TrimSpace(aria2Bin) == "" {
		aria2Bin = core.Aria2Binary
	}
	return &Runner{
		ytDlpBin:     ytDlpBin,
		ffmpegBin:    ffmpegBin,
		aria2Bin:     aria2Bin,
		probeCache:   newProbeCache(),
		probeFlights: make(map[string]*probeFlight),
	}
}

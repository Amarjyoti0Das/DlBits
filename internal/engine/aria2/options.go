package aria2

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
)

const (
	sessionSaveIntervalSec  = "5"
	fileAllocationMode      = "none"
	btMaxPeers              = "128"
	btRequestPeerSpeedLimit = "10M"
	btTrackerConnectTimeout = "3"
	btTrackerTimeout        = "3"
	btTrackerInterval       = "30"
	dhtEntryPoint           = "router.bittorrent.com:6881"
	dhtEntryPoint6          = "router.bittorrent.com:6881"
	diskCacheSize           = "64M"
	minSplitSize            = "1M"
	httpMaxTries            = "10"
	httpRetryWaitSec        = "3"
	httpTimeoutSec          = "30"
	httpConnectTimeoutSec   = "15"
	aria2ConfPattern        = "dlbits-aria2-*.conf"
)

var defaultBtTrackers = []string{
	"udp://tracker.opentrackr.org:1337/announce",
	"udp://open.stealth.si:80/announce",
	"udp://tracker.torrent.eu.org:451/announce",
	"udp://open.demonii.com:1337/announce",
	"udp://tracker.moeking.me:6969/announce",
	"udp://explodie.org:6969/announce",
}

type globalOptionSpec struct {
	key           string
	value         func(core.Config) string
	alwaysInclude bool
	omitAtZero    bool
}

var globalOptionSpecs = []globalOptionSpec{
	{key: "dir", value: func(cfg core.Config) string { return strings.TrimSpace(cfg.DownloadDir) }},
	{key: "max-concurrent-downloads", value: func(cfg core.Config) string {
		if cfg.MaxConcurrentDownloads <= 0 {
			return ""
		}
		return strconv.Itoa(cfg.MaxConcurrentDownloads)
	}},
	{key: "split", value: func(cfg core.Config) string {
		if cfg.Aria2Split <= 0 {
			return ""
		}
		return strconv.Itoa(cfg.Aria2Split)
	}},
	{key: "max-connection-per-server", value: func(cfg core.Config) string {
		if cfg.Aria2MaxConnPerServer <= 0 {
			return ""
		}
		return strconv.Itoa(cfg.Aria2MaxConnPerServer)
	}},
	{key: "max-overall-download-limit", value: func(cfg core.Config) string {
		limit := strings.TrimSpace(cfg.GlobalDownloadLimit)
		if limit == "" {
			return "0"
		}
		return limit
	}, alwaysInclude: true, omitAtZero: true},
	{key: "max-overall-upload-limit", value: func(cfg core.Config) string {
		limit := strings.TrimSpace(cfg.GlobalUploadLimit)
		if limit == "" {
			return "0"
		}
		return limit
	}, alwaysInclude: true, omitAtZero: true},
	{key: "user-agent", value: func(cfg core.Config) string {
		return strings.TrimSpace(cfg.UserAgent)
	}, alwaysInclude: true},
	{key: "all-proxy", value: func(cfg core.Config) string {
		return strings.TrimSpace(cfg.ProxyURL)
	}, alwaysInclude: true},
}

func BuildGlobalOptions(cfg core.Config) map[string]string {
	opts := make(map[string]string, len(globalOptionSpecs))
	for _, spec := range globalOptionSpecs {
		val := spec.value(cfg)
		if spec.alwaysInclude || val != "" {
			opts[spec.key] = val
		}
	}
	return opts
}

func writeStartConf(secret, proxyURL string) (string, error) {
	if strings.ContainsAny(secret, "\r\n") {
		return "", fmt.Errorf("aria2 rpc secret contains newline")
	}
	trimmedProxy := strings.TrimSpace(proxyURL)
	if strings.ContainsAny(trimmedProxy, "\r\n") {
		return "", fmt.Errorf("aria2 proxy URL contains newline")
	}
	f, err := os.CreateTemp("", aria2ConfPattern)
	if err != nil {
		return "", err
	}
	path := f.Name()
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return "", err
	}
	var b strings.Builder
	b.WriteString("rpc-secret=" + secret + "\n")
	if trimmedProxy != "" {
		b.WriteString("all-proxy=" + trimmedProxy + "\n")
	}
	if _, err := f.WriteString(b.String()); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return "", err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return "", err
	}
	return path, nil
}

func buildStartArgs(cfg core.Config, sessionPath string, port int, confPath string) []string {
	args := []string{
		"--enable-rpc=true",
		"--rpc-listen-all=false",
		"--rpc-listen-port=" + strconv.Itoa(port),
		"--conf-path=" + confPath,
		"--continue=true",
		"--auto-file-renaming=true",
		"--content-disposition-default-utf8=true",
		"--remote-time=true",
		"--min-split-size=" + minSplitSize,
		"--max-tries=" + httpMaxTries,
		"--retry-wait=" + httpRetryWaitSec,
		"--timeout=" + httpTimeoutSec,
		"--connect-timeout=" + httpConnectTimeoutSec,
		"--seed-time=0",
		"--enable-dht=true",
		"--enable-dht6=true",
		"--enable-peer-exchange=true",
		"--bt-enable-lpd=true",
		"--follow-torrent=mem",
		"--bt-save-metadata=true",
		"--bt-load-saved-metadata=true",
		"--bt-remove-unselected-file=true",
		"--bt-max-peers=" + btMaxPeers,
		"--bt-request-peer-speed-limit=" + btRequestPeerSpeedLimit,
		"--bt-detach-seed-only=true",
		"--bt-tracker-connect-timeout=" + btTrackerConnectTimeout,
		"--bt-tracker-timeout=" + btTrackerTimeout,
		"--bt-tracker-interval=" + btTrackerInterval,
		"--bt-tracker=" + strings.Join(defaultBtTrackers, ","),
		"--file-allocation=" + fileAllocationMode,
		"--dht-entry-point=" + dhtEntryPoint,
		"--dht-entry-point6=" + dhtEntryPoint6,
		"--disk-cache=" + diskCacheSize,
		"--optimize-concurrent-downloads=true",
	}

	for _, spec := range globalOptionSpecs {
		if spec.key == "all-proxy" {
			continue
		}
		val := spec.value(cfg)
		if val == "" || (spec.omitAtZero && val == "0") {
			continue
		}
		args = append(args, "--"+spec.key+"="+val)
	}

	if certFile := procutil.SSLCertFile(); certFile != "" {
		args = append(args, "--ca-certificate="+certFile)
	}

	if sessionPath != "" {
		dhtPath := filepath.Join(filepath.Dir(sessionPath), "dht.dat")
		args = append(args,
			"--dht-file-path="+dhtPath,
			"--save-session="+sessionPath,
			"--input-file="+sessionPath,
			"--save-session-interval="+sessionSaveIntervalSec,
			"--auto-save-interval="+sessionSaveIntervalSec,
		)
	}
	return args
}

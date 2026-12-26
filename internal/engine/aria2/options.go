package aria2

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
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
	diskCacheSize           = "32M"
	minSplitSize            = "1M"
	httpMaxTries            = "10"
	httpRetryWaitSec        = "3"
	httpTimeoutSec          = "30"
	httpConnectTimeoutSec   = "15"
)

var defaultBtTrackers = []string{
	"udp://tracker.opentrackr.org:1337/announce",
	"udp://open.stealth.si:80/announce",
	"udp://tracker.torrent.eu.org:451/announce",
	"udp://open.demonii.com:1337/announce",
	"udp://tracker.moeking.me:6969/announce",
	"udp://explodie.org:6969/announce",
}

// BuildGlobalOptions maps core.Config fields to aria2 global option keys.
func BuildGlobalOptions(cfg core.Config) map[string]string {
	opts := map[string]string{
		"max-overall-download-limit": normalizeLimit(cfg.General.GlobalDownloadLimit),
		"max-overall-upload-limit":   normalizeLimit(cfg.General.GlobalUploadLimit),
		"user-agent":                 strings.TrimSpace(cfg.General.UserAgent),
		"all-proxy":                  strings.TrimSpace(cfg.General.ProxyURL),
	}
	if dir := strings.TrimSpace(cfg.General.DownloadDir); dir != "" {
		opts["dir"] = dir
	}
	if cfg.General.MaxConcurrentDownloads > 0 {
		opts["max-concurrent-downloads"] = strconv.Itoa(cfg.General.MaxConcurrentDownloads)
	}
	if cfg.Aria2.Split > 0 {
		opts["split"] = strconv.Itoa(cfg.Aria2.Split)
	}
	if cfg.Aria2.MaxConnPerServer > 0 {
		opts["max-connection-per-server"] = strconv.Itoa(cfg.Aria2.MaxConnPerServer)
	}
	if cfg.Aria2.SeedTime >= 0 {
		opts["seed-time"] = strconv.Itoa(cfg.Aria2.SeedTime)
	}
	return opts
}

func normalizeLimit(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "0"
	}
	return s
}

func writeStartConf(secret string) (string, error) {
	f, err := os.CreateTemp("", "dlbits-aria2-*.conf")
	if err != nil {
		return "", err
	}
	path := f.Name()
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return "", err
	}
	if _, err := f.WriteString("rpc-secret=" + secret + "\n"); err != nil {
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
		"--seed-time=" + strconv.Itoa(cfg.Aria2.SeedTime),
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
	}

	if dir := strings.TrimSpace(cfg.General.DownloadDir); dir != "" {
		args = append(args, "--dir="+dir)
	}
	if cfg.General.MaxConcurrentDownloads > 0 {
		args = append(args, "--max-concurrent-downloads="+strconv.Itoa(cfg.General.MaxConcurrentDownloads))
	}
	if cfg.Aria2.Split > 0 {
		args = append(args, "--split="+strconv.Itoa(cfg.Aria2.Split))
	}
	if cfg.Aria2.MaxConnPerServer > 0 {
		args = append(args, "--max-connection-per-server="+strconv.Itoa(cfg.Aria2.MaxConnPerServer))
	}
	if lim := normalizeLimit(cfg.General.GlobalDownloadLimit); lim != "0" {
		args = append(args, "--max-overall-download-limit="+lim)
	}
	if lim := normalizeLimit(cfg.General.GlobalUploadLimit); lim != "0" {
		args = append(args, "--max-overall-upload-limit="+lim)
	}
	if ua := strings.TrimSpace(cfg.General.UserAgent); ua != "" {
		args = append(args, "--user-agent="+ua)
	}
	if proxy := strings.TrimSpace(cfg.General.ProxyURL); proxy != "" {
		args = append(args, "--all-proxy="+proxy)
	}
	if certFile := strings.TrimSpace(os.Getenv("SSL_CERT_FILE")); certFile != "" {
		if info, err := os.Stat(certFile); err == nil && !info.IsDir() {
			args = append(args, "--ca-certificate="+certFile)
		}
	}
	if sessionPath != "" {
		dhtPath := filepath.Join(filepath.Dir(sessionPath), "dht.dat")
		args = append(args,
			"--dht-file-path="+dhtPath,
			"--save-session="+sessionPath,
			"--input-file="+sessionPath,
			"--save-session-interval="+sessionSaveIntervalSec,
		)
	}
	return args
}

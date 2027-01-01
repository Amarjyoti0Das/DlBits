package cli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestParseFlagsAndVersion(t *testing.T) {
	var errBuf bytes.Buffer
	opts, err := parseFlags("dlbits", []string{
		"--dir", "/tmp/downloads",
		"--config", "/tmp/config.json",
		"--rpc-url", "http://127.0.0.1/jsonrpc",
		"--rpc-secret", "s3cr3t",
		"--version",
		"https://example.com/file.bin",
		"magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567",
	}, &errBuf)
	if err != nil {
		t.Fatalf("parseFlags failed: %v", err)
	}
	if opts.Dir != "/tmp/downloads" {
		t.Fatalf("Dir = %q, want /tmp/downloads", opts.Dir)
	}
	if opts.Config != "/tmp/config.json" {
		t.Fatalf("Config = %q, want /tmp/config.json", opts.Config)
	}
	if opts.RPCURL != "http://127.0.0.1/jsonrpc" {
		t.Fatalf("RPCURL = %q, want http://127.0.0.1/jsonrpc", opts.RPCURL)
	}
	if opts.RPCSecret != "s3cr3t" {
		t.Fatalf("RPCSecret = %q, want s3cr3t", opts.RPCSecret)
	}
	if opts.AllowShellHooks {
		t.Fatal("AllowShellHooks = true by default, want false")
	}

	t.Setenv(core.EnvRPCSecret, "env-secret")
	envOpts, err := parseFlags("dlbits", []string{"--allow-shell-hooks"}, &errBuf)
	if err != nil {
		t.Fatalf("parseFlags env fallback failed: %v", err)
	}
	if envOpts.RPCSecret != "env-secret" {
		t.Fatalf("RPCSecret env fallback = %q, want env-secret", envOpts.RPCSecret)
	}
	if !envOpts.AllowShellHooks {
		t.Fatal("AllowShellHooks = false, want true")
	}
	if !opts.ShowVersion {
		t.Fatal("ShowVersion = false, want true")
	}
	if len(opts.Args) != 2 {
		t.Fatalf("len(Args) = %d, want 2 (%v)", len(opts.Args), opts.Args)
	}
	if opts.Args[0] != "https://example.com/file.bin" {
		t.Fatalf("Args[0] = %q, want https://example.com/file.bin", opts.Args[0])
	}

	errBuf.Reset()
	if _, err := parseFlags("dlbits", []string{"--does-not-exist"}, &errBuf); err == nil {
		t.Fatal("expected error for unknown flag")
	}

	var outBuf bytes.Buffer
	errBuf.Reset()
	if code := Run("dlbits", "0.1.0", []string{"--does-not-exist"}, &outBuf, &errBuf); code != 2 {
		t.Fatalf("Run unknown flag exit code = %d, want 2", code)
	}

	errBuf.Reset()
	if _, err := parseFlags("dlbits", []string{"--help"}, &errBuf); !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("expected flag.ErrHelp, got %v", err)
	}
	outBuf.Reset()
	errBuf.Reset()
	if code := Run("dlbits", "0.1.0", []string{"--help"}, &outBuf, &errBuf); code != 0 {
		t.Fatalf("Run --help exit code = %d, want 0", code)
	}

	xdgCfg := filepath.Join(t.TempDir(), "xdg-config")
	xdgData := filepath.Join(t.TempDir(), "xdg-data")
	if err := os.MkdirAll(xdgCfg, 0o700); err != nil {
		t.Fatalf("mkdir xdgCfg: %v", err)
	}
	if err := os.MkdirAll(xdgData, 0o700); err != nil {
		t.Fatalf("mkdir xdgData: %v", err)
	}
	t.Setenv("XDG_CONFIG_HOME", xdgCfg)
	t.Setenv("XDG_DATA_HOME", xdgData)

	for _, name := range []string{"dlbits", "dlb"} {
		outBuf.Reset()
		errBuf.Reset()
		if code := Run(name, "0.1.0", []string{"--version"}, &outBuf, &errBuf); code != 0 {
			t.Fatalf("Run(%q) --version exit code = %d, want 0 (stderr=%q)", name, code, errBuf.String())
		}
		if errBuf.Len() != 0 {
			t.Fatalf("unexpected stderr for %s --version: %q", name, errBuf.String())
		}
		got := outBuf.String()
		wantPrefix := name + " "
		if !strings.HasPrefix(got, wantPrefix) || !strings.HasSuffix(got, "\n") {
			t.Fatalf("version output = %q, want prefix %q and trailing LF", got, wantPrefix)
		}
		for i := 0; i < len(got); i++ {
			b := got[i]
			if b != '\n' && (b < 0x20 || b > 0x7E) {
				t.Fatalf("non-ASCII byte 0x%02x in version output %q", b, got)
			}
		}
	}

	for _, dir := range []string{xdgCfg, xdgData} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("readdir %s: %v", dir, err)
		}
		if len(entries) != 0 {
			t.Fatalf("expected zero files in %s after --version, found %d", dir, len(entries))
		}
	}
}

func TestRunErrorPathsAndHelpers(t *testing.T) {
	t.Run("corrupt explicit config exits 1", func(t *testing.T) {
		tmp := t.TempDir()
		badCfg := filepath.Join(tmp, "config.json")
		if err := os.WriteFile(badCfg, []byte("{corrupt"), 0o600); err != nil {
			t.Fatalf("write bad config: %v", err)
		}
		var outBuf, errBuf bytes.Buffer
		if code := Run("dlbits", "0.1.0", []string{"--config", badCfg}, &outBuf, &errBuf); code != 1 {
			t.Fatalf("exit code = %d, want 1 (stderr=%q)", code, errBuf.String())
		}
		if !strings.Contains(errBuf.String(), "dlbits:") {
			t.Fatalf("expected error message on stderr, got %q", errBuf.String())
		}
	})

	t.Run("empty program name defaults to dlbits", func(t *testing.T) {
		var outBuf, errBuf bytes.Buffer
		if code := Run("   ", "0.1.0", []string{"--version"}, &outBuf, &errBuf); code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
		if got := outBuf.String(); got != "dlbits 0.1.0\n" {
			t.Fatalf("output = %q, want %q", got, "dlbits 0.1.0\n")
		}
	})

	t.Run("invalid rpc-url exits 2", func(t *testing.T) {
		tmp := t.TempDir()
		t.Setenv(core.EnvXDGDataHome, tmp)
		cfgPath := filepath.Join(tmp, "config.json")
		var outBuf, errBuf bytes.Buffer
		if code := Run("dlbits", "0.1.0", []string{"--config", cfgPath, "--rpc-url", "ftp://127.0.0.1/jsonrpc"}, &outBuf, &errBuf); code != 2 {
			t.Fatalf("exit code = %d, want 2 (stderr=%q)", code, errBuf.String())
		}
		if !strings.Contains(errBuf.String(), "invalid configuration") {
			t.Fatalf("expected invalid configuration error, got %q", errBuf.String())
		}
	})

	t.Run("invalid dir with control char exits 2", func(t *testing.T) {
		tmp := t.TempDir()
		t.Setenv(core.EnvXDGDataHome, tmp)
		cfgPath := filepath.Join(tmp, "config.json")
		var outBuf, errBuf bytes.Buffer
		if code := Run("dlbits", "0.1.0", []string{"--config", cfgPath, "--dir", "/tmp/bad\x07dir"}, &outBuf, &errBuf); code != 2 {
			t.Fatalf("exit code = %d, want 2 (stderr=%q)", code, errBuf.String())
		}
		if !strings.Contains(errBuf.String(), "invalid configuration") {
			t.Fatalf("expected invalid configuration error, got %q", errBuf.String())
		}
	})

	t.Run("defaultMediaFromConfig copies defaults", func(t *testing.T) {
		cfg := core.DefaultConfig("/downloads")
		cfg.YtDlpAudioFormat = "opus"
		cfg.YtDlpSubtitles = true
		cfg.YtDlpUseAria2 = false
		cfg.YtDlpCookiesFile = "/tmp/cookies.txt"

		got := core.MediaOptionsFromConfig(cfg)
		if got.Preset != core.PresetBest {
			t.Fatalf("Preset = %q, want %q", got.Preset, core.PresetBest)
		}
		if got.AudioFormat != "opus" || !got.Subtitles || got.UseAria2Downloader || got.CookiesFile != "/tmp/cookies.txt" {
			t.Fatalf("unexpected MediaOptions: %+v", got)
		}
	})

	t.Run("internal watcher rejects empty endpoint", func(t *testing.T) {
		var errBuf bytes.Buffer
		if code := runWatchAria2("dlb", strings.NewReader("   \nsecret\n"), &errBuf); code != 2 {
			t.Fatalf("runWatchAria2 exit code = %d, want 2 (stderr=%q)", code, errBuf.String())
		}
		if !strings.Contains(errBuf.String(), "dlb: internal watcher requires RPC endpoint") {
			t.Fatalf("unexpected stderr: %q", errBuf.String())
		}
	})
}

func TestServeFlagsAndLifecycle(t *testing.T) {
	var errBuf bytes.Buffer
	opts, err := parseFlags("dlbits", []string{
		"--host", "0.0.0.0",
		"--port", "9000",
		"--token", "s3cr3t",
		"--dir", "/tmp/downloads",
	}, &errBuf)
	if err != nil {
		t.Fatalf("parseFlags failed: %v", err)
	}
	if opts.Host != "0.0.0.0" || opts.Port != 9000 || opts.Token != "s3cr3t" || opts.Dir != "/tmp/downloads" {
		t.Fatalf("unexpected serve opts: %+v", opts)
	}

	var outBuf bytes.Buffer
	errBuf.Reset()
	if code := Run("dlbits", "0.1.0", []string{"serve", "--version"}, &outBuf, &errBuf); code != 0 {
		t.Fatalf("serve --version exit code = %d (stderr=%q)", code, errBuf.String())
	}
	if outBuf.String() != "dlbits 0.1.0\n" {
		t.Fatalf("serve --version output = %q", outBuf.String())
	}
	errBuf.Reset()
	if code := Run("dlbits", "0.1.0", []string{"serve", "--help"}, &outBuf, &errBuf); code != 0 {
		t.Fatalf("serve --help exit code = %d", code)
	}

	errBuf.Reset()
	if code := Run("dlbits", "0.1.0", []string{"--port", "9000"}, &outBuf, &errBuf); code != 2 {
		t.Fatalf("TUI with --port exit code = %d, want 2", code)
	}
	if !strings.Contains(errBuf.String(), "require the serve subcommand") {
		t.Fatalf("unexpected stderr: %q", errBuf.String())
	}

	errBuf.Reset()
	if code := Run("dlbits", "0.1.0", []string{"daemon"}, &outBuf, &errBuf); code != 2 {
		t.Fatalf("daemon without subcommand exit code = %d, want 2", code)
	}
	errBuf.Reset()
	if code := Run("dlbits", "0.1.0", []string{"daemon", "bogus"}, &outBuf, &errBuf); code != 2 {
		t.Fatalf("daemon unknown subcommand exit code = %d, want 2", code)
	}

	tmp := t.TempDir()
	t.Setenv(core.EnvXDGDataHome, tmp)
	cfgPath := filepath.Join(tmp, "config.json")
	errBuf.Reset()
	if code := Run("dlbits", "0.1.0", []string{"serve", "--config", cfgPath, "--host", "0.0.0.0", "--port", "9000"}, &outBuf, &errBuf); code != 2 {
		t.Fatalf("non-loopback serve without token exit code = %d, want 2 (stderr=%q)", code, errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "requires --token") {
		t.Fatalf("unexpected stderr: %q", errBuf.String())
	}

	errBuf.Reset()
	if code := Run("dlbits", "0.1.0", []string{"serve", "--config", cfgPath, "https://example.com/a.bin"}, &outBuf, &errBuf); code != 2 {
		t.Fatalf("serve with positional arg exit code = %d, want 2", code)
	}

	var out syncBuffer
	serveCtx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() {
		done <- startServe(serveCtx, "dlbits", "0.1.0", cliOptions{
			Config: cfgPath,
			Host:   "127.0.0.1",
			Port:   0,
		}, &out, &errBuf)
	}()

	var addr string
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		line := strings.TrimSpace(out.String())
		if line != "" {
			parts := strings.Fields(line)
			if len(parts) >= 4 && strings.HasPrefix(parts[3], "http://") {
				addr = parts[3]
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if addr == "" {
		cancel()
		<-done
		t.Fatalf("serve did not print bind address: %q (stderr=%q)", out.String(), errBuf.String())
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(strings.TrimSuffix(addr, core.APIPrefix) + core.APIPrefix + "/" + core.RouteHealth)
	if err != nil {
		cancel()
		<-done
		t.Fatalf("GET health: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		cancel()
		<-done
		t.Fatalf("GET health status = %d, want 200", resp.StatusCode)
	}

	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("startServe exit code = %d, want 0 (stderr=%q)", code, errBuf.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("startServe did not shut down")
	}
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

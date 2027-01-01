package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	maxConcurrentHooks      = 8
	maxWebhookResponseDrain = 64 * 1024
)

func (m *Manager) SetAllowShellHooks(allow bool) {
	m.mu.Lock()
	m.hookRun.allowShellHooks = allow
	m.mu.Unlock()
}

func (m *Manager) hookSemaphore() chan struct{} {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.hookRun.sem == nil {
		m.hookRun.sem = make(chan struct{}, maxConcurrentHooks)
	}
	return m.hookRun.sem
}

func isBlockedWebhookIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

func (m *Manager) sharedWebhookClient() *http.Client {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.hookRun.webhookClient == nil {
		m.hookRun.webhookClient = newSafeWebhookClient(30 * time.Second)
	}
	return m.hookRun.webhookClient
}

func newSafeWebhookClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: timeout}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			if ip := net.ParseIP(host); ip != nil {
				if isBlockedWebhookIP(ip) {
					return nil, fmt.Errorf("webhook target IP %s is blocked", ip.String())
				}
				return dialer.DialContext(ctx, network, addr)
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			if len(ips) == 0 {
				return nil, fmt.Errorf("webhook host %q did not resolve", host)
			}
			for _, ipAddr := range ips {
				if isBlockedWebhookIP(ipAddr.IP) {
					return nil, fmt.Errorf("webhook target IP %s is blocked", ipAddr.IP.String())
				}
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
		},
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

type pendingHook struct {
	event    core.HookEvent
	download core.Download
}

func (m *Manager) flushPendingHooks() {
	m.mu.Lock()
	pending := m.hookRun.pending
	m.hookRun.pending = nil
	m.mu.Unlock()
	for _, h := range pending {
		m.fireHooks(h.event, h.download)
	}
}

func (m *Manager) fireHooks(event core.HookEvent, dl core.Download) {
	hooks := m.Hooks()
	if len(hooks) == 0 {
		return
	}
	payloadBytes, err := json.Marshal(core.HookPayload{
		Event:    event,
		Download: core.CloneDownload(dl),
	})
	if err != nil {
		return
	}
	sem := m.hookSemaphore()
	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return
	}
	baseCtx := m.loopCtx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	var spawned []core.HookConfig
	for _, h := range hooks {
		if !h.Enabled || h.Event != event {
			continue
		}
		select {
		case sem <- struct{}{}:
			m.wg.Add(1)
			spawned = append(spawned, h)
		default:
			continue
		}
	}
	m.mu.Unlock()
	for _, h := range spawned {
		hook := h
		go func() {
			defer m.wg.Done()
			defer func() { <-sem }()
			m.runSingleHook(baseCtx, hook, payloadBytes)
		}()
	}
}

func (m *Manager) runSingleHook(baseCtx context.Context, h core.HookConfig, payload []byte) {
	timeout := time.Duration(h.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(baseCtx, timeout)
	defer cancel()

	m.mu.Lock()
	allowShell := m.hookRun.allowShellHooks
	m.mu.Unlock()

	if cmdStr := strings.TrimSpace(h.Command); cmdStr != "" && allowShell {
		var cmd *exec.Cmd
		if runtime.GOOS == "windows" {
			cmd = exec.CommandContext(ctx, "cmd", "/C", cmdStr)
		} else {
			cmd = exec.CommandContext(ctx, "sh", "-c", cmdStr)
		}
		cmd.Stdin = bytes.NewReader(payload)
		_ = cmd.Run()
	}

	if wh := strings.TrimSpace(h.WebhookURL); wh != "" {
		if err := core.ValidateWebhookURL(wh); err != nil {
			return
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, wh, bytes.NewReader(payload))
		if err != nil {
			return
		}
		req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
		resp, err := m.sharedWebhookClient().Do(req)
		if err == nil {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxWebhookResponseDrain))
			_ = resp.Body.Close()
		}
	}
}

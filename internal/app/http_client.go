package app

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const maxHTTPRedirects = 5

func newProxiedHTTPClient(timeout time.Duration, proxyRaw string) (*http.Client, *http.Transport, error) {
	var transport *http.Transport
	if base, ok := http.DefaultTransport.(*http.Transport); ok && base != nil {
		transport = base.Clone()
	} else {
		transport = &http.Transport{}
	}
	if trimmed := strings.TrimSpace(proxyRaw); trimmed != "" {
		proxyURL, err := core.ParseProxyURL(trimmed)
		if err != nil {
			transport.CloseIdleConnections()
			return nil, nil, fmt.Errorf("invalid proxy URL %q: %w", core.SanitizeText(trimmed), err)
		}
		transport.Proxy = http.ProxyURL(proxyURL)
	}
	client := &http.Client{
		Transport:     transport,
		Timeout:       timeout,
		CheckRedirect: checkRedirectHTTP,
	}
	return client, transport, nil
}

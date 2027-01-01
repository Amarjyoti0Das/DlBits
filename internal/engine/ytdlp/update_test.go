package ytdlp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckLatestVersionFromURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead {
			t.Errorf("expected HEAD request, got %s", r.Method)
		}
		w.Header().Set("Location", "https://github.com/yt-dlp/yt-dlp/releases/tag/2026.01.15")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()

	ver, err := checkLatestVersionFromURL(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ver != "2026.01.15" {
		t.Fatalf("got version %q, want %q", ver, "2026.01.15")
	}
}

func TestCheckLatestVersionFromURLErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	if _, err := checkLatestVersionFromURL(context.Background(), srv.URL); err == nil {
		t.Fatal("expected error for non-redirect response")
	}
}

func TestClassifyUpdateOutput(t *testing.T) {
	cases := []struct {
		name        string
		output      string
		runErr      error
		wantUpdated bool
		wantMsg     string
		wantErr     bool
	}{
		{
			name:        "already up to date",
			output:      "Latest version: stable@2026.01.15 from yt-dlp/yt-dlp\nyt-dlp is up to date (stable@2026.01.15 from yt-dlp/yt-dlp)",
			wantUpdated: false,
			wantMsg:     ytDlpAlreadyUpToDate,
		},
		{
			name:        "updated",
			output:      "Current version: stable@2025.12.01\nLatest version: stable@2026.01.15\nUpdated yt-dlp to stable@2026.01.15 from yt-dlp/yt-dlp",
			wantUpdated: true,
			wantMsg:     "Updated yt-dlp to stable@2026.01.15 from yt-dlp/yt-dlp",
		},
		{
			name:        "package manager managed",
			output:      "ERROR: You installed yt-dlp with pip or using the wheel from PyPi; Use that to update",
			runErr:      errors.New("exit status 1"),
			wantUpdated: false,
			wantMsg:     ytDlpManagedByPkgMsg,
			wantErr:     false,
		},
		{
			name:        "permission denied",
			output:      "ERROR: Permission denied writing /usr/bin/yt-dlp",
			runErr:      errors.New("exit status 1"),
			wantUpdated: false,
			wantMsg:     ytDlpManagedByPkgMsg,
			wantErr:     false,
		},
		{
			name:        "generic failure",
			output:      "ERROR: network unreachable",
			runErr:      errors.New("exit status 1"),
			wantUpdated: false,
			wantMsg:     ytDlpUpdateFailedLabel + ": ERROR: network unreachable",
			wantErr:     true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			updated, msg, err := classifyUpdateOutput(tc.output, tc.runErr)
			if updated != tc.wantUpdated {
				t.Errorf("updated = %v, want %v", updated, tc.wantUpdated)
			}
			if msg != tc.wantMsg {
				t.Errorf("msg = %q, want %q", msg, tc.wantMsg)
			}
			if (err != nil) != tc.wantErr {
				t.Errorf("err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

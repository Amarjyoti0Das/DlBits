package core

import (
	"strings"
	"testing"
)

func TestClassifySource(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		override Engine
		kind     SourceKind
		engine   Engine
		wantErr  bool
	}{
		{name: "empty rejected", input: "   ", wantErr: true},
		{name: "control char rejected", input: "https://example.com/a\x00b", wantErr: true},
		{name: "del char rejected", input: "https://example.com/a\x7fb", wantErr: true},
		{name: "c1 control rune rejected", input: "https://example.com/a\u0085b", wantErr: true},
		{name: "newline char rejected", input: "https://example.com/a\nb", wantErr: true},
		{name: "invalid override rejected", input: "https://example.com/a.zip", override: Engine("bogus"), wantErr: true},
		{name: "magnet", input: "magnet:?xt=urn:btih:0123456789abcdef", kind: SourceMagnet, engine: EngineAria2},
		{name: "magnet uppercase", input: "MAGNET:?xt=urn:btih:0123456789abcdef", kind: SourceMagnet, engine: EngineAria2},
		{name: "magnet forced ytdlp rejected", input: "magnet:?xt=urn:btih:abc", override: EngineYtDlp, wantErr: true},
		{name: "magnet without query rejected", input: "magnet:foo", wantErr: true},
		{name: "torrent file", input: "/tmp/ubuntu.TORRENT", kind: SourceTorrentFile, engine: EngineAria2},
		{name: "torrent file forced ytdlp rejected", input: "/tmp/ubuntu.torrent", override: EngineYtDlp, wantErr: true},
		{name: "meta4 file", input: "/tmp/dist.meta4", kind: SourceMetalinkFile, engine: EngineAria2},
		{name: "metalink file", input: "/tmp/dist.METALINK", kind: SourceMetalinkFile, engine: EngineAria2},
		{name: "metalink forced ytdlp rejected", input: "/tmp/dist.metalink", override: EngineYtDlp, wantErr: true},
		{name: "direct iso url", input: "https://mirror.example.com/linux.iso", kind: SourceHTTP, engine: EngineAria2},
		{name: "direct tar.gz url", input: "https://mirror.example.com/app.tar.gz", kind: SourceHTTP, engine: EngineAria2},
		{name: "direct torrent url", input: "https://mirror.example.com/linux.torrent", kind: SourceHTTP, engine: EngineAria2},
		{name: "direct metalink url", input: "https://mirror.example.com/linux.meta4", kind: SourceHTTP, engine: EngineAria2},
		{name: "direct zip on media domain stays aria2", input: "https://www.youtube.com/files/tool.zip", kind: SourceHTTP, engine: EngineAria2},
		{name: "ftp url", input: "ftp://ftp.example.com/pub/archive.tar.xz", kind: SourceHTTP, engine: EngineAria2},
		{name: "ftp media domain stays aria2", input: "ftp://vimeo.com/12345", kind: SourceHTTP, engine: EngineAria2},
		{name: "ftp forced ytdlp rejected", input: "ftp://ftp.example.com/pub/video", override: EngineYtDlp, wantErr: true},
		{name: "youtube url", input: "https://www.youtube.com/watch?v=dQw4w9WgXcQ", kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "youtu.be url", input: "https://youtu.be/dQw4w9WgXcQ", kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "music youtube url", input: "https://music.youtube.com/watch?v=abc", kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "vimeo subdomain", input: "https://player.vimeo.com/video/12345", kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "reddit video", input: "https://v.redd.it/abcdef", kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "lookalike domain not media", input: "https://notyoutube.com/watch?v=123", kind: SourceHTTP, engine: EngineAria2},
		{name: "generic http url", input: "https://example.com/download?id=42", kind: SourceHTTP, engine: EngineAria2},
		{name: "generic http forced ytdlp", input: "https://example.com/watch", override: EngineYtDlp, kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "media url forced aria2", input: "https://www.youtube.com/watch?v=abc", override: EngineAria2, kind: SourceHTTP, engine: EngineAria2},
		{name: "http missing host rejected", input: "https://", wantErr: true},
		{name: "javascript scheme rejected", input: "javascript:alert(1)", wantErr: true},
		{name: "file scheme rejected", input: "file:///tmp/a.torrent", wantErr: true},
		{name: "data scheme rejected", input: "data:text/plain,hello", wantErr: true},
		{name: "plain text rejected", input: "not a url or torrent", wantErr: true},
		{name: "auto override works", input: "https://vimeo.com/123", override: EngineAuto, kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "trimmed input works", input: "  https://twitch.tv/channel  ", kind: SourceMediaURL, engine: EngineYtDlp},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			kind, engine, err := ClassifySource(tc.input, tc.override)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q (override=%q), got kind=%q engine=%q", tc.input, tc.override, kind, engine)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if kind != tc.kind || engine != tc.engine {
				t.Fatalf("got (%q, %q), want (%q, %q)", kind, engine, tc.kind, tc.engine)
			}
		})
	}
}

func TestClassifyBareExtensionsAndProbeWebpageSanitize(t *testing.T) {
	if _, _, err := ClassifySource(".torrent", EngineAuto); err == nil {
		t.Fatalf("expected bare .torrent to be rejected")
	}
	if _, _, err := ClassifySource("/tmp/.meta4", EngineAuto); err == nil {
		t.Fatalf("expected bare .meta4 to be rejected")
	}
	res, err := ParseYtDlpProbeJSON([]byte(`{"title":"ok","webpage_url":"https://example.com\r\n\u001b[31mbad"}`))
	if err != nil {
		t.Fatalf("unexpected probe error: %v", err)
	}
	if strings.ContainsAny(res.WebpageURL, "\r\n\x1b") {
		t.Fatalf("expected sanitized WebpageURL, got %q", res.WebpageURL)
	}
}

func TestClassifyInput(t *testing.T) {
	single := ClassifyInput("https://example.com/file.zip", EngineAuto)
	if !single.Valid || single.IsBatch || single.Engine != EngineAria2 || single.SuggestedName != "file.zip" {
		t.Fatalf("unexpected single classify result: %+v", single)
	}
	batch := ClassifyInput("https://example.com/a.zip\nhttps://example.com/b.zip", EngineAuto)
	if !batch.Valid || !batch.IsBatch || len(batch.Items) != 2 {
		t.Fatalf("unexpected batch classify result: %+v", batch)
	}
	if ClassifyInput("   \n  ", EngineAuto).Valid {
		t.Fatalf("expected empty input invalid")
	}
}

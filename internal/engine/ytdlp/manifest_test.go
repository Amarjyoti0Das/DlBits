package ytdlp

import (
	"errors"
	"testing"
)

func TestParseHLSManifestVOD(t *testing.T) {
	body := `#EXTM3U
#EXT-X-VERSION:7
#EXT-X-MAP:URI="init.mp4"
#EXT-X-KEY:METHOD=NONE
#EXTINF:4.0,
seg-001.m4s
#EXTINF:4.0,
https://cdn.example.com/abs/seg-002.m4s
#EXT-X-ENDLIST
`
	m, err := ParseHLSManifest("https://example.com/video/index.m3u8", []byte(body))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.IsLive {
		t.Fatal("expected VOD manifest (IsLive=false)")
	}
	if m.InitSegmentURL != "https://example.com/video/init.mp4" {
		t.Fatalf("unexpected init URL: %q", m.InitSegmentURL)
	}
	if len(m.SegmentURLs) != 2 {
		t.Fatalf("expected 2 segments, got %d", len(m.SegmentURLs))
	}
	if m.SegmentURLs[0] != "https://example.com/video/seg-001.m4s" {
		t.Fatalf("unexpected seg 0: %q", m.SegmentURLs[0])
	}
	if m.SegmentURLs[1] != "https://cdn.example.com/abs/seg-002.m4s" {
		t.Fatalf("unexpected seg 1: %q", m.SegmentURLs[1])
	}
}

func TestParseHLSManifestErrors(t *testing.T) {
	cases := []struct {
		name string
		base string
		body string
		want error
	}{
		{
			name: "encrypted AES-128",
			base: "https://example.com/a.m3u8",
			body: "#EXTM3U\n#EXT-X-KEY:METHOD=AES-128,URI=\"k.key\"\n#EXTINF:2,\nseg.ts\n",
			want: ErrManifestDRM,
		},
		{
			name: "master playlist",
			base: "https://example.com/master.m3u8",
			body: "#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=800000\nlow.m3u8\n",
			want: ErrManifestMaster,
		},
		{
			name: "empty playlist",
			base: "https://example.com/empty.m3u8",
			body: "#EXTM3U\n#EXT-X-ENDLIST\n",
			want: ErrManifestEmpty,
		},
		{
			name: "missing header",
			base: "https://example.com/bad.m3u8",
			body: "seg-1.ts\n",
			want: ErrManifestInvalid,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseHLSManifest(tc.base, []byte(tc.body))
			if !errors.Is(err, tc.want) {
				t.Fatalf("got err=%v, want %v", err, tc.want)
			}
		})
	}
}

package core

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestParseBatchLines(t *testing.T) {
	raw := strings.Join([]string{
		"",
		"   # comment line",
		"https://example.com/a.iso\r",
		"  https://example.com/b.iso  ",
		"#another comment",
		"https://example.com/a.iso",
		"   ",
		"magnet:?xt=urn:btih:123",
	}, "\n")

	got := ParseBatchLines(raw)
	want := []string{
		"https://example.com/a.iso",
		"https://example.com/b.iso",
		"magnet:?xt=urn:btih:123",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d lines (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("index %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

func TestParseAria2SizesAndETA(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{in: "1.5MiB", want: 1572864},
		{in: "0B", want: 0},
		{in: "2GiB", want: 2 << 30},
		{in: "10MB", want: 10000000},
		{in: "10Mb", want: 0},
		{in: "-1KiB", want: 0},
		{in: "999999999999999999999999TiB", want: math.MaxInt64},
		{in: "", want: 0},
	}
	for _, tc := range cases {
		if got := parseHumanBytes(tc.in); got != tc.want {
			t.Errorf("parseHumanBytes(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}

	etaCases := []struct {
		in   string
		want time.Duration
	}{
		{in: "1h2m3s", want: time.Hour + 2*time.Minute + 3*time.Second},
		{in: "2d", want: 48 * time.Hour},
		{in: "0s", want: 0},
		{in: "10x", want: 0},
		{in: "1m30", want: 0},
		{in: "999999999999999999999s", want: 9223372036 * time.Second},
	}
	for _, tc := range etaCases {
		if got := parseAria2ETA(tc.in); got != tc.want {
			t.Errorf("parseAria2ETA(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestParseYtDlpProgressLine(t *testing.T) {
	line := "DLBITS|downloading|524288|NA|1048576.4|262144.2|2.0|1|5|Song | Live \u2014 Mix \x1b[31mHD\x1b[0m"
	p, ok := ParseYtDlpProgressLine(line)
	if !ok {
		t.Fatalf("expected valid progress line")
	}
	if p.Status != "downloading" {
		t.Fatalf("status = %q, want downloading", p.Status)
	}
	if p.DownloadedBytes != 524288 {
		t.Fatalf("downloaded = %d, want 524288", p.DownloadedBytes)
	}
	if p.TotalBytes != 1048576 {
		t.Fatalf("total = %d, want 1048576", p.TotalBytes)
	}
	if p.Speed != 262144 {
		t.Fatalf("speed = %d, want 262144", p.Speed)
	}
	if p.ETA != 2*time.Second {
		t.Fatalf("eta = %v, want 2s", p.ETA)
	}
	if p.PlaylistIndex != 1 || p.PlaylistCount != 5 {
		t.Fatalf("playlist = %d/%d, want 1/5", p.PlaylistIndex, p.PlaylistCount)
	}
	if p.Title != "Song | Live - Mix HD" {
		t.Fatalf("title = %q, want %q", p.Title, "Song | Live - Mix HD")
	}
	if math.Abs(p.Progress-50.0) > 0.1 {
		t.Fatalf("progress = %f, want ~50.0", p.Progress)
	}

	overflow := "DLBITS|downloading|200|100|300|None|NA|NA|None|Clip"
	p2, ok := ParseYtDlpProgressLine(overflow)
	if !ok {
		t.Fatalf("expected valid progress line with total > 0")
	}
	if p2.TotalBytes != 100 {
		t.Fatalf("expected explicit total 100 to beat estimate 300, got %d", p2.TotalBytes)
	}
	if p2.Progress != 99.9 {
		t.Fatalf("expected downloading progress capped at 99.9, got %f", p2.Progress)
	}
	finished := "DLBITS|finished|200|100|300|None|NA|NA|None|Clip"
	p3, ok := ParseYtDlpProgressLine(finished)
	if !ok {
		t.Fatalf("expected valid finished progress line")
	}
	if p3.Progress != 100 {
		t.Fatalf("expected finished progress clamped to 100, got %f", p3.Progress)
	}
	if p2.ETA != 0 || p2.Speed != 0 || p2.PlaylistIndex != 0 || p2.PlaylistCount != 0 {
		t.Fatalf("expected NA/None fields to parse as zero, got %+v", p2)
	}

	if _, ok := ParseYtDlpProgressLine("random log line"); ok {
		t.Fatalf("expected false for unrelated line")
	}
	if _, ok := ParseYtDlpProgressLine("DLBITS|downloading|1|2"); ok {
		t.Fatalf("expected false for short line")
	}

	aria1, ok := ParseYtDlpProgressLine("[#2fb0c5 16KiB/218KiB(7%) CN:1 DL:15KiB ETA:13s]")
	if !ok {
		t.Fatalf("expected valid aria2c progress line")
	}
	if aria1.Status != "downloading" {
		t.Fatalf("aria1 status = %q, want downloading", aria1.Status)
	}
	if aria1.DownloadedBytes != 16*1024 || aria1.TotalBytes != 218*1024 {
		t.Fatalf("aria1 bytes = %d/%d, want %d/%d", aria1.DownloadedBytes, aria1.TotalBytes, 16*1024, 218*1024)
	}
	if aria1.Speed != 15*1024 {
		t.Fatalf("aria1 speed = %d, want %d", aria1.Speed, 15*1024)
	}
	if aria1.ETA != 13*time.Second {
		t.Fatalf("aria1 eta = %v, want 13s", aria1.ETA)
	}
	wantAria1Pct := (float64(16*1024) / float64(218*1024)) * 100.0
	if math.Abs(aria1.Progress-wantAria1Pct) > 0.01 {
		t.Fatalf("aria1 progress = %f, want %f", aria1.Progress, wantAria1Pct)
	}

	aria2, ok := ParseYtDlpProgressLine("[#6f1e2c 240KiB/246KiB(97%) CN:1 DL:25KiB]")
	if !ok {
		t.Fatalf("expected valid aria2c progress line without ETA")
	}
	if aria2.DownloadedBytes != 240*1024 || aria2.TotalBytes != 246*1024 || aria2.Speed != 25*1024 || aria2.ETA != 0 {
		t.Fatalf("unexpected aria2 progress: %+v", aria2)
	}

	aria3, ok := ParseYtDlpProgressLine("[#abc123 1.5MiB/10MiB(15%) CN:8 DL:512KiB ETA:1m20s]")
	if !ok {
		t.Fatalf("expected valid aria2c MiB/duration progress line")
	}
	if aria3.DownloadedBytes != 1572864 || aria3.TotalBytes != 10*1024*1024 {
		t.Fatalf("aria3 bytes = %d/%d, want %d/%d", aria3.DownloadedBytes, aria3.TotalBytes, 1572864, 10*1024*1024)
	}
	if aria3.Speed != 512*1024 || aria3.ETA != 80*time.Second {
		t.Fatalf("aria3 speed/eta = %d/%v, want %d/1m20s", aria3.Speed, aria3.ETA, 512*1024)
	}
	if math.Abs(aria3.Progress-15.0) > 0.01 {
		t.Fatalf("aria3 progress = %f, want 15.0", aria3.Progress)
	}

	if _, ok := ParseYtDlpProgressLine("[download] Destination: video.mp4"); ok {
		t.Fatalf("expected false for download destination line")
	}
	if _, ok := ParseYtDlpProgressLine("[#abc123]"); ok {
		t.Fatalf("expected false for incomplete aria2c bracket line")
	}
}

func TestParseYtDlpFileLine(t *testing.T) {
	fp, ok := ParseYtDlpFileLine("DLBITS_FILE|  /downloads/video.mp4  \r")
	if !ok || fp != "/downloads/video.mp4" {
		t.Fatalf("got (%q, %v), want (/downloads/video.mp4, true)", fp, ok)
	}
	if _, ok := ParseYtDlpFileLine("DLBITS_FILE|   "); ok {
		t.Fatalf("expected false for empty filepath")
	}
	if _, ok := ParseYtDlpFileLine("OTHER|/downloads/video.mp4"); ok {
		t.Fatalf("expected false for wrong prefix")
	}
}

func TestParseYtDlpDestinationTitle(t *testing.T) {
	cases := []struct {
		line string
		want string
		ok   bool
	}{
		{"[download] Destination: /tmp/Me at the zoo [jNQXAC9IVRw].f395.mp4", "Me at the zoo", true},
		{"[download] Destination: /downloads/Clip [abc123].webm", "Clip", true},
		{"[download] Destination: /downloads/plain_file.mp4", "plain_file", true},
		{"[download] Destination:   ", "", false},
		{"[youtube] Extracting URL: https://www.youtube.com/watch?v=abc", "", false},
	}
	for _, tc := range cases {
		got, ok := ParseYtDlpDestinationTitle(tc.line)
		if ok != tc.ok || got != tc.want {
			t.Errorf("ParseYtDlpDestinationTitle(%q) = (%q, %v), want (%q, %v)", tc.line, got, ok, tc.want, tc.ok)
		}
	}
}

func TestParseYtDlpProbeJSON(t *testing.T) {
	payload := `{
		"title": "Demo \u2014 Video \u001b[32mOK\u001b[0m",
		"webpage_url": "https://www.youtube.com/watch?v=demo",
		"_type": "playlist",
		"entries": [{"id": "1"}, {"id": "2"}],
		"formats": [
			{"format_id": "sb0", "ext": "mhtml", "vcodec": "none", "acodec": "none"},
			{"format_id": "none0", "ext": "mp4", "vcodec": "none", "acodec": "none"},
			{"format_id": "140", "ext": "m4a", "vcodec": "none", "acodec": "mp4a", "tbr": 128, "resolution": "audio only"},
			{"format_id": "251", "ext": "webm", "vcodec": "none", "acodec": "opus", "tbr": 160, "resolution": "audio only"},
			{"format_id": "18", "ext": "mp4", "width": 640, "height": 360, "fps": 30, "tbr": 500, "vcodec": "avc1", "acodec": "mp4a"},
			{"format_id": "137", "ext": "mp4", "width": 1920, "height": 1080, "fps": 30, "tbr": 2000, "filesize_approx": 1048576, "vcodec": "avc1", "acodec": "none"},
			{"format_id": "248", "ext": "webm", "width": 1920, "height": 1080, "fps": 60, "tbr": 2000, "vcodec": "vp9", "acodec": "none"},
			{"format_id": "299", "ext": "mp4", "width": 1920, "height": 1080, "fps": 60, "tbr": 3500, "vcodec": "avc1", "acodec": "none", "format_note": "1080p60 \u4e2d\u6587"}
		]
	}`

	res, err := ParseYtDlpProbeJSON([]byte(payload))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Title != "Demo - Video OK" {
		t.Fatalf("title = %q, want %q", res.Title, "Demo - Video OK")
	}
	if !res.IsPlaylist || res.EntryCount != 2 {
		t.Fatalf("expected playlist with 2 entries, got isPlaylist=%v count=%d", res.IsPlaylist, res.EntryCount)
	}
	wantOrder := []string{"299", "248", "137", "18", "251", "140"}
	if len(res.Formats) != len(wantOrder) {
		t.Fatalf("got %d formats, want %d: %+v", len(res.Formats), len(wantOrder), res.Formats)
	}
	for i, id := range wantOrder {
		if res.Formats[i].FormatID != id {
			t.Fatalf("format[%d] = %q, want %q", i, res.Formats[i].FormatID, id)
		}
	}
	if res.Formats[0].FormatNote != "1080p60 \u4e2d\u6587" {
		t.Fatalf("format note = %q, want %q", res.Formats[0].FormatNote, "1080p60 \u4e2d\u6587")
	}
	if res.Formats[2].Filesize != 1048576 || !res.Formats[2].FilesizeApprox {
		t.Fatalf("expected filesize_approx fallback 1048576 (approx=true), got %d (approx=%v)", res.Formats[2].Filesize, res.Formats[2].FilesizeApprox)
	}
	if res.Formats[3].Resolution != "640x360" {
		t.Fatalf("expected synthesized resolution 640x360, got %q", res.Formats[3].Resolution)
	}
	if _, err := ParseYtDlpProbeJSON([]byte("{invalid")); err == nil {
		t.Fatalf("expected error on invalid json")
	}
}

func TestMapAria2Status(t *testing.T) {
	cases := []struct {
		raw    string
		errMsg string
		want   Status
	}{
		{"active", "", StatusActive},
		{"waiting", "", StatusQueued},
		{"paused", "", StatusPaused},
		{"complete", "", StatusCompleted},
		{"error", "network fail", StatusFailed},
		{"removed", "", StatusCanceled},
		{"ACTIVE", "", StatusActive},
		{"unknown", "boom", StatusFailed},
		{"unknown", "", StatusQueued},
	}
	for _, tc := range cases {
		if got := MapAria2Status(tc.raw, tc.errMsg); got != tc.want {
			t.Errorf("MapAria2Status(%q, %q) = %q, want %q", tc.raw, tc.errMsg, got, tc.want)
		}
	}
}

func TestParseYtDlpMergeStatus(t *testing.T) {
	merging, pct, matched := ParseYtDlpMergeStatus("Merging audio and video... 42%")
	if !matched || !merging || pct == nil || *pct != 42 {
		t.Fatalf("got (%v, %v, %v), want (true, 42, true)", merging, pct, matched)
	}
	merging, pct, matched = ParseYtDlpMergeStatus("[Merger] Merging formats into \"out.mp4\"")
	if !matched || !merging || pct != nil {
		t.Fatalf("expected indeterminate merge start, got (%v, %v, %v)", merging, pct, matched)
	}
	merging, _, matched = ParseYtDlpMergeStatus("Merge complete.")
	if !matched || merging {
		t.Fatalf("expected merge complete reset, got (%v, %v)", merging, matched)
	}
	if _, _, matched = ParseYtDlpMergeStatus("random line"); matched {
		t.Fatalf("expected non-merge line not to match")
	}
}

func TestParseYtDlpProbeJSONEstimatesMissingSizeFromBitrate(t *testing.T) {
	payload := `{
		"title": "Stream",
		"duration": 100,
		"formats": [
			{"format_id": "exact", "ext": "mp4", "height": 1080, "vcodec": "avc1", "acodec": "none", "filesize": 9999, "tbr": 2000},
			{"format_id": "tbr", "ext": "mp4", "height": 720, "vcodec": "avc1", "acodec": "none", "tbr": 1600},
			{"format_id": "vbr_abr", "ext": "mp4", "height": 480, "vcodec": "avc1", "acodec": "mp4a", "vbr": 600, "abr": 200},
			{"format_id": "audio", "ext": "m4a", "vcodec": "none", "acodec": "mp4a", "abr": 128}
		]
	}`
	res, err := ParseYtDlpProbeJSON([]byte(payload))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	byID := make(map[string]MediaFormat, len(res.Formats))
	for _, f := range res.Formats {
		byID[f.FormatID] = f
	}
	if got := byID["exact"].Filesize; got != 9999 || byID["exact"].FilesizeApprox {
		t.Fatalf("exact filesize = %d (approx=%v), want 9999 (approx=false)", got, byID["exact"].FilesizeApprox)
	}
	if got := byID["tbr"].Filesize; got != 20000000 || !byID["tbr"].FilesizeApprox {
		t.Fatalf("tbr estimated filesize = %d (approx=%v), want 20000000 (approx=true)", got, byID["tbr"].FilesizeApprox)
	}
	if got := byID["vbr_abr"].Filesize; got != 10000000 || !byID["vbr_abr"].FilesizeApprox {
		t.Fatalf("vbr+abr estimated filesize = %d (approx=%v), want 10000000 (approx=true)", got, byID["vbr_abr"].FilesizeApprox)
	}
	if got := byID["audio"].Filesize; got != 1600000 || !byID["audio"].FilesizeApprox {
		t.Fatalf("audio estimated filesize = %d (approx=%v), want 1600000 (approx=true)", got, byID["audio"].FilesizeApprox)
	}
}

func TestParseYtDlpProbeJSONDefaultsOmittedLanguagePref(t *testing.T) {
	payload := `{
		"title": "Sample",
		"duration": 100,
		"formats": [
			{"format_id": "312", "ext": "mp4", "height": 1080, "fps": 60, "vcodec": "avc1.64002A", "acodec": "none", "tbr": 7500, "protocol": "m3u8_native"},
			{"format_id": "399", "ext": "mp4", "height": 1080, "fps": 60, "vcodec": "av01.0.09M.08", "acodec": "none", "filesize": 1700000000, "protocol": "https", "language_preference": -1},
			{"format_id": "251", "ext": "webm", "vcodec": "none", "acodec": "opus", "filesize": 90000000, "protocol": "https", "language_preference": -1}
		]
	}`
	res, err := ParseYtDlpProbeJSON([]byte(payload))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var found312 bool
	for _, f := range res.Formats {
		if f.FormatID == "312" {
			found312 = true
			if f.LanguagePref != -1 {
				t.Fatalf("expected omitted language_preference to default to -1, got %d", f.LanguagePref)
			}
		}
	}
	if !found312 {
		t.Fatal("format 312 missing from parsed probe")
	}
	got := ResolvePresetQuality(res, PresetBest, "", "")
	if got.TotalBytes != 1790000000 || got.IsApprox {
		t.Fatalf("expected exact 399+251 total 1790000000, got %+v", got)
	}
}

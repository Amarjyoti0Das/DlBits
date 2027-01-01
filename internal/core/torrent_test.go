package core

import (
	"math"
	"strings"
	"testing"
)

func TestParseTorrentMetaSingleAndMultiFile(t *testing.T) {
	single := []byte("d4:infod6:lengthi4096e4:name10:ubuntu.isoee")
	singleMeta, err := ParseTorrentMeta(single)
	if err != nil {
		t.Fatalf("ParseTorrentMeta single: %v", err)
	}
	if singleMeta.Name != "ubuntu.iso" || singleMeta.IsMultiFile || singleMeta.TotalLength != 4096 {
		t.Fatalf("unexpected single meta: %+v", singleMeta)
	}
	if len(singleMeta.Files) != 1 || singleMeta.Files[0].Path != "ubuntu.iso" {
		t.Fatalf("unexpected single files: %+v", singleMeta.Files)
	}
	if got := TorrentSubdirName(singleMeta.Name, singleMeta.IsMultiFile); got != "ubuntu" {
		t.Fatalf("expected subdir ubuntu, got %q", got)
	}

	multi := []byte("d4:infod5:filesld6:lengthi100e4:pathl5:a.txteed6:lengthi250e4:pathl3:sub5:b.bineee4:name7:MyAlbumee")
	multiMeta, err := ParseTorrentMeta(multi)
	if err != nil {
		t.Fatalf("ParseTorrentMeta multi: %v", err)
	}
	if multiMeta.Name != "MyAlbum" || !multiMeta.IsMultiFile || multiMeta.TotalLength != 350 {
		t.Fatalf("unexpected multi meta: %+v", multiMeta)
	}
	if len(multiMeta.Files) != 2 || multiMeta.Files[1].Path != "sub/b.bin" {
		t.Fatalf("unexpected multi files: %+v", multiMeta.Files)
	}
	if got := TorrentSubdirName(multiMeta.Name, multiMeta.IsMultiFile); got != "MyAlbum" {
		t.Fatalf("expected subdir MyAlbum for multi-file torrent, got %q", got)
	}

	if _, err := ParseTorrentMeta([]byte("not-bencode")); err == nil {
		t.Fatal("expected error for invalid bencode")
	}
	if _, err := ParseTorrentMeta(append(single, []byte("extra")...)); err == nil {
		t.Fatal("expected error for trailing bencode data")
	}

	overflow := []byte("d4:infod5:filesld6:lengthi9223372036854775800e4:pathl5:a.bineed6:lengthi100e4:pathl5:b.bineed6:lengthi10e4:pathl8:../c.bineed6:lengthi10e4:pathl9:sub\\d.bineee4:name4:Hugeee")
	overflowMeta, err := ParseTorrentMeta(overflow)
	if err != nil {
		t.Fatalf("ParseTorrentMeta overflow: %v", err)
	}
	if overflowMeta.TotalLength != math.MaxInt64 {
		t.Fatalf("expected saturated TotalLength %d, got %d", int64(math.MaxInt64), overflowMeta.TotalLength)
	}
	if len(overflowMeta.Files) != 2 {
		t.Fatalf("expected separator-containing segments rejected, got %+v", overflowMeta.Files)
	}
}

func TestTorrentAndMagnetHelpers(t *testing.T) {
	if !IsRemoteTorrentURL("https://example.com/files/linux.torrent") {
		t.Fatal("expected remote torrent URL to match")
	}
	if IsRemoteTorrentURL("https://example.com/files/linux.iso") {
		t.Fatal("expected non-torrent URL not to match")
	}

	magnet := "magnet:?xt=urn:btih:ABCDEF0123456789ABCDEF0123456789ABCDEF01&dn=Cool+Linux+ISO&tr=udp%3A%2F%2Ftracker1.example%3A80&tr=udp%3A%2F%2Ftracker1.example%3A80&tr=https%3A%2F%2Ftracker2.example%2Fannounce"
	if got := MagnetDisplayName(magnet); got != "Cool Linux ISO" {
		t.Fatalf("expected display name Cool Linux ISO, got %q", got)
	}
	if got := MagnetInfoHash(magnet); got != "abcdef0123456789abcdef0123456789abcdef01" {
		t.Fatalf("unexpected infohash: %q", got)
	}
	trackers := MagnetTrackers(magnet)
	if len(trackers) != 2 || trackers[0] != "udp://tracker1.example:80" || trackers[1] != "https://tracker2.example/announce" {
		t.Fatalf("unexpected magnet trackers: %v", trackers)
	}
}

func TestBencodeMalformedAndDeeplyNested(t *testing.T) {
	deep := strings.Repeat("l", maxBencodeDepth+2) + strings.Repeat("e", maxBencodeDepth+2)
	cases := []struct {
		name string
		data string
	}{
		{"empty", ""},
		{"deep list", deep},
		{"unterminated dict", "d3:foo3:bar"},
		{"unterminated list", "l1:a"},
		{"unterminated int", "i42"},
		{"invalid int", "iabce"},
		{"negative length", "-1:a"},
		{"truncated bytes", "10:abc"},
		{"missing colon", "123abc"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := &bencodeDecoder{data: []byte(tc.data)}
			if _, err := d.decodeValue(0); err == nil {
				t.Fatalf("expected error for %s (%q)", tc.name, tc.data)
			}
		})
	}
}

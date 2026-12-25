package core

import (
	"bytes"
	"errors"
	"math"
	"net/url"
	"path"
	"strconv"
	"strings"
)

const maxBencodeDepth = 32

type TorrentFileEntry struct {
	Path   string
	Length int64
}

type TorrentMeta struct {
	Name        string
	TotalLength int64
	Files       []TorrentFileEntry
	IsMultiFile bool
}

func IsRemoteTorrentURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	lower := strings.ToLower(trimmed)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return false
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return false
	}
	return strings.ToLower(path.Ext(u.Path)) == ".torrent"
}

func MagnetDisplayName(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return SanitizeText(strings.TrimSpace(u.Query().Get("dn")))
}

func MagnetInfoHash(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	for _, xt := range u.Query()["xt"] {
		lower := strings.ToLower(strings.TrimSpace(xt))
		if strings.HasPrefix(lower, "urn:btih:") {
			return strings.TrimSpace(lower[len("urn:btih:"):])
		}
	}
	return ""
}

func MagnetTrackers(raw string) []string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil
	}
	rawTrackers := u.Query()["tr"]
	if len(rawTrackers) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(rawTrackers))
	out := make([]string, 0, len(rawTrackers))
	for _, tr := range rawTrackers {
		clean := strings.TrimSpace(tr)
		if clean == "" || strings.ContainsRune(clean, ',') {
			continue
		}
		if _, exists := seen[clean]; exists {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func TorrentSubdirName(name string, isMultiFile bool) string {
	if isMultiFile {
		return ""
	}
	clean := SanitizeFileName(name)
	if clean == "" {
		return ""
	}
	base, _ := SplitOutputName(clean)
	if base != "" {
		return base
	}
	return clean
}

func ParseTorrentMeta(data []byte) (TorrentMeta, error) {
	if len(data) == 0 {
		return TorrentMeta{}, errors.New("empty torrent data")
	}
	dec := &bencodeDecoder{data: data}
	root, err := dec.decodeValue(0)
	if err != nil {
		return TorrentMeta{}, err
	}
	if dec.pos != len(dec.data) {
		return TorrentMeta{}, errors.New("trailing data after torrent dictionary")
	}
	rootDict, ok := root.(map[string]any)
	if !ok {
		return TorrentMeta{}, errors.New("torrent root must be a dictionary")
	}
	infoVal, ok := rootDict["info"]
	if !ok {
		return TorrentMeta{}, errors.New("torrent missing info dictionary")
	}
	infoDict, ok := infoVal.(map[string]any)
	if !ok {
		return TorrentMeta{}, errors.New("torrent info must be a dictionary")
	}

	rawName := bencodeString(infoDict, "name.utf-8")
	if rawName == "" {
		rawName = bencodeString(infoDict, "name")
	}
	name := SanitizeText(strings.TrimSpace(rawName))

	meta := TorrentMeta{Name: name}
	if filesVal, hasFiles := infoDict["files"]; hasFiles {
		fileList, ok := filesVal.([]any)
		if !ok {
			return TorrentMeta{}, errors.New("torrent info.files must be a list")
		}
		meta.IsMultiFile = true
		meta.Files = make([]TorrentFileEntry, 0, len(fileList))
		for _, item := range fileList {
			fDict, ok := item.(map[string]any)
			if !ok {
				continue
			}
			length := bencodeInt(fDict, "length")
			if length < 0 {
				length = 0
			}
			pathVal, ok := fDict["path.utf-8"]
			if !ok {
				pathVal = fDict["path"]
			}
			parts := extractPathParts(pathVal)
			entryPath := strings.Join(parts, "/")
			if entryPath == "" {
				continue
			}
			meta.Files = append(meta.Files, TorrentFileEntry{
				Path:   SanitizeText(entryPath),
				Length: length,
			})
			if length > math.MaxInt64-meta.TotalLength {
				meta.TotalLength = math.MaxInt64
			} else {
				meta.TotalLength += length
			}
		}
		return meta, nil
	}

	length := bencodeInt(infoDict, "length")
	if length < 0 {
		length = 0
	}
	meta.TotalLength = length
	if name != "" {
		meta.Files = []TorrentFileEntry{{
			Path:   name,
			Length: length,
		}}
	}
	return meta, nil
}

func extractPathParts(v any) []string {
	rawList, ok := v.([]any)
	if !ok {
		return nil
	}
	parts := make([]string, 0, len(rawList))
	for _, seg := range rawList {
		b, ok := seg.([]byte)
		if !ok {
			continue
		}
		s := strings.TrimSpace(string(b))
		if s == "" || s == "." || s == ".." || strings.ContainsAny(s, `/\`) {
			continue
		}
		parts = append(parts, s)
	}
	return parts
}

func bencodeString(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	b, ok := v.([]byte)
	if !ok {
		return ""
	}
	return string(b)
}

func bencodeInt(m map[string]any, key string) int64 {
	v, ok := m[key]
	if !ok {
		return 0
	}
	n, ok := v.(int64)
	if !ok {
		return 0
	}
	return n
}

const maxBencodeNodes = 100000

type bencodeDecoder struct {
	data  []byte
	pos   int
	nodes int
}

func (d *bencodeDecoder) decodeValue(depth int) (any, error) {
	if depth > maxBencodeDepth {
		return nil, errors.New("bencode nesting too deep")
	}
	d.nodes++
	if d.nodes > maxBencodeNodes {
		return nil, errors.New("bencode structure too large")
	}
	if d.pos >= len(d.data) {
		return nil, errors.New("unexpected end of bencode data")
	}
	switch d.data[d.pos] {
	case 'd':
		return d.decodeDict(depth + 1)
	case 'l':
		return d.decodeList(depth + 1)
	case 'i':
		return d.decodeInt()
	default:
		if d.data[d.pos] >= '0' && d.data[d.pos] <= '9' {
			return d.decodeBytes()
		}
		return nil, errors.New("invalid bencode token")
	}
}

func (d *bencodeDecoder) decodeDict(depth int) (map[string]any, error) {
	d.pos++
	out := make(map[string]any)
	for {
		if d.pos >= len(d.data) {
			return nil, errors.New("unterminated bencode dictionary")
		}
		if d.data[d.pos] == 'e' {
			d.pos++
			return out, nil
		}
		keyBytes, err := d.decodeBytes()
		if err != nil {
			return nil, err
		}
		val, err := d.decodeValue(depth)
		if err != nil {
			return nil, err
		}
		out[string(keyBytes)] = val
	}
}

func (d *bencodeDecoder) decodeList(depth int) ([]any, error) {
	d.pos++
	var out []any
	for {
		if d.pos >= len(d.data) {
			return nil, errors.New("unterminated bencode list")
		}
		if d.data[d.pos] == 'e' {
			d.pos++
			return out, nil
		}
		val, err := d.decodeValue(depth)
		if err != nil {
			return nil, err
		}
		out = append(out, val)
	}
}

func (d *bencodeDecoder) decodeInt() (int64, error) {
	d.pos++
	end := bytes.IndexByte(d.data[d.pos:], 'e')
	if end < 0 {
		return 0, errors.New("unterminated bencode integer")
	}
	raw := string(d.data[d.pos : d.pos+end])
	d.pos += end + 1
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, errors.New("invalid bencode integer")
	}
	return n, nil
}

func (d *bencodeDecoder) decodeBytes() ([]byte, error) {
	colon := bytes.IndexByte(d.data[d.pos:], ':')
	if colon < 0 {
		return nil, errors.New("invalid bencode string length")
	}
	lenStr := string(d.data[d.pos : d.pos+colon])
	n, err := strconv.Atoi(lenStr)
	if err != nil || n < 0 {
		return nil, errors.New("invalid bencode string length")
	}
	start := d.pos + colon + 1
	if n > len(d.data)-start {
		return nil, errors.New("truncated bencode string")
	}
	out := d.data[start : start+n]
	d.pos = start + n
	return out, nil
}

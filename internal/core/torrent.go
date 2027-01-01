package core

import (
	"errors"
	"math"
	"net/url"
	"path"
	"strings"
)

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
	clean := SanitizeFileName(name)
	if clean == "" {
		return ""
	}
	if isMultiFile {
		return clean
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
		safeName := SanitizeFileName(name)
		if safeName != "" {
			meta.Files = []TorrentFileEntry{{
				Path:   safeName,
				Length: length,
			}}
		}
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

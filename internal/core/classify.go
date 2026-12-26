package core

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
)

var directFileExtensions = map[string]struct{}{
	".iso": {}, ".img": {}, ".qcow2": {}, ".vhd": {}, ".vhdx": {},
	".zip": {}, ".tar": {}, ".gz": {}, ".tgz": {}, ".xz": {}, ".bz2": {}, ".zst": {}, ".7z": {}, ".rar": {},
	".deb": {}, ".rpm": {}, ".exe": {}, ".msi": {}, ".dmg": {}, ".pkg": {}, ".apk": {}, ".aab": {}, ".ipa": {}, ".appimage": {},
	".whl": {}, ".gguf": {}, ".safetensors": {}, ".onnx": {},
	".pdf": {}, ".epub": {}, ".mobi": {}, ".cbz": {}, ".cbr": {},
	".doc": {}, ".docx": {}, ".xls": {}, ".xlsx": {}, ".ppt": {}, ".pptx": {}, ".csv": {}, ".json": {}, ".xml": {}, ".txt": {}, ".bin": {},
	".mp4": {}, ".mkv": {}, ".webm": {}, ".mov": {}, ".avi": {}, ".flv": {},
	".mp3": {}, ".flac": {}, ".wav": {}, ".ogg": {}, ".opus": {}, ".m4a": {}, ".aac": {},
	".torrent": {}, ".meta4": {}, ".metalink": {},
}

var streamingManifestExtensions = map[string]struct{}{
	".m3u8": {},
	".mpd":  {},
}

var mediaDomains = map[string]struct{}{
	"youtube.com": {}, "youtu.be": {}, "vimeo.com": {}, "twitch.tv": {}, "soundcloud.com": {},
	"tiktok.com": {}, "instagram.com": {}, "facebook.com": {}, "fb.watch": {}, "threads.net": {},
	"x.com": {}, "twitter.com": {}, "reddit.com": {}, "v.redd.it": {}, "bilibili.com": {},
	"dailymotion.com": {}, "bandcamp.com": {}, "rumble.com": {}, "odysee.com": {}, "kick.com": {},
	"streamable.com": {}, "peertube.tv": {}, "nicovideo.jp": {}, "mixcloud.com": {}, "loom.com": {},
	"pinterest.com": {}, "linkedin.com": {}, "vk.com": {},
}

// ClassifySource classifies a single URL, magnet, torrent, metalink, or batch .txt file.
func ClassifySource(raw string, override Engine) (SourceKind, Engine, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "", errors.New("source cannot be empty")
	}
	if hasControlRune(trimmed) {
		return "", "", errors.New("source cannot contain control characters")
	}
	if override != "" && override != EngineAuto && override != EngineAria2 && override != EngineBuiltin && override != EngineYtDlp {
		return "", "", fmt.Errorf("invalid engine override %q", string(override))
	}

	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "magnet:?") {
		if override == EngineYtDlp || override == EngineBuiltin {
			return "", "", errors.New("magnet links require aria2 engine")
		}
		return SourceMagnet, EngineAria2, nil
	}

	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "ftp://") {
		u, err := url.Parse(trimmed)
		if err != nil {
			return "", "", fmt.Errorf("invalid URL: %w", err)
		}
		if u.Host == "" || u.Hostname() == "" {
			return "", "", errors.New("URL must include a host")
		}
		scheme := strings.ToLower(u.Scheme)
		ext := strings.ToLower(path.Ext(u.Path))

		// Remote .torrent/.meta4/.metalink URLs are classified by their actual kind
		// so clients never need to patch server classification results.
		if scheme != "ftp" && ext == ".torrent" {
			if override == EngineYtDlp || override == EngineBuiltin {
				return "", "", errors.New("torrent URLs require aria2 engine")
			}
			return SourceTorrentFile, EngineAria2, nil
		}
		if scheme != "ftp" && (ext == ".meta4" || ext == ".metalink") {
			if override == EngineYtDlp || override == EngineBuiltin {
				return "", "", errors.New("metalink URLs require aria2 engine")
			}
			return SourceMetalinkFile, EngineAria2, nil
		}

		if override == EngineAria2 {
			return SourceHTTP, EngineAria2, nil
		}
		if override == EngineBuiltin {
			if scheme == "ftp" {
				return "", "", errors.New("ftp URLs require aria2 engine")
			}
			return SourceHTTP, EngineBuiltin, nil
		}
		if override == EngineYtDlp {
			if scheme == "ftp" {
				return "", "", errors.New("ftp URLs require aria2 engine")
			}
			return SourceMediaURL, EngineYtDlp, nil
		}
		if _, isManifest := streamingManifestExtensions[ext]; isManifest && scheme != "ftp" {
			return SourceMediaURL, EngineYtDlp, nil
		}
		if _, isDirect := directFileExtensions[ext]; isDirect {
			return SourceHTTP, EngineAria2, nil
		}
		if scheme != "ftp" && isMediaHost(u.Hostname()) {
			return SourceMediaURL, EngineYtDlp, nil
		}
		return SourceHTTP, EngineAria2, nil
	}

	if strings.Contains(trimmed, "://") ||
		strings.HasPrefix(lower, "magnet:") ||
		strings.HasPrefix(lower, "javascript:") ||
		strings.HasPrefix(lower, "data:") ||
		strings.HasPrefix(lower, "vbscript:") {
		return "", "", errors.New("unsupported URL scheme")
	}

	if hasFileStemWithExt(lower, ".torrent") {
		if override == EngineYtDlp || override == EngineBuiltin {
			return "", "", errors.New("torrent files require aria2 engine")
		}
		return SourceTorrentFile, EngineAria2, nil
	}
	if hasFileStemWithExt(lower, ".meta4") || hasFileStemWithExt(lower, ".metalink") {
		if override == EngineYtDlp || override == EngineBuiltin {
			return "", "", errors.New("metalink files require aria2 engine")
		}
		return SourceMetalinkFile, EngineAria2, nil
	}
	if hasFileStemWithExt(lower, ".txt") {
		return SourceBatchFile, EngineAuto, nil
	}

	return "", "", errors.New("source must be an http/https/ftp URL, magnet link, or .torrent/.meta4/.metalink/.txt file")
}

func hasFileStemWithExt(lowerPath, ext string) bool {
	if !strings.HasSuffix(lowerPath, ext) {
		return false
	}
	base := lowerPath
	if idx := strings.LastIndexAny(base, `/\`); idx >= 0 {
		base = base[idx+1:]
	}
	return len(base) > len(ext)
}

// IsPlaylistURL reports whether raw looks like a media playlist URL.
func IsPlaylistURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return false
	}
	if strings.Contains(strings.ToLower(u.Path), "/playlist") {
		return true
	}
	return strings.TrimSpace(u.Query().Get("list")) != ""
}

func isMediaHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	for h != "" {
		if _, ok := mediaDomains[h]; ok {
			return true
		}
		dot := strings.IndexByte(h, '.')
		if dot < 0 {
			return false
		}
		h = h[dot+1:]
	}
	return false
}

// ClassifyInput parses single inputs, multi-line batch inputs, and local .txt batch files.
func ClassifyInput(raw string, override Engine) Classification {
	items := ParseBatchLines(raw)
	if len(items) == 0 {
		return Classification{Valid: false, Error: "source cannot be empty"}
	}
	if len(items) > 1 {
		for _, item := range items {
			if _, _, err := ClassifySource(item, override); err != nil {
				return Classification{Valid: false, IsBatch: true, Items: items, Error: err.Error()}
			}
		}
		return Classification{Valid: true, IsBatch: true, Items: items}
	}
	single := items[0]
	kind, engine, err := ClassifySource(single, override)
	if err != nil {
		return Classification{Valid: false, Items: items, Error: err.Error()}
	}
	if kind == SourceBatchFile {
		return Classification{
			Valid:       true,
			IsBatch:     true,
			IsBatchFile: true,
			Items:       items,
			SourceKind:  kind,
			Engine:      engine,
		}
	}
	suggested := FileNameFromURL(single)
	if kind == SourceMagnet {
		suggested = MagnetDisplayName(single)
	}
	return Classification{
		Valid:         true,
		Items:         items,
		SourceKind:    kind,
		Engine:        engine,
		SuggestedName: suggested,
	}
}

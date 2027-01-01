package ytdlp

import (
	"errors"
	"net/url"
	"strings"
)

var (
	ErrManifestDRM     = errors.New("encrypted HLS manifest is not supported")
	ErrManifestMaster  = errors.New("master HLS playlist requires selecting a media variant")
	ErrManifestEmpty   = errors.New("HLS manifest contains no media segments")
	ErrManifestInvalid = errors.New("invalid HLS manifest")
)

type HLSManifest struct {
	InitSegmentURL string
	SegmentURLs    []string
	IsLive         bool
}

func ParseHLSManifest(baseURL string, body []byte) (HLSManifest, error) {
	base, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") {
		return HLSManifest{}, ErrManifestInvalid
	}

	raw := strings.TrimSpace(string(body))
	if !strings.HasPrefix(raw, "#EXTM3U") {
		return HLSManifest{}, ErrManifestInvalid
	}

	var out HLSManifest
	hasEndList := false
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			switch {
			case strings.HasPrefix(trimmed, "#EXT-X-STREAM-INF"):
				return HLSManifest{}, ErrManifestMaster
			case strings.HasPrefix(trimmed, "#EXT-X-KEY:"):
				if !isUnencryptedKeyLine(trimmed) {
					return HLSManifest{}, ErrManifestDRM
				}
			case strings.HasPrefix(trimmed, "#EXT-X-MAP:"):
				if uri := extractAttributeURI(trimmed); uri != "" {
					resolved, resolveErr := resolveManifestURL(base, uri)
					if resolveErr != nil {
						return HLSManifest{}, resolveErr
					}
					out.InitSegmentURL = resolved
				}
			case trimmed == "#EXT-X-ENDLIST":
				hasEndList = true
			}
			continue
		}
		resolved, resolveErr := resolveManifestURL(base, trimmed)
		if resolveErr != nil {
			return HLSManifest{}, resolveErr
		}
		out.SegmentURLs = append(out.SegmentURLs, resolved)
	}

	if len(out.SegmentURLs) == 0 {
		return HLSManifest{}, ErrManifestEmpty
	}
	out.IsLive = !hasEndList
	return out, nil
}

func isUnencryptedKeyLine(line string) bool {
	upper := strings.ToUpper(line)
	idx := strings.Index(upper, "METHOD=")
	if idx < 0 {
		return false
	}
	val := upper[idx+len("METHOD="):]
	if comma := strings.IndexByte(val, ','); comma >= 0 {
		val = val[:comma]
	}
	return strings.TrimSpace(val) == "NONE"
}

func extractAttributeURI(line string) string {
	idx := strings.Index(line, `URI="`)
	if idx < 0 {
		return ""
	}
	rest := line[idx+len(`URI="`):]
	end := strings.IndexByte(rest, '"')
	if end < 0 {
		return ""
	}
	return strings.TrimSpace(rest[:end])
}

func resolveManifestURL(base *url.URL, ref string) (string, error) {
	u, err := url.Parse(ref)
	if err != nil {
		return "", ErrManifestInvalid
	}
	resolved := base.ResolveReference(u)
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return "", ErrManifestInvalid
	}
	return resolved.String(), nil
}

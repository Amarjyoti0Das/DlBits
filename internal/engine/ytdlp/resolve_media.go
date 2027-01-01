package ytdlp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type ResolveOptions struct {
	BypassCache bool
}

type ResolvedStream struct {
	URL      string
	Headers  map[string]string
	Filename string
	Ext      string
	FormatID string
	Filesize int64
	Protocol string
}

type ResolvedMedia struct {
	Title       string
	Video       *ResolvedStream
	Audio       *ResolvedStream
	NeedsMerge  bool
	OutputExt   string
	IsPlaylist  bool
	IsManifest  bool
	ManifestURL string
	Headers     map[string]string
	Protocol    string
}

func IsManifestProtocol(proto string) bool {
	p := strings.ToLower(strings.TrimSpace(proto))
	if p == "" {
		return false
	}
	return strings.Contains(p, "m3u8") || strings.Contains(p, "dash") || strings.Contains(p, "hls") || strings.Contains(p, "f4m")
}

func isHLSProtocol(proto string) bool {
	p := strings.ToLower(strings.TrimSpace(proto))
	return strings.Contains(p, "m3u8") || strings.Contains(p, "hls")
}

func isDirectHTTPProtocol(proto string) bool {
	p := strings.ToLower(strings.TrimSpace(proto))
	return p == "" || p == "http" || p == "https"
}

func sanitizeStreamHeaders(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	canonical := make(map[string]string, len(in))
	for k, v := range in {
		cleanK := strings.TrimSpace(k)
		cleanV := strings.TrimSpace(v)
		if cleanK == "" || cleanV == "" {
			continue
		}
		if core.HasControlRune(cleanK) || core.HasControlRune(cleanV) {
			continue
		}
		lower := strings.ToLower(cleanK)
		if prevKey, exists := canonical[lower]; exists && prevKey != cleanK {
			delete(out, prevKey)
		}
		canonical[lower] = cleanK
		out[cleanK] = cleanV
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func Aria2OptionsForStream(s ResolvedStream, dir string) map[string]string {
	return Aria2OptionsForStreamWithConfig(s, dir, core.Config{}, false)
}

func Aria2OptionsForStreamWithConfig(s ResolvedStream, dir string, cfg core.Config, fixedName bool) map[string]string {
	opts := make(map[string]string)
	if d := strings.TrimSpace(dir); d != "" {
		opts["dir"] = d
	}
	if out := core.SanitizeFileName(s.Filename); out != "" {
		opts["out"] = out
	}
	if fixedName {
		opts["auto-file-renaming"] = "false"
		opts["allow-overwrite"] = "true"
	}
	opts["continue"] = "true"
	opts["max-tries"] = "5"
	opts["retry-wait"] = "2"
	if proxy := strings.TrimSpace(cfg.ProxyURL); proxy != "" && !core.HasControlRune(proxy) {
		opts["all-proxy"] = proxy
	}
	cleaned := sanitizeStreamHeaders(s.Headers)
	var headers []string
	for k, v := range cleaned {
		switch strings.ToLower(k) {
		case "user-agent":
			opts["user-agent"] = v
		case "referer":
			opts["referer"] = v
		default:
			headers = append(headers, k+": "+v)
		}
	}
	if _, hasUA := opts["user-agent"]; !hasUA {
		if ua := strings.TrimSpace(cfg.UserAgent); ua != "" && !core.HasControlRune(ua) {
			opts["user-agent"] = ua
		}
	}
	if len(headers) > 0 {
		opts["header"] = strings.Join(headers, "\n")
	}
	return opts
}

func (r *Runner) Resolve(ctx context.Context, rawURL string, media core.MediaOptions, cfg core.Config) (ResolvedMedia, error) {
	return r.ResolveWithOptions(ctx, rawURL, media, cfg, ResolveOptions{})
}

func (r *Runner) ResolveWithOptions(ctx context.Context, rawURL string, media core.MediaOptions, cfg core.Config, opts ResolveOptions) (ResolvedMedia, error) {
	if r == nil {
		return ResolvedMedia{}, errors.New("yt-dlp runner not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	flags := []string{"--dump-single-json", "--no-warnings", "--no-playlist", "--skip-download"}
	if preset := resolvePreset(media); preset == core.PresetCustom {
		if err := core.ValidateFormatID(media.FormatID); err != nil {
			return ResolvedMedia{}, fmt.Errorf("invalid custom format ID: %w", err)
		}
		flags = append(flags, "-f", media.FormatID)
	} else if preset == core.PresetAudio {
		flags = append(flags, "-f", "ba[protocol^=http]/bestaudio[protocol^=http]/bestaudio/best")
	} else if rule, ok := presetFormatRuleFor(preset); ok {
		flags = append(flags, "-f", combinedPresetFormat(rule))
	}
	target, err := normalizeAndValidateSource(rawURL, "resolve URL")
	if err != nil {
		return ResolvedMedia{}, err
	}
	if err := ctx.Err(); err != nil {
		return ResolvedMedia{}, err
	}
	if !opts.BypassCache {
		if infoPath, cleanup, ok := r.writeProbeInfoFile(target, cfg.YtDlpCookiesFile, cfg.ProxyURL, cfg.UserAgent); ok {
			raw, cacheErr := r.runProbeInfoJSON(ctx, infoPath, "resolve cached URL", "resolve cached", flags, cfg)
			cleanup()
			if cacheErr == nil {
				resolved, parseErr := parseResolvedMediaJSON(raw, media, cfg)
				if parseErr == nil {
					return resolved, nil
				}
			} else if ctx.Err() != nil {
				return ResolvedMedia{}, cacheErr
			}
		}
	}
	_, raw, err := r.runProbeCommand(ctx, target, "resolve URL", "resolve", flags, cfg)
	if err != nil {
		return ResolvedMedia{}, err
	}
	return parseResolvedMediaJSON(raw, media, cfg)
}

type rawMediaFormat struct {
	FormatID    string            `json:"format_id"`
	URL         string            `json:"url"`
	Ext         string            `json:"ext"`
	Protocol    string            `json:"protocol"`
	VCodec      string            `json:"vcodec"`
	ACodec      string            `json:"acodec"`
	Height      int               `json:"height"`
	TBR         float64           `json:"tbr"`
	Filesize    int64             `json:"filesize"`
	FilesizeEst int64             `json:"filesize_approx"`
	HTTPHeaders map[string]string `json:"http_headers"`
}

func (f rawMediaFormat) size() int64 {
	if f.Filesize > 0 {
		return f.Filesize
	}
	return f.FilesizeEst
}

func (f rawMediaFormat) toStream(title, suffix string, fallbackHeaders map[string]string) ResolvedStream {
	headers := make(map[string]string, len(fallbackHeaders)+len(f.HTTPHeaders))
	maps.Copy(headers, fallbackHeaders)
	maps.Copy(headers, f.HTTPHeaders)
	ext := strings.TrimPrefix(strings.TrimSpace(f.Ext), ".")
	if ext == "" {
		ext = "mp4"
	}
	stem := sanitizeTitleStem(title)
	filename := stem + suffix + "." + ext
	return ResolvedStream{
		URL:      strings.TrimSpace(f.URL),
		Headers:  sanitizeStreamHeaders(headers),
		Filename: core.SanitizeFileName(filename),
		Ext:      ext,
		FormatID: strings.TrimSpace(f.FormatID),
		Filesize: f.size(),
		Protocol: strings.TrimSpace(f.Protocol),
	}
}

func sanitizeTitleStem(title string) string {
	clean := core.SanitizeFileName(strings.TrimSpace(title))
	if clean == "" {
		return "media"
	}
	ext := filepath.Ext(clean)
	if ext != "" && len(ext) < len(clean) {
		clean = strings.TrimSuffix(clean, ext)
	}
	if strings.TrimSpace(clean) == "" {
		return "media"
	}
	return clean
}

func defaultOutputExt(media core.MediaOptions, cfg core.Config) string {
	outExt := strings.TrimSpace(media.VideoFormat)
	if outExt == "" {
		outExt = strings.TrimSpace(cfg.YtDlpVideoFormat)
	}
	if outExt == "" {
		outExt = core.DefaultVideoFormat
	}
	return core.NormalizeVideoFormat(outExt)
}

func validateResolvedStreamURL(s *ResolvedStream) error {
	if s == nil {
		return errors.New("resolved stream is nil")
	}
	return core.ValidateHTTPURL(s.URL, "resolved stream URL")
}

func parseResolvedMediaJSON(raw []byte, media core.MediaOptions, cfg core.Config) (ResolvedMedia, error) {
	var payload struct {
		Type             string            `json:"_type"`
		Title            string            `json:"title"`
		URL              string            `json:"url"`
		Ext              string            `json:"ext"`
		Protocol         string            `json:"protocol"`
		FormatID         string            `json:"format_id"`
		Filesize         int64             `json:"filesize"`
		FilesizeApprox   int64             `json:"filesize_approx"`
		HTTPHeaders      map[string]string `json:"http_headers"`
		RequestedFormats []rawMediaFormat  `json:"requested_formats"`
		Formats          []rawMediaFormat  `json:"formats"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ResolvedMedia{}, fmt.Errorf("parse resolved media json: %w", err)
	}
	if payload.Type == "playlist" {
		return ResolvedMedia{Title: core.SanitizeText(payload.Title), IsPlaylist: true}, errors.New("playlist resolution requires selecting individual entries")
	}
	title := core.SanitizeText(strings.TrimSpace(payload.Title))
	if media.OutputName != "" {
		title = core.SanitizeFileName(media.OutputName)
	}
	if title == "" {
		title = "media"
	}
	audioOnly := media.Preset == core.PresetAudio

	resolveDirectFallback := func() (ResolvedMedia, bool) {
		if !audioOnly {
			if v, a, ok := pickBestDirectSplitFormats(payload.Formats); ok {
				vs := v.toStream(title, ".fvideo", payload.HTTPHeaders)
				as := a.toStream(title, ".faudio", payload.HTTPHeaders)
				if validateResolvedStreamURL(&vs) == nil && validateResolvedStreamURL(&as) == nil {
					return ResolvedMedia{
						Title:      title,
						Video:      &vs,
						Audio:      &as,
						NeedsMerge: true,
						OutputExt:  defaultOutputExt(media, cfg),
					}, true
				}
			}
		}
		if fallback, ok := pickBestDirectFormat(payload.Formats, audioOnly); ok {
			s := fallback.toStream(title, "", payload.HTTPHeaders)
			if validateResolvedStreamURL(&s) == nil {
				if audioOnly {
					return ResolvedMedia{Title: title, Audio: &s, OutputExt: s.Ext}, true
				}
				return ResolvedMedia{Title: title, Video: &s, OutputExt: s.Ext}, true
			}
		}
		return ResolvedMedia{}, false
	}

	hlsResult := func(rawURL, proto string, headers map[string]string) (ResolvedMedia, bool) {
		trimmed := strings.TrimSpace(rawURL)
		if core.ValidateHTTPURL(trimmed, "manifest URL") != nil {
			return ResolvedMedia{}, false
		}
		return ResolvedMedia{
			Title:       title,
			OutputExt:   defaultOutputExt(media, cfg),
			IsManifest:  true,
			ManifestURL: trimmed,
			Headers:     sanitizeStreamHeaders(headers),
			Protocol:    strings.TrimSpace(proto),
		}, true
	}

	if len(payload.RequestedFormats) == 2 {
		v := payload.RequestedFormats[0]
		a := payload.RequestedFormats[1]
		if !IsManifestProtocol(v.Protocol) && !IsManifestProtocol(a.Protocol) && strings.TrimSpace(v.URL) != "" && strings.TrimSpace(a.URL) != "" {
			vs := v.toStream(title, ".fvideo", payload.HTTPHeaders)
			as := a.toStream(title, ".faudio", payload.HTTPHeaders)
			if err := validateResolvedStreamURL(&vs); err != nil {
				return ResolvedMedia{}, err
			}
			if err := validateResolvedStreamURL(&as); err != nil {
				return ResolvedMedia{}, err
			}
			return ResolvedMedia{
				Title:      title,
				Video:      &vs,
				Audio:      &as,
				NeedsMerge: true,
				OutputExt:  defaultOutputExt(media, cfg),
			}, nil
		}
		if res, ok := resolveDirectFallback(); ok {
			return res, nil
		}
		if hls, ok := pickBestHLSFormat(payload.Formats, audioOnly); ok {
			if res, valid := hlsResult(hls.URL, hls.Protocol, mergeHeaderMaps(payload.HTTPHeaders, hls.HTTPHeaders)); valid {
				return res, nil
			}
		}
		badProto := v.Protocol
		if !IsManifestProtocol(badProto) {
			badProto = a.Protocol
		}
		return ResolvedMedia{}, fmt.Errorf("manifest protocol %q is unsupported by aria2c; choose a direct HTTP/HTTPS format", badProto)
	}

	if strings.TrimSpace(payload.URL) != "" {
		if IsManifestProtocol(payload.Protocol) {
			if res, ok := resolveDirectFallback(); ok {
				return res, nil
			}
			if isHLSProtocol(payload.Protocol) {
				if res, valid := hlsResult(payload.URL, payload.Protocol, payload.HTTPHeaders); valid {
					return res, nil
				}
			}
			return ResolvedMedia{}, fmt.Errorf("manifest protocol %q is unsupported by aria2c; choose a direct HTTP/HTTPS format", payload.Protocol)
		}
		f := rawMediaFormat{
			FormatID:    payload.FormatID,
			URL:         payload.URL,
			Ext:         payload.Ext,
			Protocol:    payload.Protocol,
			Filesize:    payload.Filesize,
			FilesizeEst: payload.FilesizeApprox,
			HTTPHeaders: payload.HTTPHeaders,
		}
		s := f.toStream(title, "", payload.HTTPHeaders)
		if err := validateResolvedStreamURL(&s); err != nil {
			return ResolvedMedia{}, err
		}
		if audioOnly {
			return ResolvedMedia{Title: title, Audio: &s, OutputExt: s.Ext}, nil
		}
		return ResolvedMedia{Title: title, Video: &s, OutputExt: s.Ext}, nil
	}

	if res, ok := resolveDirectFallback(); ok {
		return res, nil
	}
	if hls, ok := pickBestHLSFormat(payload.Formats, audioOnly); ok {
		if res, valid := hlsResult(hls.URL, hls.Protocol, mergeHeaderMaps(payload.HTTPHeaders, hls.HTTPHeaders)); valid {
			return res, nil
		}
	}

	return ResolvedMedia{}, errors.New("no direct HTTP/HTTPS stream URL found for aria2c")
}

func mergeHeaderMaps(base, override map[string]string) map[string]string {
	merged := make(map[string]string, len(base)+len(override))
	maps.Copy(merged, base)
	maps.Copy(merged, override)
	return merged
}

func pickBestDirectSplitFormats(formats []rawMediaFormat) (rawMediaFormat, rawMediaFormat, bool) {
	var bestV, bestA rawMediaFormat
	hasV, hasA := false, false
	for _, f := range formats {
		if strings.TrimSpace(f.URL) == "" || !isDirectHTTPProtocol(f.Protocol) {
			continue
		}
		hasVideo := f.VCodec != "" && f.VCodec != "none"
		hasAudio := f.ACodec != "" && f.ACodec != "none"
		if hasVideo && !hasAudio {
			if !hasV || f.Height > bestV.Height || (f.Height == bestV.Height && f.TBR > bestV.TBR) {
				bestV = f
				hasV = true
			}
		} else if hasAudio && !hasVideo {
			if !hasA || f.TBR > bestA.TBR {
				bestA = f
				hasA = true
			}
		}
	}
	if hasV && hasA {
		return bestV, bestA, true
	}
	return rawMediaFormat{}, rawMediaFormat{}, false
}

func pickBestFormat(formats []rawMediaFormat, audioOnly bool, protoOK func(string) bool, allowVideoInAudio bool) (rawMediaFormat, bool) {
	var best rawMediaFormat
	found := false
	for _, f := range formats {
		if strings.TrimSpace(f.URL) == "" || !protoOK(f.Protocol) {
			continue
		}
		hasVideo := f.VCodec != "" && f.VCodec != "none"
		hasAudio := f.ACodec != "" && f.ACodec != "none"
		if audioOnly {
			if !hasAudio || (!allowVideoInAudio && hasVideo) {
				continue
			}
		} else if !hasVideo || !hasAudio {
			continue
		}
		if !found || f.Height > best.Height || (f.Height == best.Height && f.TBR > best.TBR) {
			best = f
			found = true
		}
	}
	return best, found
}

func pickBestHLSFormat(formats []rawMediaFormat, audioOnly bool) (rawMediaFormat, bool) {
	return pickBestFormat(formats, audioOnly, isHLSProtocol, true)
}

func pickBestDirectFormat(formats []rawMediaFormat, audioOnly bool) (rawMediaFormat, bool) {
	return pickBestFormat(formats, audioOnly, isDirectHTTPProtocol, false)
}

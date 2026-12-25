package ytdlp

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
	"github.com/Amarjyoti0Dev/DlBits/internal/engine/procutil"
)

type presetFormatRule struct {
	video          string
	audio          string
	combinedSuffix string
}

var bestHeightFilter = "[height<=" + strconv.Itoa(core.BestPresetMaxHeight) + "]"

var splitPresetFormats = map[core.MediaPreset]presetFormatRule{
	core.PresetBest:  {video: "bv*" + bestHeightFilter, audio: "ba", combinedSuffix: bestHeightFilter + "/bv*+ba/b"},
	core.Preset2160p: {video: "bv*" + bestHeightFilter, audio: "ba", combinedSuffix: bestHeightFilter + "/bv*+ba/b"},
	core.Preset1440p: {video: "bv*[height<=1440]", audio: "ba", combinedSuffix: "[height<=1440]/bv*+ba/b"},
	core.Preset1080p: {video: "bv*[height<=1080]", audio: "ba", combinedSuffix: "[height<=1080]/bv*+ba/b"},
	core.Preset720p:  {video: "bv*[height<=720]", audio: "ba", combinedSuffix: "[height<=720]/bv*+ba/b"},
	core.Preset480p:  {video: "bv*[height<=480]", audio: "ba", combinedSuffix: "[height<=480]/bv*+ba/b"},
	core.Preset360p:  {video: "bv*[height<=360]", audio: "ba", combinedSuffix: "[height<=360]/bv*+ba/b"},
	core.Preset240p:  {video: "bv*[height<=240]", audio: "ba", combinedSuffix: "[height<=240]/bv*+ba/b"},
	core.Preset144p:  {video: "bv*[height<=144]", audio: "ba", combinedSuffix: "[height<=144]/bv*+ba/b"},
}

func resolvePreset(media core.MediaOptions) core.MediaPreset {
	if media.Preset == "" {
		return core.PresetBest
	}
	return media.Preset
}

func presetFormatRuleFor(preset core.MediaPreset) (presetFormatRule, bool) {
	rule, ok := splitPresetFormats[preset]
	return rule, ok
}

func combinedPresetFormat(rule presetFormatRule) string {
	return rule.video + "+" + rule.audio + "/b" + rule.combinedSuffix
}

func outputTemplates(media core.MediaOptions) (string, string, string) {
	if media.Playlist {
		if folder := core.SanitizeFileName(media.OutputName); folder != "" {
			return folder + "/%(title)s.%(ext)s", videoStreamOutputTemplate, audioStreamOutputTemplate
		}
		return playlistOutputTemplate, videoStreamOutputTemplate, audioStreamOutputTemplate
	}
	name := core.SanitizeFileName(media.OutputName)
	base := ""
	if name != "" {
		base, _ = core.SplitOutputName(name)
	}
	if base == "" {
		return outputTemplate, videoStreamOutputTemplate, audioStreamOutputTemplate
	}
	return base + ".%(ext)s", base + ".fvideo.%(ext)s", base + ".faudio.%(ext)s"
}

func validateMediaURL(raw string) error {
	for _, r := range raw {
		if unicode.IsControl(r) {
			return errors.New("URL contains invalid control characters")
		}
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return errors.New("URL must use http or https scheme")
	}
	if parsed.Host == "" || parsed.Hostname() == "" {
		return errors.New("URL must include a valid host")
	}
	return nil
}

func (r *Runner) BuildArgs(job core.Download, cfg core.Config, aria2BinOK bool) ([]string, error) {
	return r.buildArgsWithFormat(job, cfg, aria2BinOK, "", "")
}

func (r *Runner) buildArgsWithFormat(job core.Download, cfg core.Config, aria2BinOK bool, formatOverride string, outputOverride string) ([]string, error) {
	source, err := normalizeAndValidateSource(job.Source, "download source")
	if err != nil {
		return nil, err
	}

	args := []string{
		"--newline",
		"--no-colors",
		"--no-quiet",
		"--progress",
		"--continue",
	}
	if dir := strings.TrimSpace(job.Dir); dir != "" {
		args = append(args, "--paths="+dir)
	}
	outTmpl, _, _ := outputTemplates(job.Media)
	if outputOverride != "" {
		outTmpl = outputOverride
	}
	args = append(args,
		"--output="+outTmpl,
		"--progress-template="+progressTemplate,
		"--print="+printFileTemplate,
	)

	if formatOverride != "" {
		args = append(args, "-f", formatOverride)
	} else {
		args, err = appendPresetArgs(args, job.Media, cfg)
		if err != nil {
			return nil, err
		}
	}

	if job.Media.Playlist {
		args = append(args, "--yes-playlist")
	} else {
		args = append(args, "--no-playlist")
	}

	if job.Media.UseAria2Downloader && aria2BinOK {
		x := cfg.Aria2MaxConnPerServer
		if x <= 0 {
			x = core.DefaultAria2Connection
		}
		s := cfg.Aria2Split
		if s <= 0 {
			s = core.DefaultAria2Connection
		}
		dlArgs := fmt.Sprintf("-x %d -s %d", x, s)
		if certFile := strings.TrimSpace(os.Getenv("SSL_CERT_FILE")); isRegularFile(certFile) {
			if !strings.ContainsAny(certFile, "\"'\r\n") {
				if strings.ContainsAny(certFile, " \t") {
					dlArgs += fmt.Sprintf(" --ca-certificate=\"%s\"", certFile)
				} else {
					dlArgs += " --ca-certificate=" + certFile
				}
			}
		}
		downloader := r.aria2Bin
		if envBin := strings.TrimSpace(os.Getenv("DLBITS_ARIA2_BIN")); isRegularFile(envBin) {
			downloader = envBin
		}
		args = append(args, "--downloader="+downloader, fmt.Sprintf("--downloader-args=%s:%s", r.aria2Bin, dlArgs))
	}

	if job.Media.Subtitles {
		args = append(args, "--write-subs", "--write-auto-subs", "--sub-langs=en.*,all")
	}

	cookies := strings.TrimSpace(job.Media.CookiesFile)
	if cookies == "" {
		cookies = strings.TrimSpace(cfg.YtDlpCookiesFile)
	}
	if limit := strings.TrimSpace(cfg.GlobalDownloadLimit); limit != "" && limit != "0" {
		if err := core.ValidateRateLimit(limit); err != nil {
			return nil, fmt.Errorf("invalid global download limit: %w", err)
		}
		args = append(args, "--limit-rate="+limit)
	}

	args, err = appendCommonOptions(args, cookies, cfg.ProxyURL, cfg.UserAgent)
	if err != nil {
		return nil, err
	}
	if rt := r.cachedJSRuntime(); rt != "" {
		args = append(args, "--js-runtimes="+rt)
	}
	args = append(args, "--", source)
	return args, nil
}

func normalizeAndValidateSource(raw, label string) (string, error) {
	source := strings.TrimSpace(raw)
	if source == "" {
		return "", fmt.Errorf("%s cannot be empty", label)
	}
	if strings.HasPrefix(source, "-") {
		return "", fmt.Errorf("%s cannot start with '-'", label)
	}
	if err := validateMediaURL(source); err != nil {
		return "", err
	}
	return source, nil
}

func detectJSRuntime() string {
	for _, name := range []string{"deno", "node", "bun", "qjs"} {
		if path, err := procutil.LookPath(name); err == nil && strings.TrimSpace(path) != "" {
			return name + ":" + path
		}
	}
	return ""
}

func appendPresetArgs(args []string, media core.MediaOptions, cfg core.Config) ([]string, error) {
	preset := resolvePreset(media)
	if rule, ok := presetFormatRuleFor(preset); ok {
		return append(args, "-f", combinedPresetFormat(rule)), nil
	}
	switch preset {
	case core.PresetAudio:
		audioFmt := strings.TrimSpace(media.AudioFormat)
		if audioFmt == "" {
			audioFmt = strings.TrimSpace(cfg.YtDlpAudioFormat)
		}
		if audioFmt == "" {
			audioFmt = core.DefaultAudioFormat
		}
		if err := core.ValidateAudioFormat(audioFmt); err != nil {
			return nil, err
		}
		return append(args, "-x", "--audio-format="+core.NormalizeAudioFormat(audioFmt)), nil
	case core.PresetCustom:
		if err := core.ValidateFormatID(media.FormatID); err != nil {
			return nil, fmt.Errorf("invalid custom format ID: %w", err)
		}
		return append(args, "-f", media.FormatID), nil
	default:
		return nil, fmt.Errorf("unsupported media preset %q", preset)
	}
}

const (
	defaultYtDlpRetries          = "10"
	defaultYtDlpFragmentRetries  = "10"
	defaultYtDlpFileRetries      = "5"
	defaultYtDlpExtractorRetries = "5"
	defaultYtDlpSocketTimeout    = "30"
	defaultYtDlpRetrySleep       = "http:exp=1:10"
)

func appendCommonOptions(args []string, cookies, proxy, userAgent string) ([]string, error) {
	if err := validateControlFree("cookies file", cookies); err != nil {
		return nil, err
	}
	if err := validateControlFree("proxy URL", proxy); err != nil {
		return nil, err
	}
	if err := validateControlFree("user agent", userAgent); err != nil {
		return nil, err
	}
	args = append(
		args,
		"--retries="+defaultYtDlpRetries,
		"--fragment-retries="+defaultYtDlpFragmentRetries,
		"--file-access-retries="+defaultYtDlpFileRetries,
		"--extractor-retries="+defaultYtDlpExtractorRetries,
		"--socket-timeout="+defaultYtDlpSocketTimeout,
		"--retry-sleep="+defaultYtDlpRetrySleep,
	)
	if c := strings.TrimSpace(cookies); c != "" {
		args = append(args, "--cookies="+c)
	}
	if p := strings.TrimSpace(proxy); p != "" {
		args = append(args, "--proxy="+p)
	}
	if ua := strings.TrimSpace(userAgent); ua != "" {
		args = append(args, "--user-agent="+ua)
	}
	return args, nil
}

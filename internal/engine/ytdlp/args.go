package ytdlp

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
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
	return rule.video + "[protocol^=http]+" + rule.audio + "[protocol^=http]/" +
		rule.video + "+" + rule.audio + "/b[protocol^=http]" + rule.combinedSuffix
}

func validateMediaURL(raw string) error {
	return core.ValidateHTTPURL(raw, "URL")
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
	if path := procutil.ResolveEnvFile(core.EnvQjsBin); path != "" {
		return "quickjs:" + path
	}
	candidates := []struct {
		runtime string
		binary  string
	}{
		{runtime: "quickjs", binary: "qjs"},
		{runtime: "node", binary: "node"},
		{runtime: "bun", binary: "bun"},
		{runtime: "deno", binary: "deno"},
	}
	for _, c := range candidates {
		if path, err := procutil.LookPath(c.binary); err == nil && strings.TrimSpace(path) != "" {
			return c.runtime + ":" + path
		}
	}
	return ""
}

const (
	probeYtDlpRetries          = "3"
	probeYtDlpFragmentRetries  = "2"
	probeYtDlpExtractorRetries = "3"
	probeYtDlpSocketTimeout    = "15"
	probeYtDlpRetrySleep       = "linear=1::1"
)

func appendValidatedNetworkOptions(args []string, cookies, proxy, userAgent string) ([]string, error) {
	if err := validateControlFree("cookies file", cookies); err != nil {
		return nil, err
	}
	if err := validateControlFree("proxy URL", proxy); err != nil {
		return nil, err
	}
	if err := validateControlFree("user agent", userAgent); err != nil {
		return nil, err
	}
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

func appendProbeOptions(args []string, cookies, proxy, userAgent string) ([]string, error) {
	args = append(
		args,
		"--no-check-formats",
		"--retries="+probeYtDlpRetries,
		"--fragment-retries="+probeYtDlpFragmentRetries,
		"--extractor-retries="+probeYtDlpExtractorRetries,
		"--socket-timeout="+probeYtDlpSocketTimeout,
		"--retry-sleep="+probeYtDlpRetrySleep,
	)
	return appendValidatedNetworkOptions(args, cookies, proxy, userAgent)
}

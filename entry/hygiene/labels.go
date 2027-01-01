package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	goLabelConstRe   = regexp.MustCompile(`\bLabel([A-Z][A-Za-z0-9]*)\s*=\s*"([^"]*)"`)
	dartLabelConstRe = regexp.MustCompile(`static const String ([a-z][A-Za-z0-9]*)\s*=\s*'([^']*)'`)
	parityLimitPairs = []struct {
		goName   string
		dartName string
		goRe     *regexp.Regexp
		dartRe   *regexp.Regexp
	}{
		{
			goName:   "MaxConcurrentDownloadsLimit",
			dartName: "maxConcurrentDownloadsLimit",
			goRe:     regexp.MustCompile(`\bMaxConcurrentDownloadsLimit\s*=\s*(\d+)`),
			dartRe:   regexp.MustCompile(`\bmaxConcurrentDownloadsLimit\s*=\s*(\d+)`),
		},
		{
			goName:   "MaxAria2SplitLimit",
			dartName: "maxAria2SplitLimit",
			goRe:     regexp.MustCompile(`\bMaxAria2SplitLimit\s*=\s*(\d+)`),
			dartRe:   regexp.MustCompile(`\bmaxAria2SplitLimit\s*=\s*(\d+)`),
		},
		{
			goName:   "MaxAria2ConnPerServerLimit",
			dartName: "maxAria2ConnPerServerLimit",
			goRe:     regexp.MustCompile(`\bMaxAria2ConnPerServerLimit\s*=\s*(\d+)`),
			dartRe:   regexp.MustCompile(`\bmaxAria2ConnPerServerLimit\s*=\s*(\d+)`),
		},
		{
			goName:   "YtDlpMaxAgeDays",
			dartName: "ytDlpMaxAgeDays",
			goRe:     regexp.MustCompile(`\bYtDlpMaxAgeDays\s*=\s*(\d+)`),
			dartRe:   regexp.MustCompile(`\bytDlpMaxAgeDays\s*=\s*(\d+)`),
		},
	}
)

func checkCanonicalLabelParity(root string) []string {
	var findings []string
	goLabelsData, goErr := os.ReadFile(filepath.Join(root, "internal", "core", "protocol_gen.go"))
	dartLabelsData, dartErr := os.ReadFile(filepath.Join(root, "flutter", "lib", "core", "protocol_gen.dart"))
	if goErr == nil && dartErr == nil {
		goMap := make(map[string]string)
		goNames := make(map[string]string)
		for _, m := range goLabelConstRe.FindAllStringSubmatch(string(goLabelsData), -1) {
			key := strings.ToLower(m[1])
			goMap[key] = m[2]
			goNames[key] = "Label" + m[1]
		}
		dartMap := make(map[string]string)
		dartNames := make(map[string]string)
		dartStr := string(dartLabelsData)
		if idx := strings.Index(dartStr, "class DlBitsLabels"); idx >= 0 {
			dartStr = dartStr[idx:]
			if end := strings.Index(dartStr, "}"); end >= 0 {
				dartStr = dartStr[:end]
			}
		}
		for _, m := range dartLabelConstRe.FindAllStringSubmatch(dartStr, -1) {
			key := strings.ToLower(m[1])
			dartMap[key] = m[2]
			dartNames[key] = m[1]
		}
		for key, goVal := range goMap {
			dartVal, ok := dartMap[key]
			if !ok {
				findings = append(findings, fmt.Sprintf("flutter/lib/core/protocol_gen.dart: missing constant matching internal/core/protocol_gen.go %s (%q)", goNames[key], goVal))
				continue
			}
			if dartVal != goVal {
				findings = append(findings, fmt.Sprintf("label parity mismatch: internal/core/protocol_gen.go %s (%q) != flutter/lib/core/protocol_gen.dart %s (%q)", goNames[key], goVal, dartNames[key], dartVal))
			}
		}
		for key, dartVal := range dartMap {
			if _, ok := goMap[key]; !ok {
				findings = append(findings, fmt.Sprintf("internal/core/protocol_gen.go: missing constant matching flutter/lib/core/protocol_gen.dart %s (%q)", dartNames[key], dartVal))
			}
		}
	}
	tuiData, tuiErr := os.ReadFile(filepath.Join(root, "internal", "tui", "view_chrome.go"))
	dartData, dartErr := os.ReadFile(filepath.Join(root, "flutter", "lib", "ui", "widgets", "status", "status_widgets.dart"))
	if tuiErr == nil && dartErr == nil {
		tuiStr := string(tuiData)
		dartStr := string(dartData)
		for _, ref := range []struct {
			goRef   string
			dartRef string
		}{
			{"core.LabelTabAll", "DlBitsLabels.tabAll"},
			{"core.LabelTabRunning", "DlBitsLabels.tabRunning"},
			{"core.LabelTabPending", "DlBitsLabels.tabPending"},
			{"core.LabelTabCompleted", "DlBitsLabels.tabCompleted"},
			{"core.LabelTabFailed", "DlBitsLabels.tabFailed"},
		} {
			if !strings.Contains(tuiStr, ref.goRef) {
				findings = append(findings, fmt.Sprintf("internal/tui/view_chrome.go: must reference %s", ref.goRef))
			}
			if !strings.Contains(dartStr, ref.dartRef) {
				findings = append(findings, fmt.Sprintf("flutter/lib/ui/widgets/status/status_widgets.dart: must reference %s", ref.dartRef))
			}
		}
	}
	coreData, coreErr := os.ReadFile(filepath.Join(root, "internal", "core", "types.go"))
	cfgData, cfgErr := os.ReadFile(filepath.Join(root, "flutter", "lib", "api", "models_config.dart"))
	if coreErr == nil && cfgErr == nil {
		coreStr := string(coreData)
		cfgStr := string(cfgData)
		for _, eng := range []string{"auto", "aria2", "ytdlp"} {
			if !strings.Contains(coreStr, fmt.Sprintf("%q", eng)) || !strings.Contains(cfgStr, fmt.Sprintf("'%s'", eng)) {
				findings = append(findings, fmt.Sprintf("engine constant %q out of sync between core/types.go and models_config.dart", eng))
			}
		}
		for _, st := range []string{"queued", "probing", "active", "paused", "completed", "failed", "canceled"} {
			if !strings.Contains(coreStr, fmt.Sprintf("%q", st)) || !strings.Contains(cfgStr, fmt.Sprintf("'%s'", st)) {
				findings = append(findings, fmt.Sprintf("status constant %q out of sync between core/types.go and models_config.dart", st))
			}
		}
	}
	return findings
}

var mouseRenderModalRe = regexp.MustCompile(`\brender[A-Z][A-Za-z0-9]*Modal\(`)

func checkTUISSOTFile(rel string, data []byte) []string {
	var findings []string
	if strings.HasPrefix(rel, "internal/tui/") && !strings.HasSuffix(rel, "_test.go") && strings.Count(rel, "/") == 2 {
		name := filepath.Base(rel)
		content := string(data)
		if name != "theme.go" && strings.Contains(content, "lipgloss.Color(") {
			findings = append(findings, fmt.Sprintf("%s: hardcoded lipgloss.Color( outside internal/tui/theme.go", rel))
		}
		if strings.Contains(content, `"Search title, URL, ID, engine"`) {
			findings = append(findings, fmt.Sprintf("%s: hardcoded drifted search hint (use core.LabelSearchHint)", rel))
		}
		if strings.Contains(content, `"Fetching formats..."`) {
			findings = append(findings, fmt.Sprintf("%s: hardcoded fetching formats label (use core.LabelFetchingFormats)", rel))
		}
		if name == "mouse.go" && mouseRenderModalRe.MatchString(content) {
			findings = append(findings, fmt.Sprintf("%s: mouse handler must not call render*Modal directly (use modal_bounds.go)", rel))
		}
	}
	if rel == "internal/core/parse_ytdlp.go" {
		if strings.Contains(string(data), `"Merging audio and video..."`) {
			findings = append(findings, "internal/core/parse_ytdlp.go: hardcoded merge status string (use StatusMergingProgress)")
		}
	}
	return findings
}

func checkCrossLanguageParity(root string) []string {
	var findings []string
	goCfg, goCfgErr := os.ReadFile(filepath.Join(root, "internal", "core", "protocol_gen.go"))
	goTypes, goTypesErr := os.ReadFile(filepath.Join(root, "internal", "core", "constants.go"))
	dartCfg, dartCfgErr := os.ReadFile(filepath.Join(root, "flutter", "lib", "api", "models_config.dart"))
	if goCfgErr == nil && goTypesErr == nil && dartCfgErr == nil {
		goCombined := string(goCfg) + "\n" + string(goTypes)
		dartStr := string(dartCfg)
		for _, pair := range parityLimitPairs {
			gm := pair.goRe.FindStringSubmatch(goCombined)
			dm := pair.dartRe.FindStringSubmatch(dartStr)
			if len(gm) != 2 {
				findings = append(findings, fmt.Sprintf("cross-language parity: missing Go constant %s", pair.goName))
				continue
			}
			if len(dm) != 2 {
				findings = append(findings, fmt.Sprintf("cross-language parity: missing Dart constant %s", pair.dartName))
				continue
			}
			if gm[1] != dm[1] {
				findings = append(findings, fmt.Sprintf("cross-language drift: Go %s (%s) != Dart %s (%s)", pair.goName, gm[1], pair.dartName, dm[1]))
			}
		}
	}
	for _, rel := range []string{
		filepath.Join("internal", "core", "format.go"),
		filepath.Join("flutter", "lib", "core", "format.dart"),
		filepath.Join("scripts", "bootstrap", "android", "DownloadFormatters.kt"),
	} {
		if data, err := os.ReadFile(filepath.Join(root, rel)); err == nil {
			s := string(data)
			for _, unit := range []string{"KiB", "MiB", "GiB", "TiB", "PiB", "EiB"} {
				if !strings.Contains(s, unit) {
					findings = append(findings, fmt.Sprintf("%s: missing byte unit %q", filepath.ToSlash(rel), unit))
				}
			}
		}
	}
	if themesRaw, err := os.ReadFile(filepath.Join(root, "internal", "core", "themes.json")); err == nil {
		var manifest struct {
			Order []string `json:"order"`
		}
		if json.Unmarshal(themesRaw, &manifest) == nil && len(manifest.Order) > 0 {
			for _, target := range []string{
				filepath.Join("flutter", "lib", "theme", "theme_tokens.dart"),
				filepath.Join("flutter", "lib", "theme", "theme_presets.dart"),
			} {
				if data, readErr := os.ReadFile(filepath.Join(root, target)); readErr == nil {
					s := string(data)
					for _, key := range manifest.Order {
						if !strings.Contains(s, "'"+key+"'") {
							findings = append(findings, fmt.Sprintf("%s: missing theme preset %q from internal/core/themes.json", filepath.ToSlash(target), key))
						}
					}
				}
			}
		}
	}
	return findings
}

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
	rawBorderRadiusRe = regexp.MustCompile(`BorderRadius\.circular\(\s*\d`)
	rawDropdownRe     = regexp.MustCompile(`\bDropdownButton(FormField)?\s*(<[^>]*>)?\s*\(`)
	goBestMaxHeightRe = regexp.MustCompile(`BestPresetMaxHeight\s*=\s*(\d+)`)
	dartBestMaxRe     = regexp.MustCompile(`bestMaxHeight\s*=\s*(\d+)`)
)

func checkDartDropdownConsistency(root string) []string {
	var findings []string
	libDir := filepath.Join(root, "app", "lib")
	if _, err := os.Stat(libDir); err != nil {
		return nil
	}
	walkErr := filepath.WalkDir(libDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			rel, _ := filepath.Rel(root, path)
			findings = append(findings, fmt.Sprintf("%s: walk error: %v", filepath.ToSlash(rel), err))
			return nil
		}
		if d.IsDir() || !strings.HasSuffix(path, ".dart") {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			rel, _ := filepath.Rel(root, path)
			findings = append(findings, fmt.Sprintf("%s: read error: %v", filepath.ToSlash(rel), readErr))
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		for idx, line := range strings.Split(string(data), "\n") {
			if rawDropdownRe.MatchString(line) {
				findings = append(findings, fmt.Sprintf("%s:%d: raw DropdownButton widget found; use shared InlineOptionSelector from app/lib/ui/widgets/common/option_selector.dart", rel, idx+1))
			}
		}
		return nil
	})
	if walkErr != nil {
		findings = append(findings, fmt.Sprintf("app/lib: walk error: %v", walkErr))
	}
	return findings
}

func checkDartRadiiTokens(root string) []string {
	var findings []string
	libDir := filepath.Join(root, "app", "lib")
	if _, err := os.Stat(libDir); err != nil {
		return nil
	}
	walkErr := filepath.WalkDir(libDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			rel, _ := filepath.Rel(root, path)
			findings = append(findings, fmt.Sprintf("%s: walk error: %v", filepath.ToSlash(rel), err))
			return nil
		}
		if d.IsDir() || !strings.HasSuffix(path, ".dart") {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			rel, _ := filepath.Rel(root, path)
			findings = append(findings, fmt.Sprintf("%s: read error: %v", filepath.ToSlash(rel), readErr))
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		for idx, line := range strings.Split(string(data), "\n") {
			if rawBorderRadiusRe.MatchString(line) {
				findings = append(findings, fmt.Sprintf("%s:%d: hardcoded BorderRadius.circular(...) found; use DlBitsRadii token", rel, idx+1))
			}
		}
		return nil
	})
	if walkErr != nil {
		findings = append(findings, fmt.Sprintf("app/lib: walk error: %v", walkErr))
	}
	return findings
}

func checkPresetMaxHeightParity(root string) []string {
	goData, goErr := os.ReadFile(filepath.Join(root, "internal", "core", "types.go"))
	dartData, dartErr := os.ReadFile(filepath.Join(root, "app", "lib", "api", "models_config.dart"))
	if goErr != nil || dartErr != nil {
		return nil
	}
	goMatch := goBestMaxHeightRe.FindStringSubmatch(string(goData))
	dartMatch := dartBestMaxRe.FindStringSubmatch(string(dartData))
	if len(goMatch) < 2 || len(dartMatch) < 2 {
		return []string{"missing BestPresetMaxHeight/bestMaxHeight constant for Go/Dart parity check"}
	}
	if goMatch[1] != dartMatch[1] {
		return []string{fmt.Sprintf("internal/core/types.go BestPresetMaxHeight (%s) != app/lib/api/models_config.dart bestMaxHeight (%s)", goMatch[1], dartMatch[1])}
	}
	return nil
}

func checkCanonicalLabelParity(root string) []string {
	var findings []string
	tuiData, tuiErr := os.ReadFile(filepath.Join(root, "internal", "tui", "view_chrome.go"))
	dartData, dartErr := os.ReadFile(filepath.Join(root, "app", "lib", "ui", "widgets", "status", "status_widgets.dart"))
	if tuiErr == nil && dartErr == nil {
		tuiStr := string(tuiData)
		dartStr := string(dartData)
		for _, label := range []string{"All Tasks", "Running", "Pending", "Completed", "Failed"} {
			quoted := fmt.Sprintf("%q", label)
			single := fmt.Sprintf("'%s'", label)
			if !strings.Contains(tuiStr, quoted) {
				findings = append(findings, fmt.Sprintf("internal/tui/view_chrome.go: missing canonical tab label %q", label))
			}
			if !strings.Contains(dartStr, single) {
				findings = append(findings, fmt.Sprintf("app/lib/ui/widgets/status/status_widgets.dart: missing canonical tab label %s", single))
			}
		}
	}
	coreData, coreErr := os.ReadFile(filepath.Join(root, "internal", "core", "types.go"))
	cfgData, cfgErr := os.ReadFile(filepath.Join(root, "app", "lib", "api", "models_config.dart"))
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

func checkThemeAssetParity(root string) []string {
	corePath := filepath.Join(root, "internal", "core", "themes.json")
	appPath := filepath.Join(root, "app", "assets", "themes.json")
	coreData, coreErr := os.ReadFile(corePath)
	appData, appErr := os.ReadFile(appPath)
	var findings []string
	if coreErr == nil {
		var manifest struct {
			Order    []string                   `json:"order"`
			Palettes map[string]json.RawMessage `json:"palettes"`
		}
		if err := json.Unmarshal(coreData, &manifest); err == nil {
			if len(manifest.Order)%2 != 0 {
				findings = append(findings, fmt.Sprintf("internal/core/themes.json: theme count (%d) must be even for symmetry", len(manifest.Order)))
			}
			if len(manifest.Order) != len(manifest.Palettes) {
				findings = append(findings, fmt.Sprintf("internal/core/themes.json: order count (%d) != palettes count (%d)", len(manifest.Order), len(manifest.Palettes)))
			}
		}
	}
	if coreErr == nil && appErr == nil && string(coreData) != string(appData) {
		findings = append(findings, "app/assets/themes.json does not match internal/core/themes.json; copy internal/core/themes.json to app/assets/themes.json")
	}
	return findings
}

func checkAPIRouteDocs(root string) []string {
	serverData, serverErr := os.ReadFile(filepath.Join(root, "internal", "server", "server.go"))
	docData, docErr := os.ReadFile(filepath.Join(root, ".agents", "RUNTIME.md"))
	if serverErr != nil || docErr != nil {
		return nil
	}
	routeRe := regexp.MustCompile(`apiPrefix\+"([^"]+)"`)
	docStr := string(docData)
	var findings []string
	seen := make(map[string]struct{})
	for _, match := range routeRe.FindAllStringSubmatch(string(serverData), -1) {
		route := match[1]
		if _, dup := seen[route]; dup {
			continue
		}
		seen[route] = struct{}{}
		token := route
		if strings.HasPrefix(route, "downloads/{id}/") {
			token = strings.TrimPrefix(route, "downloads/{id}/")
		}
		if !strings.Contains(docStr, token) {
			findings = append(findings, fmt.Sprintf(".agents/RUNTIME.md: missing documented /api/v1/%s route from internal/server/server.go", route))
		}
	}
	return findings
}

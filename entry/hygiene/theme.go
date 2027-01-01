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
	apiRouteRe        = regexp.MustCompile(`apiPrefix\+"([^"]+)"`)
)

func checkDartDropdownConsistency(rel string, data []byte) []string {
	var findings []string
	for idx, line := range strings.Split(string(data), "\n") {
		if rawDropdownRe.MatchString(line) {
			findings = append(findings, fmt.Sprintf("%s:%d: raw DropdownButton widget found; use shared InlineOptionSelector from flutter/lib/ui/widgets/common/option_selector.dart", rel, idx+1))
		}
	}
	return findings
}

func checkDartRadiiTokens(rel string, data []byte) []string {
	var findings []string
	for idx, line := range strings.Split(string(data), "\n") {
		if rawBorderRadiusRe.MatchString(line) {
			findings = append(findings, fmt.Sprintf("%s:%d: hardcoded BorderRadius.circular(...) found; use DlBitsRadii token", rel, idx+1))
		}
	}
	return findings
}

func checkPresetMaxHeightParity(root string) []string {
	goData, goErr := os.ReadFile(filepath.Join(root, "internal", "core", "constants.go"))
	dartData, dartErr := os.ReadFile(filepath.Join(root, "flutter", "lib", "api", "models_config.dart"))
	if goErr != nil || dartErr != nil {
		return nil
	}
	goMatch := goBestMaxHeightRe.FindStringSubmatch(string(goData))
	dartMatch := dartBestMaxRe.FindStringSubmatch(string(dartData))
	if len(goMatch) < 2 || len(dartMatch) < 2 {
		return []string{"missing BestPresetMaxHeight/bestMaxHeight constant for Go/Dart parity check"}
	}
	if goMatch[1] != dartMatch[1] {
		return []string{fmt.Sprintf("internal/core/constants.go BestPresetMaxHeight (%s) != flutter/lib/api/models_config.dart bestMaxHeight (%s)", goMatch[1], dartMatch[1])}
	}
	return nil
}

func checkThemeAssetParity(root string) []string {
	corePath := filepath.Join(root, "internal", "core", "themes.json")
	appPath := filepath.Join(root, "flutter", "assets", "themes.json")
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
			seenOrder := make(map[string]struct{}, len(manifest.Order))
			for _, name := range manifest.Order {
				if _, dup := seenOrder[name]; dup {
					findings = append(findings, fmt.Sprintf("internal/core/themes.json: duplicate theme %q in order", name))
				}
				seenOrder[name] = struct{}{}
				if _, ok := manifest.Palettes[name]; !ok {
					findings = append(findings, fmt.Sprintf("internal/core/themes.json: theme %q in order missing from palettes", name))
				}
			}
			if _, ok := manifest.Palettes["auto"]; !ok {
				findings = append(findings, "internal/core/themes.json: missing required \"auto\" palette")
			}
		}
	}
	if coreErr == nil && appErr == nil && string(coreData) != string(appData) {
		findings = append(findings, "flutter/assets/themes.json does not match internal/core/themes.json; copy internal/core/themes.json to flutter/assets/themes.json")
	}
	return findings
}

func checkAPIRouteDocs(root string) []string {
	serverData, serverErr := os.ReadFile(filepath.Join(root, "internal", "server", "server.go"))
	docData, docErr := os.ReadFile(filepath.Join(root, ".agents", "RUNTIME.md"))
	if serverErr != nil || docErr != nil {
		return nil
	}
	docStr := string(docData)
	var findings []string
	seen := make(map[string]struct{})
	for _, match := range apiRouteRe.FindAllStringSubmatch(string(serverData), -1) {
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

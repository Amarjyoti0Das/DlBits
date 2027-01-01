package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	goStrConstRe   = regexp.MustCompile(`\b([A-Z][A-Za-z0-9]*)\s*=\s*"([^"]*)"`)
	goIntConstRe   = regexp.MustCompile(`\b([A-Z][A-Za-z0-9]*)\s*=\s*(\d+)`)
	dartStrConstRe = regexp.MustCompile(`static const String ([a-z][A-Za-z0-9]*)\s*=\s*'([^']*)'`)
	dartIntConstRe = regexp.MustCompile(`static const int ([a-z][A-Za-z0-9]*)\s*=\s*(\d+)`)
	rawColorHexRe  = regexp.MustCompile(`\bColor\(\s*0x[0-9A-Fa-f]+`)
	rawDurationRe  = regexp.MustCompile(`\bDuration\(`)
	rawFontSizeRe  = regexp.MustCompile(`\bfontSize\s*:`)
)

func checkAppIdentityParity(root string, deps *depsManifest) []string {
	if deps == nil {
		return nil
	}
	var findings []string
	checkContains := func(rel, rawVal, formatted, label string) {
		if rawVal == "" {
			return
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return
		}
		if !strings.Contains(string(data), formatted) {
			findings = append(findings, fmt.Sprintf("%s: %s does not match %s (%q)", rel, label, depsFileName, formatted))
		}
	}
	checkRegex := func(rel, rawVal, name, label string) {
		if rawVal == "" {
			return
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return
		}
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\s*=\s*"` + regexp.QuoteMeta(rawVal) + `"`)
		if !re.Match(data) {
			findings = append(findings, fmt.Sprintf("%s: %s does not match %s (%q)", rel, label, depsFileName, rawVal))
		}
	}

	checkRegex("internal/core/constants.go", deps.App.Name, "AppName", "AppName")
	checkRegex("internal/core/constants.go", deps.App.Binary, "AppBinaryName", "AppBinaryName")
	checkRegex("internal/core/constants.go", deps.App.Alias, "AppAlias", "AppAlias")
	checkRegex("internal/core/constants.go", deps.App.Repo, "AppRepo", "AppRepo")
	checkRegex("internal/core/constants.go", deps.App.URL, "AppDeveloperURL", "AppDeveloperURL")

	checkContains("flutter/lib/core/protocol.dart", deps.App.Name, fmt.Sprintf("appName = '%s'", deps.App.Name), "appName")
	checkContains("flutter/lib/core/protocol.dart", deps.App.Binary, fmt.Sprintf("binaryName = '%s'", deps.App.Binary), "binaryName")
	checkContains("flutter/lib/core/protocol.dart", deps.App.Alias, fmt.Sprintf("alias = '%s'", deps.App.Alias), "alias")
	checkContains("flutter/lib/core/protocol.dart", deps.App.PackageID, fmt.Sprintf("packageId = '%s'", deps.App.PackageID), "packageId")
	checkContains("flutter/lib/core/protocol.dart", deps.App.Repo, fmt.Sprintf("repo = '%s'", deps.App.Repo), "repo")
	checkContains("flutter/lib/core/protocol.dart", deps.App.URL, fmt.Sprintf("developerUrl = '%s'", deps.App.URL), "developerUrl")

	checkContains("scripts/install.sh", deps.App.Repo, fmt.Sprintf(`REPO="%s"`, deps.App.Repo), "REPO")
	checkContains("scripts/install.ps1", deps.App.Repo, fmt.Sprintf(`$Repo = '%s'`, deps.App.Repo), "$Repo")
	checkContains("scripts/bootstrap/windows/installer.iss", deps.App.WindowsAppID, fmt.Sprintf("AppId=%s", deps.App.WindowsAppID), "AppId")
	checkContains("scripts/bootstrap/windows/installer.iss", deps.App.Name, fmt.Sprintf("AppName=%s", deps.App.Name), "AppName")

	checkContains("Makefile", deps.App.Name, fmt.Sprintf("APP_NAME ?= $(call READ_DEP,.app.name,%s)", deps.App.Name), "APP_NAME fallback")
	checkContains("Makefile", deps.App.Binary, fmt.Sprintf("APP_BINARY ?= $(call READ_DEP,.app.binary,%s)", deps.App.Binary), "APP_BINARY fallback")
	checkContains("Makefile", deps.App.Alias, fmt.Sprintf("APP_ALIAS ?= $(call READ_DEP,.app.alias,%s)", deps.App.Alias), "APP_ALIAS fallback")
	checkContains("Makefile", deps.App.Version, fmt.Sprintf("VERSION ?= $(call READ_DEP,.app.version,%s)", deps.App.Version), "VERSION fallback")
	checkContains("Makefile", deps.App.BuildNumber, fmt.Sprintf("BUILD_NUMBER ?= $(call READ_DEP,.app.build_number,%s)", deps.App.BuildNumber), "BUILD_NUMBER fallback")
	return findings
}

func checkProtocolParity(root string) []string {
	goData, goErr := os.ReadFile(filepath.Join(root, "internal", "core", "protocol.go"))
	dartData, dartErr := os.ReadFile(filepath.Join(root, "flutter", "lib", "core", "protocol.dart"))
	if goErr != nil || dartErr != nil {
		return nil
	}
	goStr := make(map[string]string)
	goNames := make(map[string]string)
	for _, m := range goStrConstRe.FindAllStringSubmatch(string(goData), -1) {
		k := strings.ToLower(m[1])
		goStr[k] = m[2]
		goNames[k] = m[1]
	}
	for _, m := range goIntConstRe.FindAllStringSubmatch(string(goData), -1) {
		k := strings.ToLower(m[1])
		goStr[k] = m[2]
		goNames[k] = m[1]
	}
	dartStr := make(map[string]string)
	dartNames := make(map[string]string)
	dartText := string(dartData)
	if idx := strings.Index(dartText, "class DlBitsProtocol"); idx >= 0 {
		dartText = dartText[idx:]
	}
	for _, m := range dartStrConstRe.FindAllStringSubmatch(dartText, -1) {
		k := strings.ToLower(m[1])
		dartStr[k] = m[2]
		dartNames[k] = m[1]
	}
	for _, m := range dartIntConstRe.FindAllStringSubmatch(dartText, -1) {
		k := strings.ToLower(m[1])
		dartStr[k] = m[2]
		dartNames[k] = m[1]
	}

	var findings []string
	for key, goVal := range goStr {
		dartVal, ok := dartStr[key]
		if !ok {
			findings = append(findings, fmt.Sprintf("flutter/lib/core/protocol.dart: missing constant matching internal/core/protocol.go %s (%q)", goNames[key], goVal))
			continue
		}
		if dartVal != goVal {
			findings = append(findings, fmt.Sprintf("protocol parity mismatch: internal/core/protocol.go %s (%q) != flutter/lib/core/protocol.dart %s (%q)", goNames[key], goVal, dartNames[key], dartVal))
		}
	}
	for key, dartVal := range dartStr {
		if strings.HasPrefix(key, "key") {
			continue
		}
		if _, ok := goStr[key]; !ok {
			findings = append(findings, fmt.Sprintf("internal/core/protocol.go: missing constant matching flutter/lib/core/protocol.dart %s (%q)", dartNames[key], dartVal))
		}
	}
	return findings
}

func checkRawAPIPrefix(rel string, data []byte) []string {
	if rel == "internal/core/protocol.go" || rel == "internal/core/protocol_gen.go" ||
		rel == "flutter/lib/core/protocol.dart" || rel == "flutter/lib/core/protocol_gen.dart" ||
		rel == "scripts/bootstrap/android/DownloadConstants.kt" || rel == "scripts/bootstrap/android/ProtocolGen.kt" {
		return nil
	}
	if strings.HasSuffix(rel, "_test.go") || strings.HasPrefix(rel, "flutter/test/") {
		return nil
	}
	isGo := strings.HasPrefix(rel, "internal/") && strings.HasSuffix(rel, ".go")
	isDart := strings.HasPrefix(rel, "flutter/lib/") && strings.HasSuffix(rel, ".dart")
	isKotlin := strings.HasPrefix(rel, "scripts/bootstrap/android/") && strings.HasSuffix(rel, ".kt")
	if !isGo && !isDart && !isKotlin {
		return nil
	}
	var findings []string
	for idx, line := range strings.Split(string(data), "\n") {
		if strings.Contains(line, "/api/v1") || strings.Contains(line, "/api/v2") {
			findings = append(findings, fmt.Sprintf("%s:%d: raw /api/v* literal outside protocol SSOT", rel, idx+1))
		}
	}
	return findings
}

func checkDartTokenGuards(rel string, data []byte) []string {
	var findings []string
	isColorSSOT := rel == "flutter/lib/theme/theme_tokens.dart" || rel == "flutter/lib/theme/theme_presets.dart"
	isDurationSSOT := rel == "flutter/lib/core/timings.dart" || rel == "flutter/lib/ui/widgets/common/motion.dart"
	isThemeSSOT := rel == "flutter/lib/theme/theme.dart" || rel == "flutter/lib/theme/text_styles.dart" || rel == "flutter/lib/theme/component_themes.dart"

	for idx, line := range strings.Split(string(data), "\n") {
		if !isColorSSOT && rawColorHexRe.MatchString(line) {
			findings = append(findings, fmt.Sprintf("%s:%d: raw Color(0x...) outside theme tokens", rel, idx+1))
		}
		if !isDurationSSOT && rawDurationRe.MatchString(line) {
			findings = append(findings, fmt.Sprintf("%s:%d: raw Duration(...) outside timings.dart/motion.dart", rel, idx+1))
		}
		if !isThemeSSOT && rawFontSizeRe.MatchString(line) {
			findings = append(findings, fmt.Sprintf("%s:%d: inline fontSize outside theme package", rel, idx+1))
		}
	}
	return findings
}

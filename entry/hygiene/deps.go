package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const depsFileName = "deps.json"

var (
	entrypointVersionRe = regexp.MustCompile(`\bvar\s+version\s*=\s*"([^"]*)"`)
	innoAppVersionRe    = regexp.MustCompile(`#define\s+AppVersion\s+"([^"]*)"`)
)

type depsManifest struct {
	App struct {
		Name         string `json:"name"`
		Binary       string `json:"binary"`
		Alias        string `json:"alias"`
		Org          string `json:"org"`
		PackageID    string `json:"package_id"`
		Repo         string `json:"repo"`
		Developer    string `json:"developer"`
		URL          string `json:"url"`
		WindowsAppID string `json:"windows_app_id"`
		License      string `json:"license"`
		Version      string `json:"version"`
		BuildNumber  string `json:"build_number"`
	} `json:"app"`
	Toolchains struct {
		Go                      string `json:"go"`
		GoDLBaseURL             string `json:"go_dl_base_url"`
		Flutter                 string `json:"flutter"`
		FlutterChannel          string `json:"flutter_channel"`
		FlutterGitURL           string `json:"flutter_git_url"`
		FlutterReleaseBaseURL   string `json:"flutter_release_base_url"`
		FlutterLinuxAMD64SHA256 string `json:"flutter_linux_amd64_sha256"`
		FlutterPluginLoader     string `json:"flutter_plugin_loader"`
		Java                    string `json:"java"`
		JavaSourceCompat        string `json:"java_source_compat"`
		Gradle                  string `json:"gradle"`
		GradleDistBaseURL       string `json:"gradle_dist_base_url"`
		AppImageToolReleaseBase string `json:"appimagetool_release_base_url"`
		AppImageToolVersion     string `json:"appimagetool_version"`
		AppImageToolAMD64SHA256 string `json:"appimagetool_amd64_sha256"`
	} `json:"toolchains"`
	GoDirectDeps       []string `json:"go_direct_deps"`
	FlutterDevDeps     []string `json:"flutter_dev_deps"`
	approved           map[string]struct{}
	approvedFlutterDev map[string]struct{}
}

func loadDepsManifest(root string) (*depsManifest, []string) {
	data, err := os.ReadFile(filepath.Join(root, depsFileName))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, []string{fmt.Sprintf("%s: missing required manifest", depsFileName)}
		}
		return nil, []string{fmt.Sprintf("%s: read error: %v", depsFileName, err)}
	}
	return parseDepsManifest(data)
}

func parseDepsManifest(data []byte) (*depsManifest, []string) {
	var m depsManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, []string{fmt.Sprintf("%s: invalid json: %v", depsFileName, err)}
	}
	m.approved = make(map[string]struct{}, len(m.GoDirectDeps))
	for _, dep := range m.GoDirectDeps {
		m.approved[dep] = struct{}{}
	}
	m.approvedFlutterDev = make(map[string]struct{}, len(m.FlutterDevDeps))
	for _, dep := range m.FlutterDevDeps {
		m.approvedFlutterDev[dep] = struct{}{}
	}
	return &m, nil
}

func checkGoMod(root string, deps *depsManifest) []string {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil
	}
	return checkGoModData(data, deps)
}

func checkGoModData(data []byte, deps *depsManifest) []string {
	var findings []string
	var allowed map[string]struct{}
	var wantGo string
	if deps != nil {
		allowed = deps.approved
		wantGo = deps.Toolchains.Go
	}
	inRequire := false

	for idx, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "require (") || strings.HasPrefix(line, "require(") {
			inRequire = true
			continue
		}
		if inRequire && line == ")" {
			inRequire = false
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "//") {
			continue
		}
		if !inRequire && fields[0] == "go" && len(fields) >= 2 && wantGo != "" && fields[1] != wantGo {
			findings = append(findings, fmt.Sprintf("go.mod:%d: go version %q does not match %s toolchains.go %q", idx+1, fields[1], depsFileName, wantGo))
			continue
		}
		var dep string
		if inRequire {
			if len(fields) < 2 {
				continue
			}
			dep = fields[0]
			if strings.Contains(line, "// indirect") {
				continue
			}
		} else if len(fields) >= 3 && fields[0] == "require" {
			if strings.Contains(line, "// indirect") {
				continue
			}
			dep = fields[1]
		} else {
			continue
		}
		if unq, unqErr := strconv.Unquote(dep); unqErr == nil {
			dep = unq
		}
		if _, ok := allowed[dep]; !ok {
			findings = append(findings, fmt.Sprintf("go.mod:%d: unapproved direct dependency %q", idx+1, dep))
		}
	}
	return findings
}

func checkPubspec(root string, deps *depsManifest) []string {
	if deps == nil || deps.App.Version == "" || deps.App.BuildNumber == "" {
		return nil
	}
	pubspecPath := filepath.Join(root, "flutter", "pubspec.yaml")
	data, err := os.ReadFile(pubspecPath)
	if err != nil {
		return nil
	}
	return checkPubspecData(data, deps)
}

func checkPubspecData(data []byte, deps *depsManifest) []string {
	var findings []string
	want := ""
	if deps != nil && deps.App.Version != "" && deps.App.BuildNumber != "" {
		want = deps.App.Version + "+" + deps.App.BuildNumber
	}

	var allowedDev map[string]struct{}
	if deps != nil {
		allowedDev = deps.approvedFlutterDev
	}

	inDeps := false
	inDevDeps := false
	depIndent := -1
	checkedVersion := false

	for idx, raw := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
		if indent == 0 {
			inDeps = false
			inDevDeps = false
			if trimmed == "dependencies:" || trimmed == "dependency_overrides:" {
				inDeps = true
				depIndent = -1
				continue
			}
			if trimmed == "dev_dependencies:" {
				inDevDeps = true
				depIndent = -1
				continue
			}
			if !checkedVersion && want != "" && strings.HasPrefix(trimmed, "version:") {
				checkedVersion = true
				got := strings.TrimSpace(strings.TrimPrefix(trimmed, "version:"))
				got = strings.Trim(got, "\"'")
				if got != want {
					findings = append(findings, fmt.Sprintf("flutter/pubspec.yaml:%d: version %q does not match %s app.version+app.build_number %q", idx+1, got, depsFileName, want))
				}
			}
			continue
		}
		if !inDeps && !inDevDeps {
			continue
		}
		if depIndent == -1 {
			depIndent = indent
		}
		if indent != depIndent {
			continue
		}
		key, _, hasColon := strings.Cut(trimmed, ":")
		if !hasColon {
			continue
		}
		dep := strings.TrimSpace(key)
		if inDeps && dep != "" && dep != "flutter" {
			findings = append(findings, fmt.Sprintf("flutter/pubspec.yaml:%d: unapproved runtime dependency %q", idx+1, dep))
		}
		if inDevDeps && dep != "" && dep != "flutter_test" {
			if _, ok := allowedDev[dep]; !ok {
				findings = append(findings, fmt.Sprintf("flutter/pubspec.yaml:%d: unapproved dev dependency %q", idx+1, dep))
			}
		}
	}
	return findings
}

func checkEntrypointVersions(root string, deps *depsManifest) []string {
	if deps == nil || deps.App.Version == "" {
		return nil
	}
	var findings []string
	for _, rel := range []string{
		filepath.Join("entry", "dlbits", "main.go"),
	} {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			continue
		}
		m := entrypointVersionRe.FindStringSubmatch(string(data))
		if len(m) != 2 {
			findings = append(findings, fmt.Sprintf("%s: missing var version = %q", filepath.ToSlash(rel), deps.App.Version))
			continue
		}
		if m[1] != deps.App.Version {
			findings = append(findings, fmt.Sprintf("%s: version %q does not match %s app.version %q", filepath.ToSlash(rel), m[1], depsFileName, deps.App.Version))
		}
	}
	issPath := filepath.Join("scripts", "bootstrap", "windows", "installer.iss")
	if data, err := os.ReadFile(filepath.Join(root, issPath)); err == nil {
		m := innoAppVersionRe.FindStringSubmatch(string(data))
		if len(m) != 2 {
			findings = append(findings, fmt.Sprintf("%s: missing #define AppVersion %q", filepath.ToSlash(issPath), deps.App.Version))
		} else if m[1] != deps.App.Version {
			findings = append(findings, fmt.Sprintf("%s: AppVersion %q does not match %s app.version %q", filepath.ToSlash(issPath), m[1], depsFileName, deps.App.Version))
		}
	}
	return findings
}

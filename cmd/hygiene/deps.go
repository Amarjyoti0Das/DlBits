package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const depsFileName = "deps.json"

type depsManifest struct {
	App struct {
		Version     string `json:"version"`
		BuildNumber string `json:"build_number"`
	} `json:"app"`
	Toolchains struct {
		Go string `json:"go"`
	} `json:"toolchains"`
	GoDirectDeps []string `json:"go_direct_deps"`
	approved     map[string]struct{}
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
	pubspecPath := filepath.Join(root, "app", "pubspec.yaml")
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

	inDeps := false
	depIndent := -1
	checkedVersion := false

	for idx, raw := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
		if indent == 0 {
			if inDeps {
				inDeps = false
			}
			if trimmed == "dependencies:" || trimmed == "dependency_overrides:" {
				inDeps = true
				depIndent = -1
				continue
			}
			if !checkedVersion && want != "" && strings.HasPrefix(trimmed, "version:") {
				checkedVersion = true
				got := strings.TrimSpace(strings.TrimPrefix(trimmed, "version:"))
				got = strings.Trim(got, "\"'")
				if got != want {
					findings = append(findings, fmt.Sprintf("app/pubspec.yaml:%d: version %q does not match %s app.version+app.build_number %q", idx+1, got, depsFileName, want))
				}
			}
			continue
		}
		if !inDeps {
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
		if dep != "" && dep != "flutter" {
			findings = append(findings, fmt.Sprintf("app/pubspec.yaml:%d: unapproved runtime dependency %q", idx+1, dep))
		}
	}
	return findings
}

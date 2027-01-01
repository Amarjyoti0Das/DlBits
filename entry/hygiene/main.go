package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	defaultModulePath = "github.com/Amarjyoti0Das/DlBits"
	htmlCommentOpen   = "<!" + "--"
	htmlCommentClose  = "--" + ">"
)

var (
	textExts = map[string]struct{}{
		".dart": {},
		".go":   {},
		".ts":   {},
		".tsx":  {},
		".js":   {},
		".css":  {},
		".md":   {},
		".json": {},
		".sh":   {},
		".ps1":  {},
		".txt":  {},
		".html": {},
		".xml":  {},
		".yml":  {},
		".yaml": {},
		".kt":   {},
		".iss":  {},
	}
	textBaseNames = map[string]struct{}{
		"LICENSE":        {},
		"go.mod":         {},
		"go.sum":         {},
		".gitignore":     {},
		"Makefile":       {},
		".gitattributes": {},
	}
	entityAndHTMLCommentExts = buildEntityExts()
	defaultSkippedDirs       = map[string]struct{}{
		"bin":     {},
		"dist":    {},
		".dlbits": {},
	}
)

func buildEntityExts() map[string]struct{} {
	out := make(map[string]struct{}, len(textExts))
	for ext := range textExts {
		if ext != ".go" {
			out[ext] = struct{}{}
		}
	}
	return out
}

func main() {
	root := "."
	if len(os.Args) == 2 {
		root = os.Args[1]
	} else if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: hygiene [root]")
		os.Exit(2)
	}

	findings := checkRepo(root)
	if len(findings) > 0 {
		for _, f := range findings {
			fmt.Fprintln(os.Stderr, f)
		}
		os.Exit(1)
	}
}

func checkRepo(root string) []string {
	var findings []string
	modPath := readModulePath(root)
	skipDirs := loadSkippedDirs(root)
	deps, depsFindings := loadDepsManifest(root)
	findings = append(findings, depsFindings...)
	findings = append(findings, checkGoMod(root, deps)...)
	findings = append(findings, checkPubspec(root, deps)...)
	findings = append(findings, checkEntrypointVersions(root, deps)...)
	findings = append(findings, checkAppIdentityParity(root, deps)...)
	findings = append(findings, checkProtocolParity(root)...)
	findings = append(findings, checkPresetMaxHeightParity(root)...)
	findings = append(findings, checkCanonicalLabelParity(root)...)
	findings = append(findings, checkClassifierParity(root)...)
	findings = append(findings, checkCrossLanguageParity(root)...)
	findings = append(findings, checkThemeAssetParity(root)...)
	findings = append(findings, checkAPIRouteDocs(root)...)

	err := filepath.WalkDir(root, func(fullPath string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			findings = append(findings, fmt.Sprintf("%s: walk error: %v", fullPath, walkErr))
			return nil
		}

		relRaw, err := filepath.Rel(root, fullPath)
		if err != nil {
			findings = append(findings, fmt.Sprintf("%s: rel error: %v", fullPath, err))
			return nil
		}
		rel := filepath.ToSlash(relRaw)

		if d.IsDir() {
			if rel == "." {
				return nil
			}
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			if _, skip := skipDirs[rel]; skip {
				return filepath.SkipDir
			}
			entries, readErr := os.ReadDir(fullPath)
			if readErr != nil {
				findings = append(findings, fmt.Sprintf("%s: read dir error: %v", rel, readErr))
				return nil
			}
			if len(entries) == 0 {
				findings = append(findings, fmt.Sprintf("%s: empty directory", rel))
			}
			return nil
		}

		if !d.Type().IsRegular() {
			return nil
		}

		name := d.Name()
		ext := strings.ToLower(filepath.Ext(name))
		_, extTracked := textExts[ext]
		_, baseTracked := textBaseNames[name]
		if !extTracked && !baseTracked {
			return nil
		}

		data, readErr := os.ReadFile(fullPath)
		if readErr != nil {
			findings = append(findings, fmt.Sprintf("%s: read error: %v", rel, readErr))
			return nil
		}

		findings = append(findings, checkTextEncoding(rel, data)...)

		if _, checkHTML := entityAndHTMLCommentExts[ext]; checkHTML {
			findings = append(findings, checkEntitiesAndHTMLComments(rel, data)...)
		}

		if ext == ".json" && !json.Valid(data) {
			findings = append(findings, fmt.Sprintf("%s: invalid json", rel))
		}

		if ext == ".sh" {
			findings = append(findings, checkShellComments(rel, data)...)
		}

		if ext == ".ps1" {
			findings = append(findings, checkPowerShellComments(rel, data)...)
		}

		if ext == ".dart" || ext == ".ts" || ext == ".tsx" || ext == ".js" || ext == ".css" || ext == ".kt" {
			findings = append(findings, checkCStyleComments(rel, ext, data)...)
		}

		if ext == ".go" {
			findings = append(findings, checkGoFile(modPath, rel, fullPath, data, deps)...)
			findings = append(findings, checkTUISSOTFile(rel, data)...)
			findings = append(findings, checkRawAPIPrefix(rel, data)...)
		}

		if ext == ".dart" && strings.HasPrefix(rel, "flutter/lib/") {
			findings = append(findings, checkDartRadiiTokens(rel, data)...)
			findings = append(findings, checkDartDropdownConsistency(rel, data)...)
			findings = append(findings, checkDartTokenGuards(rel, data)...)
			findings = append(findings, checkRawAPIPrefix(rel, data)...)
		}

		if ext == ".kt" && strings.HasPrefix(rel, "scripts/bootstrap/android/") {
			findings = append(findings, checkRawAPIPrefix(rel, data)...)
		}

		if ext == ".md" {
			findings = append(findings, checkMarkdownLinks(root, rel, fullPath, data)...)
			findings = append(findings, checkSkillFile(root, rel, data)...)
		}

		return nil
	})
	if err != nil {
		findings = append(findings, fmt.Sprintf("walk error: %v", err))
	}

	sort.Strings(findings)
	return findings
}

func loadSkippedDirs(root string) map[string]struct{} {
	skip := make(map[string]struct{}, len(defaultSkippedDirs))
	for dir := range defaultSkippedDirs {
		skip[dir] = struct{}{}
	}
	data, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		return skip
	}
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if !strings.HasSuffix(line, "/") {
			continue
		}
		line = strings.TrimPrefix(line, "/")
		line = strings.TrimSuffix(line, "/")
		if line == "" || strings.ContainsAny(line, "*?[") {
			continue
		}
		skip[filepath.ToSlash(filepath.Clean(line))] = struct{}{}
	}
	return skip
}

func readModulePath(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return defaultModulePath
	}
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		fields := strings.Fields(trimmed)
		if len(fields) >= 2 && fields[0] == "module" {
			raw := fields[1]
			if unq, unqErr := strconv.Unquote(raw); unqErr == nil {
				return unq
			}
			if raw != "" {
				return raw
			}
		}
	}
	return defaultModulePath
}

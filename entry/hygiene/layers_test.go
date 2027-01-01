package main

import (
	"strings"
	"testing"
)

func TestCheckGoFileEnforcesHygieneRules(t *testing.T) {
	const mod = "github.com/Amarjyoti0Das/DlBits"
	cases := []struct {
		name  string
		rel   string
		data  string
		want  string
		clean bool
	}{
		{
			name: "no init in production code",
			rel:  "internal/core/state.go",
			data: "package core\n\nfunc init() {}\n",
			want: "init function not allowed",
		},
		{
			name:  "init allowed in tests",
			rel:   "internal/core/state_test.go",
			data:  "package core\n\nimport \"" + mod + "/internal/core\"\n\nfunc init() { _ = core.AppDirName }\n",
			clean: true,
		},
		{
			name:  "approved charmbracelet import",
			rel:   "internal/tui/view.go",
			data:  "package tui\n\nimport \"github.com/charmbracelet/bubbletea\"\n\nvar _ tea.Model\n",
			clean: true,
		},
		{
			name: "unapproved charmbracelet import",
			rel:  "internal/tui/view.go",
			data: "package tui\n\nimport \"github.com/charmbracelet/huh\"\n",
			want: "github.com/charmbracelet/huh",
		},
		{
			name: "module relative import rejected",
			rel:  "internal/app/service.go",
			data: "package app\n\nimport \"internal/core\"\n",
			want: "\"internal/core\"",
		},
		{
			name: "unscoped package location",
			rel:  "entry/extra/main.go",
			data: "package main\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint\n",
			want: "unscoped package location",
		},
	}

	deps := testDepsManifest(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			findings := checkGoFile(mod, tc.rel, tc.rel, []byte(tc.data), deps)
			if tc.clean {
				if len(findings) != 0 {
					t.Fatalf("expected no findings, got:\n%s", strings.Join(findings, "\n"))
				}
				return
			}
			assertHasFinding(t, findings, tc.rel, tc.want)
		})
	}
}

func TestCheckGoFileAllowsDirectivesAndRejectsComments(t *testing.T) {
	mod := "example.com/dlbits"
	src := "/" + "/go:build linux\n\npackage core\n\nimport _ \"embed\"\n\n/" + "/go:embed themes.json\nvar raw []byte\n"
	findings := checkGoFile(mod, "internal/core/x.go", "internal/core/x.go", []byte(src), nil)
	if len(findings) != 0 {
		t.Fatalf("expected directives allowed, got: %v", findings)
	}
	commented := "package core\n\n/" + "/ concise doc comment\nvar x = 1\n"
	findings = checkGoFile(mod, "internal/core/y.go", "internal/core/y.go", []byte(commented), nil)
	assertHasFinding(t, findings, "internal/core/y.go", "go comment not allowed")
}

func TestLayerRuleOrder(t *testing.T) {
	procIdx, engIdx := -1, -1
	for i, rule := range layerRules {
		if rule.pkg == "internal/engine/procutil" {
			procIdx = i
		}
		if rule.pkg == "internal/engine" {
			engIdx = i
		}
	}
	if procIdx < 0 || engIdx < 0 || procIdx > engIdx {
		t.Fatalf("internal/engine/procutil (%d) must precede internal/engine (%d)", procIdx, engIdx)
	}
}

func TestIsForbiddenCoreStdlib(t *testing.T) {
	for _, imp := range []string{"os", "io/fs", "syscall", "log", "log/slog", "database/sql", "net/http"} {
		if !isForbiddenCoreStdlib(imp) {
			t.Errorf("isForbiddenCoreStdlib(%q) = false, want true", imp)
		}
	}
	for _, imp := range []string{"fmt", "strings", "net/url", "net/netip", "encoding/json"} {
		if isForbiddenCoreStdlib(imp) {
			t.Errorf("isForbiddenCoreStdlib(%q) = true, want false", imp)
		}
	}
}

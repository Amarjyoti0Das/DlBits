package main

import (
	"strings"
	"testing"
)

func testDepsManifest(t *testing.T) *depsManifest {
	t.Helper()
	deps, findings := parseDepsManifest([]byte(`{
		"app": {"version": "0.1.0", "build_number": "1"},
		"toolchains": {"go": "1.24.4"},
		"go_direct_deps": [
			"github.com/charmbracelet/bubbles",
			"github.com/charmbracelet/bubbletea",
			"github.com/charmbracelet/lipgloss"
		],
		"flutter_dev_deps": [
			"flutter_lints"
		]
	}`))
	if len(findings) != 0 {
		t.Fatalf("unexpected manifest findings: %v", findings)
	}
	return deps
}

func TestCheckGoModData(t *testing.T) {
	deps := testDepsManifest(t)
	cases := []struct {
		name  string
		data  string
		want  string
		clean bool
	}{
		{
			name:  "approved direct dependencies and matching go version",
			data:  "module example.com/m\n\ngo 1.24.4\n\nrequire (\n\tgithub.com/charmbracelet/bubbletea v1.3.11\n\tgithub.com/charmbracelet/bubbles v1.0.1\n\tgithub.com/charmbracelet/lipgloss v1.1.1\n\tgithub.com/atotto/clipboard v0.1.4 // indirect\n)\n",
			clean: true,
		},
		{
			name: "go version mismatch",
			data: "module example.com/m\n\ngo 1.23.0\n",
			want: "does not match deps.json toolchains.go",
		},
		{
			name: "unapproved direct dependency in block",
			data: "module example.com/m\n\nrequire (\n\tgithub.com/spf13/cobra v1.0.0\n)\n",
			want: "github.com/spf13/cobra",
		},
		{
			name: "unapproved charmbracelet dependency",
			data: "module example.com/m\n\nrequire github.com/charmbracelet/huh v0.1.0\n",
			want: "github.com/charmbracelet/huh",
		},
		{
			name: "unapproved single-line dependency",
			data: "module example.com/m\n\nrequire example.com/unapproved v1.2.3\n",
			want: "example.com/unapproved",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			findings := checkGoModData([]byte(tc.data), deps)
			if tc.clean {
				if len(findings) != 0 {
					t.Fatalf("expected no findings, got:\n%s", strings.Join(findings, "\n"))
				}
				return
			}
			assertHasFinding(t, findings, "go.mod", tc.want)
		})
	}
}

func TestCheckPubspecData(t *testing.T) {
	deps := testDepsManifest(t)
	valid := "name: dlbits\nversion: 0.1.0+1\n\ndependencies:\n  flutter:\n    sdk: flutter\n\ndev_dependencies:\n  flutter_test:\n    sdk: flutter\n"
	if findings := checkPubspecData([]byte(valid), deps); len(findings) != 0 {
		t.Fatalf("expected no findings, got: %v", findings)
	}
	findings := checkPubspecData([]byte("name: dlbits\nversion: 0.2.0+3\n"), deps)
	assertHasFinding(t, findings, "flutter/pubspec.yaml", "does not match deps.json")

	extraDep := "name: dlbits\nversion: 0.1.0+1\n\ndependencies:\n  flutter:\n    sdk: flutter\n  http: ^1.2.0\n\ndev_dependencies:\n  flutter_test:\n    sdk: flutter\n"
	depFindings := checkPubspecData([]byte(extraDep), deps)
	assertHasFinding(t, depFindings, "flutter/pubspec.yaml", "unapproved runtime dependency \"http\"")

	approvedDev := "name: dlbits\nversion: 0.1.0+1\n\ndependencies:\n  flutter:\n    sdk: flutter\n\ndev_dependencies:\n  flutter_test:\n    sdk: flutter\n  flutter_lints: ^6.0.0\n"
	if findings := checkPubspecData([]byte(approvedDev), deps); len(findings) != 0 {
		t.Fatalf("expected approved dev dependency to pass, got: %v", findings)
	}

	extraDev := "name: dlbits\nversion: 0.1.0+1\n\ndependencies:\n  flutter:\n    sdk: flutter\n\ndev_dependencies:\n  flutter_test:\n    sdk: flutter\n  mockito: ^5.0.0\n"
	devFindings := checkPubspecData([]byte(extraDev), deps)
	assertHasFinding(t, devFindings, "flutter/pubspec.yaml", "unapproved dev dependency \"mockito\"")
}

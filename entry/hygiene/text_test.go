package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckPowerShellComments(t *testing.T) {
	cases := []struct {
		name  string
		data  string
		count int
	}{
		{"clean script", "Write-Host 'ok'\nWrite-Host \"a # b\"\n", 0},
		{"line comment", "Write-Host 'ok' # bad\n", 1},
		{"block comment single line", "Write-Host 'ok' " + "<#" + " bad " + "#>" + "\n", 1},
		{"block comment multiline", "<#" + "\nblock body\n" + "#>" + "\nWrite-Host 'ok'\n", 1},
		{"block marker inside string", "Write-Host '<#" + " not a comment " + "#>'\n", 0},
		{"line comment after block", "<#" + "\nblock body\n" + "#> Write-Host 'ok' # bad\n", 2},
		{"backtick escaped quote", "Write-Host \"a `\" # b\"\n", 0},
		{"doubled single quote", "Write-Host 'it''s # ok'\n", 0},
		{"backtick escaped hash", "Write-Host a `# b\n", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			findings := checkPowerShellComments("test.ps1", []byte(tc.data))
			if len(findings) != tc.count {
				t.Fatalf("expected %d findings, got %d: %v", tc.count, len(findings), findings)
			}
		})
	}
}

func TestCheckShellComments(t *testing.T) {
	cases := []struct {
		name  string
		data  string
		count int
	}{
		{"allowed shebang", "#!/usr/bin/env bash\nset -euo pipefail\n", 0},
		{"param expansion", "#!/usr/bin/env bash\necho ${#PATH}\necho \"${#PATH}\"\n", 0},
		{"comment after close paren", "#!/bin/sh\n( echo ok )" + " # trailing\n", 1},
		{"inline comment after brace", "#!/bin/sh\n{ echo ok; }" + " # trailing\n", 1},
		{"hash in word", "#!/bin/sh\necho foo#bar\n", 0},
		{"inline comment", "#!/bin/sh\necho ok # trailing\n", 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			findings := checkShellComments("test.sh", []byte(tc.data))
			if len(findings) != tc.count {
				t.Fatalf("expected %d findings, got %d: %v", tc.count, len(findings), findings)
			}
		})
	}
}

func TestCheckMarkdownLinks(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, root, "guide.md", "# Guide\n")
	writeTestFile(t, root, "AGENTS.md", "# Agents\n")
	writeTestFile(t, root, "README.md", "# Root\n")
	writeTestFile(t, root, ".agents/GUIDE.md", "# Guide\n")

	cases := []struct {
		name  string
		data  string
		clean bool
	}{
		{"basic relative link", "[guide](guide.md)\n", true},
		{"parenthesized target", "[guide](guide(1).md)\n", false},
		{"inline code skipped", "`[missing](no.md)`\n", true},
		{"fenced code skipped", "```md\n[missing](no.md)\n```\n", true},
		{"external scheme skipped", "[site](https://example.com/a(b))\n", true},
		{"mailto skipped", "[mail](mailto:a@example.com)\n", true},
		{"reference link valid", "[guide][g]\n\n[g]: guide.md\n", true},
		{"reference link broken", "[guide][g]\n\n[g]: missing.md\n", false},
		{"fragment and title", "[guide](guide.md#section \"Title\")\n", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			findings := checkMarkdownLinks(root, "README.md", filepath.Join(root, "README.md"), []byte(tc.data))
			if tc.clean && len(findings) != 0 {
				t.Fatalf("expected no findings, got:\n%s", strings.Join(findings, "\n"))
			}
			if !tc.clean && len(findings) == 0 {
				t.Fatal("expected a broken link finding")
			}
		})
	}
}

func TestCheckRepoScansMakeAndGitignore(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, root, "go.mod", "module example.com/m\n\ngo 1.24\n")
	writeTestFile(t, root, "deps.json", "{}\n")
	writeTestFile(t, root, ".gitignore", "dist/\n")
	writeTestFile(t, root, "Makefile", "all:\r\necho bad\r\n")
	writeTestFile(t, root, ".gitattributes", "* text=auto eol=lf\n")

	findings := checkRepo(root)
	assertHasFinding(t, findings, "Makefile", "CRLF")
	if len(findings) != 2 {
		t.Fatalf("expected only the Makefile CRLF findings, got:\n%s", strings.Join(findings, "\n"))
	}
}

func TestLoadSkippedDirsReadsGitignore(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("dist/\n/tmp/cache/\n*.log\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	skip := loadSkippedDirs(root)
	for _, want := range []string{"bin", "dist", "tmp/cache"} {
		if _, ok := skip[want]; !ok {
			t.Errorf("expected %q in skipped dirs", want)
		}
	}
}

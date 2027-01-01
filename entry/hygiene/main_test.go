package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func assertHasFinding(t *testing.T, findings []string, wantPath, wantSubstr string) {
	t.Helper()
	for _, f := range findings {
		if strings.Contains(f, wantPath) && strings.Contains(strings.ToLower(f), strings.ToLower(wantSubstr)) {
			return
		}
	}
	t.Errorf("expected finding containing path %q and %q, got:\n%s", wantPath, wantSubstr, strings.Join(findings, "\n"))
}

func TestCheckRepoPassesCleanTree(t *testing.T) {
	root := t.TempDir()
	const mod = "github.com/Amarjyoti0Das/DlBits"

	writeTestFile(t, root, depsFileName, `{"app":{"version":"0.1.0","build_number":"1"},"toolchains":{"go":"1.24"},"go_direct_deps":["github.com/charmbracelet/bubbletea","github.com/charmbracelet/bubbles","github.com/charmbracelet/lipgloss"]}`)
	writeTestFile(t, root, "go.mod", "module "+mod+"\n\ngo 1.24\n")
	writeTestFile(t, root, "AGENTS.md", "# Agents\n\nSee [guide](.agents/GUIDE.md) and [readme](README.md).\n")
	writeTestFile(t, root, ".agents/GUIDE.md", "# Guide\n\nSee [root](../AGENTS.md).\n")
	writeTestFile(t, root, "README.md", "# DlBits\n\nSee [agents](AGENTS.md#agents) and [site](https://example.com).\n")
	writeTestFile(t, root, ".devcontainer/devcontainer.json", "{\n  \"name\": \"dev\"\n}\n")
	writeTestFile(t, root, "scripts/check.sh", "#!/usr/bin/env bash\nset -euo pipefail\necho \"a # b\"\necho \"${#PATH}\"\necho ${#PATH}\n")
	writeTestFile(t, root, "scripts/posix.sh", "#!/bin/sh\necho ok\n")
	writeTestFile(t, root, "scripts/bash.sh", "#!/bin/bash\necho ok\n")
	writeTestFile(t, root, "internal/core/model.go", "package core\n\nimport (\n\t\"net/netip\"\n\t\"net/url\"\n\t\"strings\"\n)\n\nfunc Valid(raw string) bool {\n\t_ = netip.Addr{}\n\tu, err := url.Parse(raw)\n\treturn err == nil && strings.HasPrefix(u.String(), \"https:\")\n}\n")
	writeTestFile(t, root, "internal/core/model_test.go", "package core_test\n\nimport (\n\t\"testing\"\n\t\""+mod+"/internal/core\"\n)\n\nfunc TestValid(t *testing.T) {\n\tif !core.Valid(\"https://example.com\") {\n\t\tt.Fatal(\"invalid\")\n\t}\n}\n")
	writeTestFile(t, root, "internal/engine/procutil/buf.go", "package procutil\n\nimport \""+mod+"/internal/core\"\n\nfunc Check() bool {\n\treturn core.Valid(\"https://example.com\")\n}\n")
	writeTestFile(t, root, "internal/engine/aria2/client.go", "package aria2\n\nimport (\n\t\"net/http\"\n\t\""+mod+"/internal/core\"\n\t\""+mod+"/internal/engine/procutil\"\n)\n\nfunc Ping() bool {\n\t_ = http.MethodGet\n\treturn core.Valid(\"https://example.com\") && procutil.Check()\n}\n")
	writeTestFile(t, root, "internal/storage/store.go", "package storage\n\nimport (\n\t\"os\"\n\t\""+mod+"/internal/core\"\n)\n\nfunc Ok() bool {\n\t_ = os.DevNull\n\treturn core.Valid(\"https://example.com\")\n}\n")
	writeTestFile(t, root, "internal/app/service.go", "package app\n\nimport (\n\t\""+mod+"/internal/core\"\n\t\""+mod+"/internal/engine/aria2\"\n\t\""+mod+"/internal/storage\"\n)\n\nfunc Run() bool {\n\treturn core.Valid(\"https://example.com\") && aria2.Ping() && storage.Ok()\n}\n")
	writeTestFile(t, root, "internal/tui/view.go", "package tui\n\nimport (\n\t\"github.com/charmbracelet/bubbletea\"\n\t\""+mod+"/internal/app\"\n\t\""+mod+"/internal/core\"\n)\n\nfunc View() string {\n\tvar _ tea.Model\n\tif app.Run() && core.Valid(\"https://example.com\") {\n\t\treturn \"\\u256d\\u2500\\u256e\"\n\t}\n\treturn \"\"\n}\n")
	writeTestFile(t, root, "internal/core/directive.go", "//go:build !windows\n\npackage core\n\nfunc HasDirective() bool {\n\treturn true\n}\n")
	writeTestFile(t, root, "flutter/lib/ok.dart", "const url = 'https://example.com';\nconst raw = r'http://example.com/*not*/';\n")
	writeTestFile(t, root, "webui/src/ok.ts", "export const endpoint = \"https://example.com\";\n")
	writeTestFile(t, root, "webui/src/ok.css", ".bg { background-image: url(https://example.com/a.png); }\n")
	writeTestFile(t, root, "scripts/bootstrap/android/Ok.kt", "val u = \"https://example.com\"\n")
	writeTestFile(t, root, "internal/server/server.go", "package server\n\nimport (\n\t\"net/http\"\n\t\""+mod+"/internal/app\"\n\t\""+mod+"/internal/core\"\n)\n\nfunc Serve() bool {\n\t_ = http.MethodGet\n\tvar _ app.Service\n\treturn core.SanitizeText(\"ok\") == \"ok\"\n}\n")
	writeTestFile(t, root, "internal/cli/cli.go", "package cli\n\nimport (\n\t\"github.com/charmbracelet/bubbletea\"\n\t\""+mod+"/internal/app\"\n\t\""+mod+"/internal/server\"\n\t\""+mod+"/internal/tui\"\n)\n\nfunc Run() {\n\tvar _ tea.Model\n\t_ = app.Run\n\t_ = server.Serve\n\t_ = tui.View\n}\n")
	writeTestFile(t, root, "entry/dlbits/main.go", "package main\n\nimport \""+mod+"/internal/cli\"\n\nvar version = \"0.1.0\"\n\nfunc main() {\n\t_ = cli.Run\n}\n")
	writeTestFile(t, root, "scripts/install.ps1", "Write-Host 'ok'\n")

	for _, ignored := range []string{".git", "bin", "dist", ".dlbits"} {
		if err := os.MkdirAll(filepath.Join(root, ignored), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", ignored, err)
		}
	}

	findings := checkRepo(root)
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings on clean tree, got %d:\n%s", len(findings), strings.Join(findings, "\n"))
	}
}

func TestCheckRepoDetectsViolations(t *testing.T) {
	root := t.TempDir()
	const mod = "github.com/Amarjyoti0Das/DlBits"
	const (
		emDash      = "\xe2\x80\x94"
		invalidUTF8 = "\xff\xfe"
		ctrlByte    = "\x01"
		entMdash    = "&" + "mdash;"
		entNbsp     = "&" + "nbsp;"
		entNum      = "&" + "#123;"
		htmlOpen    = "<!" + "--"
		htmlClose   = "--" + ">"
		lineCmt     = "/" + "/"
		blkOpen     = "/" + "*"
		blkClose    = "*" + "/"
	)

	writeTestFile(t, root, "go.mod", "module "+mod+"\n\ngo 1.24\n\nrequire example.com/unapproved v1.0.0\n")

	writeTestFile(t, root, "badutf8.go", "package p\n\nvar S = \""+invalidUTF8+"\"\n")
	writeTestFile(t, root, "badutf8.md", "# Title "+invalidUTF8+"\n")
	writeTestFile(t, root, "badctrl.txt", "a"+ctrlByte+"b\n")
	writeTestFile(t, root, "badutf8.sh", "#!/bin/sh\necho \""+invalidUTF8+"\"\n")

	writeTestFile(t, root, "crlf.go", "package p\r\n")
	writeTestFile(t, root, "crlf.md", "# Title\r\n")
	writeTestFile(t, root, "crlf.json", "{}\r\n")
	writeTestFile(t, root, "crlf.sh", "#!/bin/sh\necho ok\r\n")
	writeTestFile(t, root, "cr.ps1", "Write-Host 'a'\rWrite-Host 'b'\x01\x02\n")
	writeTestFile(t, root, "bad.ps1", "Write-Host '"+emDash+"' "+entNbsp+"\n# bad comment\n")

	writeTestFile(t, root, "emdash.md", "word "+emDash+" word\n")
	writeTestFile(t, root, "emdash.txt", "word "+emDash+" word\n")
	writeTestFile(t, root, "ent1.md", "a "+entMdash+" b\n")
	writeTestFile(t, root, "ent2.md", "a "+entNbsp+" b\n")
	writeTestFile(t, root, "ent3.txt", "a "+entNum+" b\n")

	writeTestFile(t, root, "htmlopen.md", htmlOpen+" note "+htmlClose+"\n")
	writeTestFile(t, root, "htmlclose.txt", "orphan "+htmlClose+"\n")
	writeTestFile(t, root, "bad.yml", "msg: "+htmlOpen+" cmt "+htmlClose+"\n")
	writeTestFile(t, root, "ent.yaml", "msg: "+entNbsp+"\n")
	writeTestFile(t, root, "badjson.json", "{\n  "+lineCmt+" bad\n  \"a\": 1\n}\n")

	writeTestFile(t, root, "badsh1.sh", "#!/usr/bin/env bash\n# bad comment\necho ok\n")
	writeTestFile(t, root, "badsh2.sh", "#!/bin/sh\necho ok # trailing comment\n")
	writeTestFile(t, root, "badblock.ps1", "<#"+blkOpen+" bad "+blkClose+"#>\nWrite-Host 'ok'\n")
	writeTestFile(t, root, "Makefile", "all:\r\necho bad\r\n")
	writeTestFile(t, root, "internal/core/init_bad.go", "package core\n\nfunc init() {}\n")
	writeTestFile(t, root, "internal/core/comment_bad.go", "package core\n\n"+lineCmt+" bad comment\nvar X = 1\n")
	writeTestFile(t, root, "internal/core/block_bad.go", "package core\n\n"+blkOpen+" block "+blkClose+"\nvar Y = 1\n")
	writeTestFile(t, root, "internal/core/nonascii_bad.go", "package core\n\nvar Z = \"\u2022\"\n")
	writeTestFile(t, root, "flutter/lib/comment_bad.dart", "final a = 1; "+lineCmt+" bad\n")
	writeTestFile(t, root, "webui/src/comment_bad.ts", "export const a = 1; "+blkOpen+" bad "+blkClose+"\n")
	writeTestFile(t, root, "webui/src/comment_bad.css", ".a { color: red; "+blkOpen+" bad "+blkClose+" }\n")
	writeTestFile(t, root, "scripts/bootstrap/android/CommentBad.kt", "val a = 1 "+lineCmt+" bad\n")
	writeTestFile(t, root, "nonascii.md", "bullet \u2022 here\n")

	writeTestFile(t, root, "internal/core/bad_io.go", "package core\n\nimport (\n\t\"io/fs\"\n\t\"net\"\n\t\"net/http\"\n\t\"os\"\n\t\"os/exec\"\n\t\"plugin\"\n\t\"syscall\"\n\t\"github.com/charmbracelet/bubbletea\"\n\t\""+mod+"/internal/app\"\n)\n\nvar _ = []any{fs.ErrNotExist, net.ErrClosed, http.MethodGet, os.DevNull, exec.ErrNotFound, plugin.ErrNoSymbol, syscall.EPERM, tea.Quit, app.Run}\n")
	writeTestFile(t, root, "internal/engine/procutil/bad.go", "package procutil\n\nimport \""+mod+"/internal/engine/aria2\"\n\nvar _ = aria2.Ping\n")
	writeTestFile(t, root, "internal/engine/aria2/bad.go", "package aria2\n\nimport (\n\t\""+mod+"/internal/storage\"\n\t\""+mod+"/internal/engine/ytdlp\"\n\t\""+mod+"/internal/app\"\n\t\""+mod+"/internal/tui\"\n\t\"github.com/charmbracelet/bubbletea\"\n)\n\nvar _ = []any{storage.Ok, ytdlp.X, app.Run, tui.View, tea.Quit}\n")
	writeTestFile(t, root, "internal/storage/bad.go", "package storage\n\nimport (\n\t\""+mod+"/internal/engine/aria2\"\n\t\""+mod+"/internal/app\"\n\t\""+mod+"/internal/tui\"\n\t\"github.com/charmbracelet/lipgloss\"\n)\n\nvar _ = []any{aria2.Ping, app.Run, tui.View, lipgloss.NewStyle}\n")
	writeTestFile(t, root, "internal/app/bad.go", "package app\n\nimport (\n\t\""+mod+"/internal/tui\"\n\t\"github.com/charmbracelet/bubbletea\"\n)\n\nvar _ = []any{tui.View, tea.Quit}\n")
	writeTestFile(t, root, "internal/tui/bad.go", "package tui\n\nimport (\n\t\""+mod+"/internal/engine/aria2\"\n\t\""+mod+"/internal/storage\"\n\t\"example.com/unapproved\"\n)\n\nvar _ = []any{aria2.Ping, storage.Ok, unapproved.X}\n")
	writeTestFile(t, root, "internal/misc/bad_hygiene.go", "package misc\n\nimport \""+mod+"/entry/hygiene\"\n\nvar _ = hygiene.Check\n")
	writeTestFile(t, root, "entry/dlbits/bad_hygiene.go", "package main\n\nimport \""+mod+"/entry/hygiene\"\n\nvar _ = hygiene.Check\n")
	writeTestFile(t, root, "entry/dlbits/bad_layer.go", "package main\n\nimport (\n\t\"github.com/charmbracelet/bubbletea\"\n\t\""+mod+"/internal/tui\"\n)\n\nvar _ = []any{tui.View, tea.Quit}\n")
	writeTestFile(t, root, "internal/cli/bad_layer.go", "package cli\n\nimport \"example.com/unapproved\"\n\nvar _ = unapproved.X\n")
	writeTestFile(t, root, "internal/server/bad_layer.go", "package server\n\nimport (\n\t\"github.com/charmbracelet/bubbletea\"\n\t\""+mod+"/internal/storage\"\n\t\""+mod+"/internal/tui\"\n)\n\nvar _ = []any{tea.Quit, storage.Ok, tui.View}\n")
	writeTestFile(t, root, "entry/hygiene/bad_layer.go", "package main\n\nimport \"github.com/charmbracelet/bubbletea\"\n\nvar _ = tea.Quit\n")
	writeTestFile(t, root, "flutter/bad.md", "word \xe2\x80\x94 word <!-- comment -->\n")

	if err := os.MkdirAll(filepath.Join(root, "empty_dir"), 0o755); err != nil {
		t.Fatalf("mkdir empty_dir: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "sub", "bin"), 0o755); err != nil {
		t.Fatalf("mkdir sub/bin: %v", err)
	}

	writeTestFile(t, root, "AGENTS.md", "See [missing](no_such_agents.md).\n")
	writeTestFile(t, root, ".agents/GUIDE.md", "See [missing](../no_such_guide.md).\n")
	writeTestFile(t, root, "README.md", "See [missing](no_such_readme.md).\n")

	findings := checkRepo(root)

	assertHasFinding(t, findings, "badutf8.go", "invalid utf-8")
	assertHasFinding(t, findings, "badutf8.md", "invalid utf-8")
	assertHasFinding(t, findings, "badctrl.txt", "control character")
	assertHasFinding(t, findings, "badutf8.sh", "invalid utf-8")

	assertHasFinding(t, findings, "crlf.go", "crlf")
	assertHasFinding(t, findings, "crlf.md", "crlf")
	assertHasFinding(t, findings, "crlf.json", "crlf")
	assertHasFinding(t, findings, "crlf.sh", "crlf")
	assertHasFinding(t, findings, "cr.ps1", "cr line ending")
	assertHasFinding(t, findings, "cr.ps1", "control character 0x01")
	assertHasFinding(t, findings, "cr.ps1", "control character 0x02")
	assertHasFinding(t, findings, "bad.ps1", "em dash")
	assertHasFinding(t, findings, "bad.ps1", "html entity")
	assertHasFinding(t, findings, "bad.ps1", "powershell comment")

	assertHasFinding(t, findings, "emdash.md", "em dash")
	assertHasFinding(t, findings, "emdash.txt", "em dash")
	assertHasFinding(t, findings, "ent1.md", "html entity")
	assertHasFinding(t, findings, "ent2.md", "html entity")
	assertHasFinding(t, findings, "ent3.txt", "html entity")

	assertHasFinding(t, findings, "htmlopen.md", "html comment")
	assertHasFinding(t, findings, "htmlclose.txt", "html comment")
	assertHasFinding(t, findings, "bad.yml", "html comment")
	assertHasFinding(t, findings, "ent.yaml", "html entity")
	assertHasFinding(t, findings, "badjson.json", "json")

	assertHasFinding(t, findings, "badsh1.sh", "comment")
	assertHasFinding(t, findings, "badsh2.sh", "comment")

	for _, imp := range []string{"io/fs", "net", "net/http", "os", "os/exec", "plugin", "syscall", "github.com/charmbracelet/bubbletea", mod + "/internal/app"} {
		assertHasFinding(t, findings, "internal/core/bad_io.go", "\""+imp+"\"")
	}
	assertHasFinding(t, findings, "internal/engine/procutil/bad.go", mod+"/internal/engine/aria2")
	for _, imp := range []string{mod + "/internal/storage", mod + "/internal/engine/ytdlp", mod + "/internal/app", mod + "/internal/tui", "github.com/charmbracelet/bubbletea"} {
		assertHasFinding(t, findings, "internal/engine/aria2/bad.go", imp)
	}
	for _, imp := range []string{mod + "/internal/engine/aria2", mod + "/internal/app", mod + "/internal/tui", "github.com/charmbracelet/lipgloss"} {
		assertHasFinding(t, findings, "internal/storage/bad.go", imp)
	}
	for _, imp := range []string{mod + "/internal/tui", "github.com/charmbracelet/bubbletea"} {
		assertHasFinding(t, findings, "internal/app/bad.go", imp)
	}
	for _, imp := range []string{mod + "/internal/engine/aria2", mod + "/internal/storage", "example.com/unapproved"} {
		assertHasFinding(t, findings, "internal/tui/bad.go", imp)
	}
	assertHasFinding(t, findings, "internal/misc/bad_hygiene.go", mod+"/entry/hygiene")
	assertHasFinding(t, findings, "entry/dlbits/bad_hygiene.go", mod+"/entry/hygiene")
	assertHasFinding(t, findings, "entry/dlbits/bad_layer.go", mod+"/internal/tui")
	assertHasFinding(t, findings, "entry/dlbits/bad_layer.go", "github.com/charmbracelet/bubbletea")
	assertHasFinding(t, findings, "internal/cli/bad_layer.go", "example.com/unapproved")
	for _, imp := range []string{"github.com/charmbracelet/bubbletea", mod + "/internal/storage", mod + "/internal/tui"} {
		assertHasFinding(t, findings, "internal/server/bad_layer.go", imp)
	}
	assertHasFinding(t, findings, "entry/hygiene/bad_layer.go", "github.com/charmbracelet/bubbletea")

	assertHasFinding(t, findings, "flutter/bad.md", "em dash")
	assertHasFinding(t, findings, "flutter/bad.md", "html comment")
	assertHasFinding(t, findings, "empty_dir", "empty directory")
	assertHasFinding(t, findings, "go.mod", "unapproved direct dependency")
	assertHasFinding(t, findings, "badblock.ps1", "powershell comment")
	assertHasFinding(t, findings, "Makefile", "crlf")
	assertHasFinding(t, findings, "internal/core/init_bad.go", "init function")
	assertHasFinding(t, findings, "internal/core/comment_bad.go", "go comment not allowed")
	assertHasFinding(t, findings, "internal/core/block_bad.go", "go comment not allowed")
	assertHasFinding(t, findings, "internal/core/nonascii_bad.go", "non-ascii rune u+2022")
	assertHasFinding(t, findings, "flutter/lib/comment_bad.dart", "code comment not allowed")
	assertHasFinding(t, findings, "webui/src/comment_bad.ts", "code comment not allowed")
	assertHasFinding(t, findings, "webui/src/comment_bad.css", "code comment not allowed")
	assertHasFinding(t, findings, "scripts/bootstrap/android/CommentBad.kt", "code comment not allowed")
	assertHasFinding(t, findings, "nonascii.md", "non-ascii rune u+2022")
	assertHasFinding(t, findings, "sub/bin", "empty directory")
	assertHasFinding(t, findings, "AGENTS.md", "no_such_agents.md")
	assertHasFinding(t, findings, ".agents/GUIDE.md", "no_such_guide.md")
	assertHasFinding(t, findings, "README.md", "no_such_readme.md")
}

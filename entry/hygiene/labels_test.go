package main

import (
	"strings"
	"testing"
)

func TestCheckCanonicalLabelParity(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, root, "internal/core/protocol_gen.go", `package core
const (
	LabelTabAll = "All Tasks"
	LabelLogs   = "Logs"
)`)
	writeTestFile(t, root, "flutter/lib/core/protocol_gen.dart", `abstract final class DlBitsLabels {
  static const String tabAll = 'All Tasks';
  static const String logs = 'Log tail';
  static const String extra = 'Extra';
}`)
	writeTestFile(t, root, "internal/tui/view_chrome.go", `package tui
var _ = core.LabelTabAll
`)
	writeTestFile(t, root, "flutter/lib/ui/widgets/status/status_widgets.dart", `const a = 'All Tasks';
`)

	findings := checkCanonicalLabelParity(root)
	joined := strings.Join(findings, "\n")
	for _, want := range []string{
		"label parity mismatch",
		"missing constant matching flutter/lib/core/protocol_gen.dart extra",
		"must reference core.LabelTabRunning",
		"must reference DlBitsLabels.tabAll",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected finding containing %q, got:\n%s", want, joined)
		}
	}
}

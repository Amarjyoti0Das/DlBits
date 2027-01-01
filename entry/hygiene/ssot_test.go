package main

import (
	"strings"
	"testing"
)

func TestCheckProtocolParityBidirectional(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, root, "internal/core/protocol.go", `package core
const (
	RouteHealth = "health"
)`)
	writeTestFile(t, root, "flutter/lib/core/protocol.dart", `abstract final class DlBitsProtocol {
  static const String routeHealth = 'health';
  static const String routeExtra = 'extra';
}`)
	findings := checkProtocolParity(root)
	joined := strings.Join(findings, "\n")
	if !strings.Contains(joined, "missing constant matching flutter/lib/core/protocol.dart routeExtra") {
		t.Fatalf("expected bidirectional protocol finding, got:\n%s", joined)
	}
}

func TestCheckRawAPIPrefix(t *testing.T) {
	if got := checkRawAPIPrefix("internal/core/protocol.go", []byte(`const x = "/api/v1"`)); len(got) != 0 {
		t.Fatalf("protocol.go should be allowed, got %v", got)
	}
	if got := checkRawAPIPrefix("internal/core/protocol_gen.go", []byte(`const x = "/api/v1"`)); len(got) != 0 {
		t.Fatalf("protocol_gen.go should be allowed, got %v", got)
	}
	if got := checkRawAPIPrefix("scripts/bootstrap/android/DownloadConstants.kt", []byte(`const val API_PREFIX = "/api/v1"`)); len(got) != 0 {
		t.Fatalf("DownloadConstants.kt should be allowed, got %v", got)
	}
	if got := checkRawAPIPrefix("scripts/bootstrap/android/DownloadService.kt", []byte(`val u = "$base/api/v1/snapshot"`)); len(got) != 1 {
		t.Fatalf("expected 1 finding for raw Kotlin /api/v1, got %v", got)
	}
	if got := checkRawAPIPrefix("internal/server/foo.go", []byte(`const x = "/api/v1/health"`)); len(got) != 1 {
		t.Fatalf("expected 1 finding for raw Go /api/v1, got %v", got)
	}
	if got := checkRawAPIPrefix("flutter/lib/api/foo.dart", []byte(`const x = '/api/v1/health';`)); len(got) != 1 {
		t.Fatalf("expected 1 finding for raw Dart /api/v1, got %v", got)
	}
}

func TestCheckDartTokenGuards(t *testing.T) {
	if got := checkDartTokenGuards("flutter/lib/theme/theme_tokens.dart", []byte(`const c = Color(0xFF000000);`)); len(got) != 0 {
		t.Fatalf("theme_tokens.dart should allow Color(0x...), got %v", got)
	}
	if got := checkDartTokenGuards("flutter/lib/ui/widget.dart", []byte("const c = Color(0xFF000000);\nconst d = Duration(seconds: 1);\nconst s = TextStyle(fontSize: 12);")); len(got) != 3 {
		t.Fatalf("expected 3 findings, got %v", got)
	}
	if got := checkDartTokenGuards("flutter/lib/theme/theme.dart", []byte(`const s = TextStyle(fontSize: 12);`)); len(got) != 0 {
		t.Fatalf("theme.dart should allow fontSize, got %v", got)
	}
	if got := checkDartTokenGuards("flutter/lib/theme/text_styles.dart", []byte(`const s = TextStyle(fontSize: 12);`)); len(got) != 0 {
		t.Fatalf("text_styles.dart should allow fontSize, got %v", got)
	}
	if got := checkDartTokenGuards("flutter/lib/theme/component_themes.dart", []byte(`const s = TextStyle(fontSize: 12);`)); len(got) != 0 {
		t.Fatalf("component_themes.dart should allow fontSize, got %v", got)
	}
	if got := checkDartTokenGuards("flutter/lib/core/timings.dart", []byte(`const d = Duration(seconds: 1);`)); len(got) != 0 {
		t.Fatalf("timings.dart should allow Duration, got %v", got)
	}
}

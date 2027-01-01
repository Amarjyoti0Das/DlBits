package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckClassifierParity(t *testing.T) {
	dir := t.TempDir()
	goPath := filepath.Join(dir, "internal", "core", "classify.go")
	dartPath := filepath.Join(dir, "flutter", "lib", "core", "source_classifier.dart")
	if err := os.MkdirAll(filepath.Dir(goPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dartPath), 0o755); err != nil {
		t.Fatal(err)
	}

	goSrc := `package core
var directFileExtensions = map[string]struct{}{".zip": {}, ".tar": {}}
var streamingManifestExtensions = map[string]struct{}{".m3u8": {}}
var mediaDomains = map[string]struct{}{"youtube.com": {}}
`
	dartOK := `
const Set<String> _directFileExts = <String>{'.zip', '.tar'};
const Set<String> _streamingManifestExts = <String>{'.m3u8'};
const Set<String> _mediaDomains = <String>{'youtube.com'};
`
	if err := os.WriteFile(goPath, []byte(goSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dartPath, []byte(dartOK), 0o600); err != nil {
		t.Fatal(err)
	}
	if findings := checkClassifierParity(dir); len(findings) != 0 {
		t.Fatalf("expected no findings, got %v", findings)
	}

	dartBad := `
const Set<String> _directFileExts = <String>{'.zip'};
const Set<String> _streamingManifestExts = <String>{'.m3u8'};
const Set<String> _mediaDomains = <String>{'youtube.com', 'extra.example'};
`
	if err := os.WriteFile(dartPath, []byte(dartBad), 0o600); err != nil {
		t.Fatal(err)
	}
	findings := checkClassifierParity(dir)
	assertHasFinding(t, findings, "source_classifier.dart", "missing in dart: .tar")
	assertHasFinding(t, findings, "source_classifier.dart", "missing in go: extra.example")
}

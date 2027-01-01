package cli

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestNativeMessageRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	in := nativeHostRequest{URL: "https://example.com/file.bin", Engine: "auto"}
	if err := writeNativeMessage(&buf, in); err != nil {
		t.Fatalf("writeNativeMessage: %v", err)
	}
	raw, err := readNativeMessage(&buf)
	if err != nil {
		t.Fatalf("readNativeMessage: %v", err)
	}
	var out nativeHostRequest
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out != in {
		t.Fatalf("got %+v want %+v", out, in)
	}
}

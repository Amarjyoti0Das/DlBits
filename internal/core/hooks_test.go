package core

import "testing"

func TestValidateWebhookURL(t *testing.T) {
	valid := []string{
		"https://example.com/hook",
		"http://127.0.0.1:8080/callback",
		"http://192.168.1.10/events",
	}
	for _, raw := range valid {
		if err := ValidateWebhookURL(raw); err != nil {
			t.Errorf("ValidateWebhookURL(%q) unexpected error: %v", raw, err)
		}
	}

	invalid := []string{
		"",
		"   ",
		"file:///etc/passwd",
		"javascript:alert(1)",
		"ftp://example.com/hook",
		"https://",
		"http:///relative",
		"https://example.com/hook\r\nX-Injected: 1",
		"https://example.com/\x00hook",
	}
	for _, raw := range invalid {
		if err := ValidateWebhookURL(raw); err == nil {
			t.Errorf("ValidateWebhookURL(%q) expected error, got nil", raw)
		}
	}
}

func TestValidateHookConfigRejectsInvalidWebhook(t *testing.T) {
	h := HookConfig{
		ID:         "h1",
		Event:      HookOnCompleted,
		WebhookURL: "file:///etc/passwd",
	}
	if err := ValidateHookConfig(h); err == nil {
		t.Fatal("expected error for non-http webhook_url")
	}
	h.WebhookURL = "https://example.com/webhook"
	if err := ValidateHookConfig(h); err != nil {
		t.Fatalf("unexpected error for valid webhook_url: %v", err)
	}
}

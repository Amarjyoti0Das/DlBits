package core

import (
	"fmt"
	"strings"
)

type HookEvent string

const (
	HookOnAdded     HookEvent = "on_added"
	HookOnCompleted HookEvent = "on_completed"
	HookOnFailed    HookEvent = "on_failed"
)

type HookConfig struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Event          HookEvent `json:"event"`
	Enabled        bool      `json:"enabled"`
	Command        string    `json:"command,omitempty"`
	WebhookURL     string    `json:"webhook_url,omitempty"`
	TimeoutSeconds int       `json:"timeout_seconds,omitempty"`
}

func ValidateWebhookURL(raw string) error {
	return ValidateHTTPURL(raw, "webhook_url")
}

func ValidateHookConfig(h HookConfig) error {
	if strings.TrimSpace(h.ID) == "" {
		return fmt.Errorf("hook id is required")
	}
	switch h.Event {
	case HookOnAdded, HookOnCompleted, HookOnFailed:
	default:
		return fmt.Errorf("hook %q: unsupported event %q", h.ID, h.Event)
	}
	if strings.TrimSpace(h.Command) == "" && strings.TrimSpace(h.WebhookURL) == "" {
		return fmt.Errorf("hook %q: command or webhook_url is required", h.ID)
	}
	if strings.TrimSpace(h.WebhookURL) != "" {
		if err := ValidateWebhookURL(h.WebhookURL); err != nil {
			return fmt.Errorf("hook %q: %w", h.ID, err)
		}
	}
	if h.TimeoutSeconds < 0 || h.TimeoutSeconds > 600 {
		return fmt.Errorf("hook %q: timeout_seconds must be in [0, 600]", h.ID)
	}
	return nil
}

type HookPayload struct {
	Event    HookEvent `json:"event"`
	Download Download  `json:"download"`
}

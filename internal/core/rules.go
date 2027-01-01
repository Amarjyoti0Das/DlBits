package core

import (
	"cmp"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
)

type RoutingRule struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Enabled       bool        `json:"enabled"`
	Priority      int         `json:"priority"`
	HostPattern   string      `json:"host_pattern,omitempty"`
	URLRegex      string      `json:"url_regex,omitempty"`
	Extensions    []string    `json:"extensions,omitempty"`
	SourceKind    SourceKind  `json:"source_kind,omitempty"`
	Category      string      `json:"category,omitempty"`
	Tags          []string    `json:"tags,omitempty"`
	Dir           string      `json:"dir,omitempty"`
	Preset        MediaPreset `json:"preset,omitempty"`
	SpeedLimit    int64       `json:"speed_limit,omitempty"`
	StopAfterRule bool        `json:"stop_after_rule,omitempty"`
}

type RoutingDecision struct {
	Category   string
	Tags       []string
	Dir        string
	Preset     MediaPreset
	SpeedLimit int64
	MatchedIDs []string
}

func ValidateRoutingRule(r RoutingRule) error {
	if strings.TrimSpace(r.ID) == "" {
		return fmt.Errorf("rule id is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("rule %q: name is required", r.ID)
	}
	if r.URLRegex != "" {
		if _, err := regexp.Compile(r.URLRegex); err != nil {
			return fmt.Errorf("rule %q: invalid url_regex: %w", r.ID, err)
		}
	}
	if r.SpeedLimit < 0 {
		return fmt.Errorf("rule %q: speed_limit must be >= 0", r.ID)
	}
	return nil
}

func MatchRoutingRule(r RoutingRule, rawURL string, kind SourceKind) bool {
	if !r.Enabled {
		return false
	}
	if r.SourceKind != "" && r.SourceKind != kind {
		return false
	}
	parsed, _ := url.Parse(strings.TrimSpace(rawURL))
	if r.HostPattern != "" {
		if parsed == nil || parsed.Hostname() == "" {
			return false
		}
		if !matchHostPattern(strings.ToLower(r.HostPattern), strings.ToLower(parsed.Hostname())) {
			return false
		}
	}
	if r.URLRegex != "" {
		re, err := regexp.Compile(r.URLRegex)
		if err != nil || !re.MatchString(rawURL) {
			return false
		}
	}
	if len(r.Extensions) > 0 {
		ext := ""
		if parsed != nil {
			ext = strings.ToLower(strings.TrimPrefix(path.Ext(parsed.Path), "."))
		} else {
			ext = strings.ToLower(strings.TrimPrefix(path.Ext(rawURL), "."))
		}
		matched := false
		for _, want := range r.Extensions {
			if strings.ToLower(strings.TrimPrefix(strings.TrimSpace(want), ".")) == ext && ext != "" {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

func matchHostPattern(pattern, host string) bool {
	if strings.HasPrefix(pattern, "*.") {
		suffix := pattern[1:]
		return strings.HasSuffix(host, suffix) || host == pattern[2:]
	}
	return host == pattern
}

func EvaluateRoutingRules(rules []RoutingRule, rawURL string, kind SourceKind) RoutingDecision {
	ordered := make([]RoutingRule, len(rules))
	copy(ordered, rules)
	slices.SortStableFunc(ordered, func(a, b RoutingRule) int {
		return cmp.Compare(a.Priority, b.Priority)
	})
	var out RoutingDecision
	seenTags := make(map[string]struct{})
	for _, r := range ordered {
		if !MatchRoutingRule(r, rawURL, kind) {
			continue
		}
		out.MatchedIDs = append(out.MatchedIDs, r.ID)
		if out.Category == "" && strings.TrimSpace(r.Category) != "" {
			out.Category = strings.TrimSpace(r.Category)
		}
		if out.Dir == "" && strings.TrimSpace(r.Dir) != "" {
			out.Dir = strings.TrimSpace(r.Dir)
		}
		if out.Preset == "" && r.Preset != "" {
			out.Preset = r.Preset
		}
		if out.SpeedLimit == 0 && r.SpeedLimit > 0 {
			out.SpeedLimit = r.SpeedLimit
		}
		for _, tag := range r.Tags {
			t := strings.TrimSpace(tag)
			if t == "" {
				continue
			}
			if _, ok := seenTags[t]; !ok {
				seenTags[t] = struct{}{}
				out.Tags = append(out.Tags, t)
			}
		}
		if r.StopAfterRule {
			break
		}
	}
	return out
}

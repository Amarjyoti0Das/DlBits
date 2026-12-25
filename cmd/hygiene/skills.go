package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

func checkSkillFile(root, rel string, data []byte) []string {
	if !strings.HasPrefix(rel, ".agents/skills/") || path.Base(rel) != "SKILL.md" {
		return nil
	}
	dir := path.Base(path.Dir(rel))
	if dir == "" || dir == "skills" || dir == "." {
		return []string{fmt.Sprintf("%s: skill file must live under .agents/skills/<name>/SKILL.md", rel)}
	}

	var findings []string
	name, desc, ok := parseSkillFrontmatter(string(data))
	if !ok {
		return []string{fmt.Sprintf("%s: missing valid YAML frontmatter delimited by ---", rel)}
	}
	if name != dir {
		findings = append(findings, fmt.Sprintf("%s: frontmatter name %q must match directory %q", rel, name, dir))
	}
	if !strings.HasPrefix(desc, "Use when ") || len(strings.TrimSpace(strings.TrimPrefix(desc, "Use when "))) == 0 {
		findings = append(findings, fmt.Sprintf("%s: frontmatter description must start with \"Use when \"", rel))
	}

	guidePath := filepath.Join(root, ".agents", "GUIDE.md")
	guideData, err := os.ReadFile(guidePath)
	if err == nil {
		target := fmt.Sprintf("skills/%s/SKILL.md", dir)
		if !strings.Contains(string(guideData), target) {
			findings = append(findings, fmt.Sprintf("%s: skill is not routed in .agents/GUIDE.md (%s)", rel, target))
		}
	}
	findings = append(findings, checkSkillListNumbering(rel, string(data))...)
	return findings
}

func checkSkillListNumbering(rel, content string) []string {
	var findings []string
	expected := 0
	for i, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		dot := strings.IndexByte(line, '.')
		if dot <= 0 || dot+1 >= len(line) || line[dot+1] != ' ' {
			if line == "" {
				continue
			}
			expected = 0
			continue
		}
		num, err := strconv.Atoi(line[:dot])
		if err != nil {
			expected = 0
			continue
		}
		if expected == 0 {
			expected = num
		}
		if num != expected {
			findings = append(findings, fmt.Sprintf("%s:%d: numbered list item %d out of order (expected %d)", rel, i+1, num, expected))
			expected = num + 1
			continue
		}
		expected++
	}
	return findings
}

func parseSkillFrontmatter(content string) (string, string, bool) {
	lines := strings.Split(content, "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return "", "", false
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return "", "", false
	}
	var name, desc string
	for _, line := range lines[1:end] {
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		switch key {
		case "name":
			name = val
		case "description":
			desc = val
		}
	}
	return name, desc, true
}

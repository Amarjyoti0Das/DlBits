package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	refDefRe = regexp.MustCompile(`^\s*\[([^\]]+)\]:\s*(\S+)`)
	schemeRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
)

func isMarkdownFence(rawLine string) bool {
	trimmed := strings.TrimSpace(rawLine)
	return strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")
}

func checkMarkdownLinks(root, rel, fullPath string, data []byte) []string {
	var findings []string
	lines := strings.Split(string(data), "\n")
	refs := make(map[string]string)
	inFence := false

	for _, rawLine := range lines {
		if isMarkdownFence(rawLine) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if match := refDefRe.FindStringSubmatch(rawLine); len(match) == 3 {
			refs[strings.ToLower(strings.TrimSpace(match[1]))] = match[2]
		}
	}

	inFence = false
	for idx, rawLine := range lines {
		if isMarkdownFence(rawLine) {
			inFence = !inFence
			continue
		}
		if inFence || refDefRe.MatchString(rawLine) {
			continue
		}

		masked := maskInlineCode(rawLine)
		for _, target := range findMarkdownTargets(masked, refs) {
			if finding := checkMarkdownTarget(root, rel, idx+1, filepath.Dir(fullPath), target); finding != "" {
				findings = append(findings, finding)
			}
		}
	}
	return findings
}

func maskInlineCode(line string) string {
	out := []byte(line)
	openTicks := 0
	for i := 0; i < len(line); {
		if line[i] == '`' {
			start := i
			for i < len(line) && line[i] == '`' {
				out[i] = ' '
				i++
			}
			runLen := i - start
			if openTicks == 0 {
				openTicks = runLen
			} else if runLen == openTicks {
				openTicks = 0
			}
			continue
		}
		if openTicks > 0 && line[i] != '\n' {
			out[i] = ' '
		}
		i++
	}
	return string(out)
}

func findMarkdownTargets(line string, refs map[string]string) []string {
	var targets []string
	for i := 0; i < len(line); i++ {
		if line[i] != '[' {
			continue
		}
		closeIdx := strings.IndexByte(line[i+1:], ']')
		if closeIdx < 0 {
			break
		}
		close := i + 1 + closeIdx
		label := line[i+1 : close]
		if close+1 < len(line) && line[close+1] == '(' {
			depth := 1
			k := close + 2
			start := k
			for k < len(line) && depth > 0 {
				if line[k] == '\\' {
					k += 2
					continue
				}
				if line[k] == '(' {
					depth++
				}
				if line[k] == ')' {
					depth--
					if depth == 0 {
						break
					}
				}
				k++
			}
			if depth == 0 {
				targets = append(targets, line[start:k])
				i = k
				continue
			}
		}
		if close+1 < len(line) && line[close+1] == '[' {
			end := strings.IndexByte(line[close+2:], ']')
			if end >= 0 {
				ref := line[close+2 : close+2+end]
				if ref == "" {
					ref = label
				}
				if target, ok := refs[strings.ToLower(strings.TrimSpace(ref))]; ok {
					targets = append(targets, target)
				}
				i = close + 2 + end
			}
		}
	}
	return targets
}

func checkMarkdownTarget(root, rel string, lineNo int, baseDir, raw string) string {
	target := strings.TrimSpace(raw)
	if target == "" {
		return ""
	}
	if strings.HasPrefix(target, "<") && strings.HasSuffix(target, ">") {
		target = strings.TrimSpace(target[1 : len(target)-1])
	}
	if spaceIdx := strings.IndexAny(target, " \t"); spaceIdx >= 0 {
		target = target[:spaceIdx]
	}
	if target == "" || schemeRe.MatchString(target) || strings.HasPrefix(target, "#") {
		return ""
	}
	if hashIdx := strings.IndexByte(target, '#'); hashIdx >= 0 {
		target = target[:hashIdx]
	}
	if qIdx := strings.IndexByte(target, '?'); qIdx >= 0 {
		target = target[:qIdx]
	}
	if target == "" {
		return ""
	}
	unescaped, err := url.PathUnescape(target)
	if err != nil {
		return fmt.Sprintf("%s:%d: invalid markdown link %q", rel, lineNo, target)
	}
	var resolved string
	if strings.HasPrefix(unescaped, "/") {
		resolved = filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(unescaped, "/")))
	} else {
		resolved = filepath.Join(baseDir, filepath.FromSlash(unescaped))
	}
	if _, statErr := os.Stat(resolved); statErr != nil {
		return fmt.Sprintf("%s:%d: broken relative link %q", rel, lineNo, target)
	}
	return ""
}

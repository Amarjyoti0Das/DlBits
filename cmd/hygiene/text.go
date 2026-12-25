package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	htmlEntityRe = regexp.MustCompile("&(?:[a-zA-Z][a-zA-Z0-9]*|#[0-9]+|#[xX][0-9a-fA-F]+);")
	refDefRe     = regexp.MustCompile(`^\s*\[([^\]]+)\]:\s*(\S+)`)
	schemeRe     = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
)

func checkTextEncoding(rel string, data []byte) []string {
	var findings []string
	line := 1

	for i := 0; i < len(data); {
		b := data[i]
		if b == '\n' {
			line++
			i++
			continue
		}
		if b == '\r' {
			kind := "CR"
			if i+1 < len(data) && data[i+1] == '\n' {
				kind = "CRLF"
			}
			findings = append(findings, fmt.Sprintf("%s:%d: %s line ending not allowed", rel, line, kind))
			i++
			continue
		}
		if b < 0x80 {
			if b != '\t' && (b < 0x20 || b == 0x7f) {
				findings = append(findings, fmt.Sprintf("%s:%d: control character 0x%02x not allowed", rel, line, b))
			}
			i++
			continue
		}
		r, size := utf8.DecodeRune(data[i:])
		if r == utf8.RuneError && size == 1 {
			findings = append(findings, fmt.Sprintf("%s:%d: invalid UTF-8 byte 0x%02x not allowed", rel, line, b))
			i++
			continue
		}
		switch {
		case r == '\u2014':
			findings = append(findings, fmt.Sprintf("%s:%d: em dash not allowed", rel, line))
		case r >= 0x80 && r <= 0x9f:
			findings = append(findings, fmt.Sprintf("%s:%d: control rune U+%04X not allowed", rel, line, r))
		}
		i += size
	}
	return findings
}

func checkEntitiesAndHTMLComments(rel string, data []byte) []string {
	var findings []string
	lines := strings.Split(string(data), "\n")
	for idx, line := range lines {
		lineNo := idx + 1
		if strings.Contains(line, htmlCommentOpen) || strings.Contains(line, htmlCommentClose) {
			findings = append(findings, fmt.Sprintf("%s:%d: html comment not allowed", rel, lineNo))
		}
		if match := htmlEntityRe.FindString(line); match != "" {
			findings = append(findings, fmt.Sprintf("%s:%d: html entity %q not allowed", rel, lineNo, match))
		}
	}
	return findings
}

func checkShellComments(rel string, data []byte) []string {
	var findings []string
	lines := strings.Split(string(data), "\n")
	for idx, line := range lines {
		if idx == 0 && isAllowedShebang(line) {
			continue
		}
		if lineHasShellComment(line) {
			findings = append(findings, fmt.Sprintf("%s:%d: shell comment not allowed", rel, idx+1))
		}
	}
	return findings
}

func isAllowedShebang(line string) bool {
	if !strings.HasPrefix(line, "#!") {
		return false
	}
	fields := strings.Fields(line[2:])
	if len(fields) == 0 {
		return false
	}
	if fields[0] == "/bin/sh" || fields[0] == "/bin/bash" {
		return true
	}
	return len(fields) >= 2 && fields[0] == "/usr/bin/env" && (fields[1] == "sh" || fields[1] == "bash")
}

func checkPowerShellComments(rel string, data []byte) []string {
	var findings []string
	inBlock := false
	for idx, line := range strings.Split(string(data), "\n") {
		started, hasComment := scanPowerShellLine(line, &inBlock)
		if started || hasComment {
			findings = append(findings, fmt.Sprintf("%s:%d: powershell comment not allowed", rel, idx+1))
		}
	}
	return findings
}

func scanPowerShellLine(line string, inBlock *bool) (bool, bool) {
	started := false
	hasComment := false
	inSingle := false
	inDouble := false
	escaped := false

	for i := 0; i < len(line); i++ {
		ch := line[i]
		if *inBlock {
			if ch == '#' && i+1 < len(line) && line[i+1] == '>' {
				*inBlock = false
				i++
			}
			continue
		}
		if escaped {
			escaped = false
			continue
		}
		if inSingle {
			if ch == '\'' {
				if i+1 < len(line) && line[i+1] == '\'' {
					i++
					continue
				}
				inSingle = false
			}
			continue
		}
		if ch == '`' {
			escaped = true
			continue
		}
		if inDouble {
			if ch == '"' {
				inDouble = false
			}
			continue
		}
		switch ch {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case '<':
			if i+1 < len(line) && line[i+1] == '#' {
				*inBlock = true
				started = true
				i++
			}
		case '#':
			if i == 0 {
				hasComment = true
				continue
			}
			switch line[i-1] {
			case ' ', '\t', ';', '|', '(', '{':
				hasComment = true
			}
		}
	}
	return started, hasComment
}

func lineHasShellComment(line string) bool {
	inSingle := false
	inDouble := false
	escaped := false

	for i := 0; i < len(line); i++ {
		ch := line[i]
		if escaped {
			escaped = false
			continue
		}
		if inSingle {
			if ch == '\'' {
				inSingle = false
			}
			continue
		}
		if ch == '\\' {
			escaped = true
			continue
		}
		if inDouble {
			if ch == '"' {
				inDouble = false
			}
			continue
		}
		if ch == '\'' {
			inSingle = true
			continue
		}
		if ch == '"' {
			inDouble = true
			continue
		}
		if ch == '#' {
			if i == 0 {
				return true
			}
			prev := line[i-1]
			if prev == '{' && inShellParamExpansion(line, i) {
				continue
			}
			if prev == ' ' || prev == '\t' || prev == ';' || prev == '&' || prev == '|' || prev == '(' || prev == ')' || prev == '{' || prev == '}' || prev == ':' || prev == '>' || prev == '<' {
				return true
			}
		}
	}
	return false
}

func inShellParamExpansion(line string, pos int) bool {
	depth := 0
	for j := pos - 1; j >= 0; j-- {
		switch line[j] {
		case '}':
			depth++
		case '{':
			if depth > 0 {
				depth--
				continue
			}
			return j > 0 && line[j-1] == '$'
		}
	}
	return false
}

func checkMarkdownLinks(root, rel, fullPath string, data []byte) []string {
	var findings []string
	lines := strings.Split(string(data), "\n")
	refs := make(map[string]string)
	inFence := false

	for _, rawLine := range lines {
		trimmed := strings.TrimSpace(rawLine)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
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
		trimmed := strings.TrimSpace(rawLine)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if refDefRe.MatchString(rawLine) {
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

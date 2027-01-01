package main

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	htmlEntityRe = regexp.MustCompile("&(?:[a-zA-Z][a-zA-Z0-9]*|#[0-9]+|#[xX][0-9a-fA-F]+);")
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
		default:
			findings = append(findings, fmt.Sprintf("%s:%d: non-ASCII rune U+%04X not allowed", rel, line, r))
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

func checkCStyleComments(rel, ext string, data []byte) []string {
	var findings []string
	allowLineComments := ext != ".css"
	line := 1
	n := len(data)
	isIdent := func(b byte) bool {
		return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_' || b == '$'
	}

	for i := 0; i < n; {
		ch := data[i]
		if ch == '\n' {
			line++
			i++
			continue
		}

		if ch == '\'' || ch == '"' || ch == '`' {
			quote := ch
			raw := false
			if quote != '`' && ext == ".dart" && i > 0 && data[i-1] == 'r' && (i == 1 || !isIdent(data[i-2])) {
				raw = true
			}
			triple := quote != '`' && (ext == ".dart" || ext == ".kt") && i+2 < n && data[i+1] == quote && data[i+2] == quote
			if triple {
				i += 3
				for i < n {
					if data[i] == '\n' {
						line++
						i++
						continue
					}
					if !raw && data[i] == '\\' {
						if i+1 < n && data[i+1] == '\n' {
							line++
						}
						i += 2
						continue
					}
					if i+2 < n && data[i] == quote && data[i+1] == quote && data[i+2] == quote {
						i += 3
						break
					}
					i++
				}
				continue
			}
			i++
			for i < n {
				if data[i] == '\n' {
					line++
					i++
					continue
				}
				if !raw && data[i] == '\\' {
					if i+1 < n && data[i+1] == '\n' {
						line++
					}
					i += 2
					continue
				}
				if data[i] == quote {
					i++
					break
				}
				i++
			}
			continue
		}

		if ch == '/' && i+1 < n {
			next := data[i+1]
			if allowLineComments && next == '/' {
				findings = append(findings, fmt.Sprintf("%s:%d: code comment not allowed", rel, line))
				i += 2
				for i < n && data[i] != '\n' {
					i++
				}
				continue
			}
			if next == '*' {
				findings = append(findings, fmt.Sprintf("%s:%d: code comment not allowed", rel, line))
				i += 2
				for i < n {
					if data[i] == '\n' {
						line++
						i++
						continue
					}
					if data[i] == '*' && i+1 < n && data[i+1] == '/' {
						i += 2
						break
					}
					i++
				}
				continue
			}
		}

		i++
	}
	return findings
}

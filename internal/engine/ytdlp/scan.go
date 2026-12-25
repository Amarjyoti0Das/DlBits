package ytdlp

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func isAria2Exit22(line string) bool {
	return strings.Contains(strings.ToLower(line), "aria2c exited with code 22")
}

func scanLines(r io.Reader, onLine func(string), onErr func(error)) {
	reader := bufio.NewReaderSize(r, scannerInitBufSize)
	lineBuf := make([]byte, 0, 256)
	dropping := false
	emit := func(raw []byte) {
		for len(raw) > 0 {
			crIdx := bytes.IndexByte(raw, '\r')
			if crIdx < 0 {
				onLine(string(raw))
				return
			}
			onLine(string(raw[:crIdx]))
			raw = raw[crIdx+1:]
		}
	}
	for {
		chunk, err := reader.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			if !dropping {
				if len(lineBuf)+len(chunk) > scannerMaxBufSize {
					lineBuf = lineBuf[:0]
					dropping = true
				} else {
					lineBuf = append(lineBuf, chunk...)
				}
			}
			continue
		}
		if dropping {
			dropping = false
			lineBuf = lineBuf[:0]
		} else {
			if len(lineBuf) > 0 {
				if len(lineBuf)+len(chunk) <= scannerMaxBufSize {
					lineBuf = append(lineBuf, chunk...)
					trimmed := bytes.TrimSuffix(lineBuf, []byte{'\n'})
					emit(trimmed)
				}
				lineBuf = lineBuf[:0]
			} else if len(chunk) > 0 {
				trimmed := bytes.TrimSuffix(chunk, []byte{'\n'})
				emit(trimmed)
			}
		}
		if err != nil {
			if !errors.Is(err, io.EOF) && onErr != nil {
				onErr(err)
			}
			return
		}
	}
}

func scanOutput(r io.Reader, cb Callbacks) {
	var onErr func(error)
	if cb.OnLog != nil {
		onErr = func(err error) {
			cb.OnLog("yt-dlp output read error: " + core.SanitizeText(err.Error()))
		}
	}
	scanLines(r, func(line string) {
		handleOutputLine(line, cb)
	}, onErr)
}

func scanBoundedLines(r io.Reader, onLine func(string)) {
	scanLines(r, onLine, nil)
}

func handleOutputLine(line string, cb Callbacks) {
	if prog, ok := core.ParseYtDlpProgressLine(line); ok {
		if cb.OnProgress != nil {
			cb.OnProgress(prog)
		}
		return
	}
	if path, ok := core.ParseYtDlpFileLine(line); ok {
		if cb.OnFile != nil {
			cb.OnFile(path)
		}
		return
	}
	if title, ok := core.ParseYtDlpDestinationTitle(line); ok {
		if cb.OnProgress != nil {
			cb.OnProgress(core.YtDlpProgress{Title: title})
		}
	}
	if cb.OnLog != nil {
		cb.OnLog(core.SanitizeText(line))
	}
}

package ytdlp

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
	"syscall"

	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
)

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

func waitWithContextCancel(ctx context.Context, cmd *exec.Cmd) error {
	pgid := cmd.Process.Pid
	waitDone := make(chan struct{})
	watcherDone := make(chan struct{})
	go func() {
		defer close(watcherDone)
		select {
		case <-ctx.Done():
			procutil.TerminateGroup(pgid, waitDone, signalGracePeriod, syscall.SIGTERM, syscall.SIGKILL)
		case <-waitDone:
		}
	}()

	waitErr := cmd.Wait()
	close(waitDone)
	<-watcherDone
	return waitErr
}

package cli

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/daemon"
	"github.com/Amarjyoti0Das/DlBits/internal/storage"
)

const maxNativeMessageBytes = 1 << 20

type nativeHostRequest struct {
	URL    string `json:"url"`
	Dir    string `json:"dir,omitempty"`
	Engine string `json:"engine,omitempty"`
	Title  string `json:"title,omitempty"`
}

type nativeHostResponse struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	Count int    `json:"count,omitempty"`
}

func readNativeMessage(r io.Reader) ([]byte, error) {
	var lenBuf [4]byte
	if _, err := io.ReadFull(r, lenBuf[:]); err != nil {
		return nil, err
	}
	size := binary.LittleEndian.Uint32(lenBuf[:])
	if size == 0 || size > maxNativeMessageBytes {
		return nil, fmt.Errorf("invalid native message size %d", size)
	}
	buf := make([]byte, size)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func writeNativeMessage(w io.Writer, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(data) > maxNativeMessageBytes {
		return fmt.Errorf("native response exceeds %d bytes", maxNativeMessageBytes)
	}
	var lenBuf [4]byte
	binary.LittleEndian.PutUint32(lenBuf[:], uint32(len(data)))
	if _, err := w.Write(lenBuf[:]); err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func runNativeHost(name, version string, stdin io.Reader, stdout, stderr io.Writer) int {
	paths, err := storage.ResolvePaths("")
	if err != nil {
		_ = writeNativeMessage(stdout, nativeHostResponse{OK: false, Error: err.Error()})
		return 1
	}
	exe, err := os.Executable()
	if err != nil {
		_ = writeNativeMessage(stdout, nativeHostResponse{OK: false, Error: err.Error()})
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	st, _, err := daemon.EnsureLocal(ctx, daemon.EnsureOptions{
		Executable: exe,
		StatePath:  paths.DaemonStateFile,
		Version:    version,
		ConfigPath: paths.ConfigFile,
	})
	if err != nil {
		_ = writeNativeMessage(stdout, nativeHostResponse{OK: false, Error: err.Error()})
		return 1
	}
	client := daemon.NewClient(st.URL, st.Token)
	defer func() { client.Close() }()

	for {
		raw, readErr := readNativeMessage(stdin)
		if readErr == io.EOF {
			return 0
		}
		if readErr != nil {
			_, _ = fmt.Fprintf(stderr, "%s: native-host read: %s\n", name, core.SanitizeText(readErr.Error()))
			return 1
		}
		var req nativeHostRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			_ = writeNativeMessage(stdout, nativeHostResponse{OK: false, Error: "invalid json: " + err.Error()})
			continue
		}
		if strings.TrimSpace(req.URL) == "" {
			_ = writeNativeMessage(stdout, nativeHostResponse{OK: false, Error: "url is required"})
			continue
		}
		engine := core.Engine(strings.TrimSpace(req.Engine))
		if engine == "" {
			engine = core.EngineAuto
		}
		added, addErr := client.Add(core.AddRequest{
			Input:  strings.TrimSpace(req.URL),
			Dir:    strings.TrimSpace(req.Dir),
			Engine: engine,
			Title:  strings.TrimSpace(req.Title),
		})
		if addErr != nil {
			_ = writeNativeMessage(stdout, nativeHostResponse{OK: false, Error: addErr.Error(), Count: len(added)})
			continue
		}
		_ = writeNativeMessage(stdout, nativeHostResponse{OK: true, Count: len(added)})
	}
}

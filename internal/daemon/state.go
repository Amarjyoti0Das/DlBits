package daemon

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/Amarjyoti0Das/DlBits/internal/fsutil"
)

const (
	maxStateFileBytes = 64 << 10
	tokenByteLen      = 32
	tempStatePattern  = ".daemon-*.tmp"
)

type State struct {
	URL        string `json:"url"`
	Token      string `json:"token"`
	PID        int    `json:"pid"`
	Version    string `json:"version"`
	ConfigPath string `json:"config_path,omitempty"`
	RPCURL     string `json:"rpc_url,omitempty"`
}

func GenerateToken() (string, error) {
	buf := make([]byte, tokenByteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate daemon token: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

func ReadState(path string) (State, error) {
	data, err := fsutil.ReadBoundedFile(path, maxStateFileBytes, "daemon state")
	if err != nil {
		return State{}, err
	}
	var st State
	if err := json.Unmarshal(data, &st); err != nil {
		return State{}, fmt.Errorf("parse daemon state: %w", err)
	}
	if st.URL == "" {
		return State{}, errors.New("daemon state missing url")
	}
	return st, nil
}

func WriteState(path string, st State) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal daemon state: %w", err)
	}
	data = append(data, '\n')
	if err := fsutil.WriteFileAtomic(path, data, tempStatePattern); err != nil {
		return fmt.Errorf("write daemon state: %w", err)
	}
	return nil
}

func RemoveState(path string, expectedPID int) {
	if path == "" {
		return
	}
	if expectedPID > 0 {
		st, err := ReadState(path)
		if err != nil {
			return
		}
		if st.PID != expectedPID {
			return
		}
	}
	_ = os.Remove(path)
}

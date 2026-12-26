// Package daemon manages single-instance runtime discovery, auto-spawning,
// descriptor persistence (daemon.json), and idle auto-exit tracking.
package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/client"
	"github.com/Amarjyoti0Das/DlBits/internal/storage"
)

// Descriptor describes a running local DlBits daemon instance.
type Descriptor struct {
	PID        int       `json:"pid"`
	URL        string    `json:"url"`
	SocketPath string    `json:"socket_path,omitempty"`
	Token      string    `json:"token"`
	Version    string    `json:"version"`
	StartedAt  time.Time `json:"started_at"`
}

// WriteDescriptor atomically writes daemon.json with 0600 permissions.
func WriteDescriptor(path string, desc Descriptor) error {
	data, err := json.MarshalIndent(desc, "", "  ")
	if err != nil {
		return err
	}
	return storage.WriteFileAtomic(path, data)
}

// ReadDescriptor reads and parses daemon.json.
func ReadDescriptor(path string) (Descriptor, error) {
	data, err := storage.ReadBoundedFile(path, 64<<10, "daemon descriptor")
	if err != nil {
		return Descriptor{}, err
	}
	var desc Descriptor
	if err := json.Unmarshal(data, &desc); err != nil {
		return Descriptor{}, err
	}
	return desc, nil
}

// RemoveDescriptor removes daemon.json on clean exit.
func RemoveDescriptor(path string) {
	_ = os.Remove(path)
}

// EnsureRunning returns a healthy client connected to the local daemon,
// auto-spawning `dlbits daemon run` if no live instance is found.
func EnsureRunning(ctx context.Context, paths storage.Paths, configOverride string) (*client.Client, Descriptor, error) {
	if desc, cli, ok := tryExisting(ctx, paths.RuntimeStateFile); ok {
		return cli, desc, nil
	}

	exe, err := os.Executable()
	if err != nil {
		return nil, Descriptor{}, fmt.Errorf("locate executable: %w", err)
	}
	args := []string{"daemon", "run"}
	if configOverride != "" {
		args = append(args, "--config", configOverride)
	}
	cmd := exec.Command(exe, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil
	configureDetached(cmd)
	if err := cmd.Start(); err != nil {
		return nil, Descriptor{}, fmt.Errorf("spawn daemon: %w", err)
	}
	_ = cmd.Process.Release()

	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if desc, cli, ok := tryExisting(ctx, paths.RuntimeStateFile); ok {
			return cli, desc, nil
		}
		select {
		case <-ctx.Done():
			return nil, Descriptor{}, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return nil, Descriptor{}, errors.New("timed out waiting for local daemon to start")
}

func tryExisting(ctx context.Context, descPath string) (Descriptor, *client.Client, bool) {
	desc, err := ReadDescriptor(descPath)
	if err != nil {
		return Descriptor{}, nil, false
	}
	cli := client.New(client.Options{
		BaseURL:    desc.URL,
		SocketPath: desc.SocketPath,
		Token:      desc.Token,
	})
	hCtx, cancel := context.WithTimeout(ctx, 750*time.Millisecond)
	defer cancel()
	if _, err := cli.Health(hCtx); err != nil {
		return Descriptor{}, nil, false
	}
	return desc, cli, true
}

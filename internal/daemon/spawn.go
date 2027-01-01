package daemon

import (
	"fmt"
	"os"
	"os/exec"
)

func SpawnDetachedEnv(executable string, args, extraEnv []string) error {
	return SpawnDetachedEnvWithStderr(executable, args, extraEnv, "")
}

func SpawnDetachedEnvWithStderr(executable string, args, extraEnv []string, stderrPath string) error {
	cmd := exec.Command(executable, args...)
	if len(extraEnv) > 0 {
		cmd.Env = append(os.Environ(), extraEnv...)
	}
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err == nil {
		cmd.Stdin = devNull
		cmd.Stdout = devNull
		cmd.Stderr = devNull
		defer func() {
			_ = devNull.Close()
		}()
	}
	if stderrPath != "" {
		if sf, sErr := os.OpenFile(stderrPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); sErr == nil {
			cmd.Stderr = sf
			defer func() {
				_ = sf.Close()
			}()
		}
	}
	configureDetached(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("spawn daemon: %w", err)
	}
	if cmd.Process != nil {
		_ = cmd.Process.Release()
	}
	return nil
}

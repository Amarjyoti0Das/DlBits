package procutil

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

func ConfigureGroup(cmd *exec.Cmd) {}

func SignalGroup(pgid int, sig syscall.Signal) error {
	if pgid <= 0 {
		return nil
	}
	proc, err := os.FindProcess(pgid)
	if err != nil {
		return nil
	}
	err = proc.Kill()
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return err
}

func GroupAlive(pgid int) bool {
	return false
}

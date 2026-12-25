//go:build !windows

package ytdlp

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"syscall"
)

func isProcessDeadOrZombie(pid int) bool {
	err := syscall.Kill(pid, 0)
	if errors.Is(err, syscall.ESRCH) {
		return true
	}
	statBytes, readErr := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if readErr != nil {
		return false
	}
	stat := string(statBytes)
	idx := strings.LastIndexByte(stat, ')')
	if idx >= 0 && idx+2 < len(stat) && stat[idx+2] == 'Z' {
		return true
	}
	return false
}

func forceKillProcess(pid int) {
	_ = syscall.Kill(pid, syscall.SIGKILL)
}

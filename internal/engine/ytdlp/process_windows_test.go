//go:build windows

package ytdlp

import "os"

func isProcessDeadOrZombie(pid int) bool {
	return true
}

func forceKillProcess(pid int) {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return
	}
	_ = proc.Kill()
}

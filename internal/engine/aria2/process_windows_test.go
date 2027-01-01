//go:build windows

package aria2

func isProcessAlive(pid int) bool {
	return false
}

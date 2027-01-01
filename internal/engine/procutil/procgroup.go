package procutil

import (
	"syscall"
	"time"
)

const (
	groupPollInterval = 25 * time.Millisecond
	finalExitWait     = 2 * time.Second
)

func IsClosed(done <-chan struct{}) bool {
	if done == nil {
		return true
	}
	select {
	case <-done:
		return true
	default:
		return false
	}
}

func WaitDone(done <-chan struct{}, timeout time.Duration) bool {
	if IsClosed(done) {
		return true
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}

func WaitGroupGone(pgid int, timeout time.Duration) bool {
	if !GroupAlive(pgid) {
		return true
	}
	if timeout <= 0 {
		return false
	}
	ticker := time.NewTicker(groupPollInterval)
	defer ticker.Stop()
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case <-ticker.C:
			if !GroupAlive(pgid) {
				return true
			}
		case <-timer.C:
			return !GroupAlive(pgid)
		}
	}
}

func WaitExitedAndGroupDead(pgid int, exited <-chan struct{}, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	if !WaitDone(exited, timeout) {
		return false
	}
	if !GroupAlive(pgid) {
		return true
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return false
	}
	return WaitGroupGone(pgid, remaining)
}

func TerminateGroup(pgid int, exited <-chan struct{}, grace time.Duration, signals ...syscall.Signal) {
	if pgid <= 0 || len(signals) == 0 {
		return
	}
	for i, sig := range signals {
		if i > 0 && IsClosed(exited) && !GroupAlive(pgid) {
			return
		}
		_ = SignalGroup(pgid, sig)
		if i == len(signals)-1 {
			if exited != nil {
				WaitDone(exited, finalExitWait)
			}
			WaitGroupGone(pgid, grace)
			return
		}
		if WaitExitedAndGroupDead(pgid, exited, grace) {
			return
		}
	}
}

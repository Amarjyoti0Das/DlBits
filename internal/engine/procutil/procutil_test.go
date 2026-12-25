package procutil

import (
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestTailBuffer(t *testing.T) {
	b := NewTailBuffer(8)
	_, _ = b.Write([]byte("abcd"))
	_, _ = b.Write([]byte("efgh"))
	if got := b.String(); got != "abcdefgh" {
		t.Fatalf("got %q, want %q", got, "abcdefgh")
	}

	_, _ = b.Write([]byte("123"))
	if got := b.String(); got != "defgh123" {
		t.Fatalf("after wrap got %q, want %q", got, "defgh123")
	}

	_, _ = b.Write([]byte("0123456789"))
	if got := b.String(); got != "23456789" {
		t.Fatalf("after large write got %q, want %q", got, "23456789")
	}

	zero := NewTailBuffer(0)
	n, err := zero.Write([]byte("ignored"))
	if err != nil || n != 7 || zero.String() != "" {
		t.Fatalf("zero TailBuffer: n=%d err=%v str=%q", n, err, zero.String())
	}
}

func TestLimitedBufferAndConcurrency(t *testing.T) {
	b := NewLimitedBuffer(10)
	if _, err := b.Write([]byte("12345")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if b.Overflowed() || string(b.Bytes()) != "12345" {
		t.Fatalf("unexpected state: overflow=%v bytes=%q", b.Overflowed(), string(b.Bytes()))
	}

	if _, err := b.Write([]byte("67890123")); err != nil {
		t.Fatalf("Write overflow: %v", err)
	}
	if !b.Overflowed() || string(b.Bytes()) != "1234567890" {
		t.Fatalf("unexpected overflow state: overflow=%v bytes=%q", b.Overflowed(), string(b.Bytes()))
	}

	conc := NewLimitedBuffer(64)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				_, _ = conc.Write([]byte("abcd"))
				_ = conc.Bytes()
				_ = conc.Overflowed()
			}
		}()
	}
	wg.Wait()
	if !conc.Overflowed() || len(conc.Bytes()) != 64 {
		t.Fatalf("expected concurrent overflow at 64 bytes, got overflow=%v len=%d", conc.Overflowed(), len(conc.Bytes()))
	}
}

func TestTerminateGroupAndWaitGroupGone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires unix process groups")
	}
	cmd := exec.Command("sh", "-c", "sleep 30")
	ConfigureGroup(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start sleep: %v", err)
	}
	pgid := cmd.Process.Pid
	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()

	if !GroupAlive(pgid) {
		t.Fatalf("expected group %d to be alive", pgid)
	}

	TerminateGroup(pgid, exited, 200*time.Millisecond, syscall.SIGTERM, syscall.SIGKILL)

	if !IsClosed(exited) {
		t.Fatal("expected exited channel to be closed")
	}
	if !WaitGroupGone(pgid, 200*time.Millisecond) {
		t.Fatalf("expected group %d to be gone", pgid)
	}
}

func TestWaitHelpersWithNonPositiveTimeout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires unix process groups")
	}
	cmd := exec.Command("sh", "-c", "sleep 30")
	ConfigureGroup(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start sleep: %v", err)
	}
	defer TerminateGroup(cmd.Process.Pid, nil, 200*time.Millisecond, syscall.SIGTERM, syscall.SIGKILL)

	never := make(chan struct{})
	if WaitDone(never, 0) {
		t.Fatal("expected WaitDone with zero timeout to return false for an open channel")
	}
	if WaitGroupGone(cmd.Process.Pid, 0) {
		t.Fatal("expected WaitGroupGone with zero timeout to return false while group is alive")
	}
	TerminateGroup(cmd.Process.Pid, nil, 200*time.Millisecond, syscall.SIGTERM, syscall.SIGKILL)
	_ = cmd.Wait()
	if !WaitGroupGone(cmd.Process.Pid, 0) {
		t.Fatal("expected WaitGroupGone with zero timeout to return true once group is gone")
	}
}

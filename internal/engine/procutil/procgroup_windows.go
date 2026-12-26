//go:build windows

package procutil

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

const (
	taskkillTimeout           = 5 * time.Second
	createNewProcessGroupFlag = 0x00000200
	ctrlBreakEvent            = 1
)

var (
	modKernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procGenerateConsoleCtrlEvent = modKernel32.NewProc("GenerateConsoleCtrlEvent")
	procCreateJobObjectW         = modKernel32.NewProc("CreateJobObjectW")
	procSetInformationJobObject  = modKernel32.NewProc("SetInformationJobObject")
	procAssignProcessToJobObject = modKernel32.NewProc("AssignProcessToJobObject")
)

const (
	jobObjectExtendedLimitInformation = 9
	jobObjectLimitKillOnJobClose      = 0x2000
	processAllAccess                  = 0x001F0FFF
	processQueryInformation           = 0x0400
)

type ioCounters struct {
	ReadOperationCount  uint64
	WriteOperationCount uint64
	OtherOperationCount uint64
	ReadTransferCount   uint64
	WriteTransferCount  uint64
	OtherTransferCount  uint64
}

type jobObjectBasicLimitInfo struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type jobObjectExtendedLimitInfo struct {
	BasicLimitInformation jobObjectBasicLimitInfo
	IoInfo                ioCounters
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

// ConfigureGroup starts the child process in its own process group so CTRL_BREAK_EVENT
// can pause yt-dlp gracefully without affecting the parent daemon console.
func ConfigureGroup(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.CreationFlags |= createNewProcessGroupFlag
}

// AssignKillOnClose attaches a started process handle to a Windows Job Object configured
// with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE so child trees exit if the daemon terminates.
func AssignKillOnClose(pid int) (uintptr, error) {
	if pid <= 0 {
		return 0, nil
	}
	job, _, err := procCreateJobObjectW.Call(0, 0)
	if job == 0 {
		return 0, err
	}
	var info jobObjectExtendedLimitInfo
	info.BasicLimitInformation.LimitFlags = jobObjectLimitKillOnJobClose
	r1, _, setErr := procSetInformationJobObject.Call(
		job,
		jobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uintptr(unsafe.Sizeof(info)),
	)
	if r1 == 0 {
		_ = syscall.CloseHandle(syscall.Handle(job))
		return 0, setErr
	}
	hProc, openErr := syscall.OpenProcess(processAllAccess, false, uint32(pid))
	if openErr != nil {
		_ = syscall.CloseHandle(syscall.Handle(job))
		return 0, openErr
	}
	defer func() { _ = syscall.CloseHandle(hProc) }()
	assigned, _, assignErr := procAssignProcessToJobObject.Call(job, uintptr(hProc))
	if assigned == 0 {
		_ = syscall.CloseHandle(syscall.Handle(job))
		return 0, assignErr
	}
	return job, nil
}

// SignalGroup sends CTRL_BREAK_EVENT for SIGINT (graceful pause) and falls back to
// taskkill /T /F for termination signals.
func SignalGroup(pgid int, sig syscall.Signal) error {
	if pgid <= 0 {
		return nil
	}
	if sig == syscall.SIGINT {
		r1, _, _ := procGenerateConsoleCtrlEvent.Call(ctrlBreakEvent, uintptr(pgid))
		if r1 != 0 {
			return nil
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), taskkillTimeout)
	defer cancel()
	if err := exec.CommandContext(ctx, "taskkill", "/T", "/F", "/PID", strconv.Itoa(pgid)).Run(); err == nil {
		return nil
	}
	proc, err := os.FindProcess(pgid)
	if err != nil {
		return nil
	}
	defer func() { _ = proc.Release() }()
	err = proc.Kill()
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return err
}

// GroupAlive reports whether the given process ID is still running.
func GroupAlive(pgid int) bool {
	if pgid <= 0 {
		return false
	}
	h, err := syscall.OpenProcess(processQueryInformation, false, uint32(pgid))
	if err != nil {
		return false
	}
	defer func() { _ = syscall.CloseHandle(h) }()
	var code uint32
	if err := syscall.GetExitCodeProcess(h, &code); err != nil {
		return false
	}
	return code == 259
}

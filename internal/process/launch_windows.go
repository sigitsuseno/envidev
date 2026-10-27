//go:build windows

package process

import "syscall"

func platformSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags:  syscall.CREATE_NEW_PROCESS_GROUP,
	}
}

func isProcessRunning(pid int) bool {
	h, err := syscall.OpenProcess(0x1000, false, uint32(pid))
	if err != nil {
		return false
	}
	syscall.CloseHandle(h)
	return true
}

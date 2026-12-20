//go:build windows

package process

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

// GetForegroundProcess returns the PID of the foreground window's process.
// Windows-specific implementation using GetForegroundWindow + GetWindowThreadProcessId.
func GetForegroundProcess() (int, error) {
	if runtime.GOOS != "windows" {
		return 0, errors.New("foreground process detection only supported on Windows")
	}

	// Load user32.dll
	user32 := windows.NewLazySystemDLL("user32.dll")
	getForegroundWindow := user32.NewProc("GetForegroundWindow")
	getWindowThreadProcessId := user32.NewProc("GetWindowThreadProcessId")

	hwnd, _, _ := getForegroundWindow.Call()
	if hwnd == 0 {
		return 0, fmt.Errorf("no foreground window")
	}

	var processID uint32
	_, _, _ = getWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&processID)))
	if processID == 0 {
		return 0, fmt.Errorf("could not get process ID from foreground window")
	}

	return int(processID), nil
}

package distribution

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows API constants
const (
	// GetForegroundWindow retrieves a handle to the foreground window
	GetForegroundWindow = 0x00000005
	// GetWindowThreadProcessId retrieves the identifier of the thread that created the specified window
	GetWindowThreadProcessId = 0x00000178
	// GetModuleFileNameExW retrieves the full path of the executable for a process
	GetModuleFileNameExW = 0x000000C4
	// OpenProcess opens an existing local process object
	OpenProcess = 0x0000007F
	// CloseHandle closes an open object handle
	CloseHandle = 0x00000063
)

// Process access rights
const (
	PROCESS_QUERY_LIMITED_INFORMATION = 0x1000
)

// detectForegroundAppWindows uses Windows API to get the foreground window's process name
func detectForegroundAppWindows() string {
	// Load user32.dll for GetForegroundWindow and GetWindowThreadProcessId
	user32 := windows.NewLazySystemDLL("user32.dll")
	getForegroundWindow := user32.NewProc("GetForegroundWindow")
	getWindowThreadProcessId := user32.NewProc("GetWindowThreadProcessId")

	// Get foreground window handle
	hwnd, _, _ := getForegroundWindow.Call()
	if hwnd == 0 {
		// No foreground window
		return ""
	}

	// Get process ID from window handle
	var processID uint32
	_, _, _ = getWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&processID)))
	if processID == 0 {
		return ""
	}

	// Open process to get executable name
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	openProcess := kernel32.NewProc("OpenProcess")
	closeHandle := kernel32.NewProc("CloseHandle")

	handle, _, _ := openProcess.Call(
		PROCESS_QUERY_LIMITED_INFORMATION,
		0,
		uintptr(processID),
	)
	if handle == 0 {
		return ""
	}
	defer closeHandle.Call(handle)

	// Get module file name (executable path)
	psapi := windows.NewLazySystemDLL("psapi.dll")
	getModuleFileNameEx := psapi.NewProc("GetModuleFileNameExW")

	var buf [windows.MAX_PATH]uint16
	n, _, _ := getModuleFileNameEx.Call(
		handle,
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(windows.MAX_PATH),
	)
	if n == 0 {
		return ""
	}

	// Convert to string and extract executable name
	path := windows.UTF16ToString(buf[:n])
	return extractExeName(path)
}

// extractExeName extracts the executable name from a full path
func extractExeName(path string) string {
	// Find last backslash or forward slash
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '\\' || path[i] == '/' {
			return path[i+1:]
		}
	}
	return path
}

// GetForegroundProcess returns the PID of the foreground window's process
// This is a standalone function that can be called from process/manager.go
func GetForegroundProcess() (int, error) {
	user32 := windows.NewLazySystemDLL("user32.dll")
	getForegroundWindow := user32.NewProc("GetForegroundWindow")
	getWindowThreadProcessId := user32.NewProc("GetWindowThreadProcessId")

	hwnd, _, _ := getForegroundWindow.Call()
	if hwnd == 0 {
		return 0, nil
	}

	var processID uint32
	_, _, _ = getWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&processID)))
	if processID == 0 {
		return 0, nil
	}

	return int(processID), nil
}

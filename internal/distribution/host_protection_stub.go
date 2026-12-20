//go:build !windows

package distribution

// detectForegroundAppWindows is a stub for non-Windows platforms.
// On non-Windows, we can't easily detect foreground app without X11/Wayland APIs.
func detectForegroundAppWindows() string {
	return ""
}

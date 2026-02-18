package port

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

// PortRange is the range we use for auto-assigned dev ports (inclusive).
const (
	PortRangeStart = 3000
	PortRangeEnd   = 3999
)

// FindAvailablePort returns a port that is currently free to use and a release func to call when the app exits.
// Prefers preferred if it's in range and available; otherwise picks any free port in PortRangeStart..PortRangeEnd.
// Uses file-based locking so multiple tea processes get distinct ports.
func FindAvailablePort(preferred int) (port int, release func(), err error) {
	if preferred >= PortRangeStart && preferred <= PortRangeEnd {
		if claimPort(preferred) {
			return preferred, func() { releasePort(preferred) }, nil
		}
	}
	for p := PortRangeStart; p <= PortRangeEnd; p++ {
		if claimPort(p) {
			return p, func() { releasePort(p) }, nil
		}
	}
	// Fallback: let OS choose (no lock file; port is ephemeral)
	p, err := findOSPort()
	if err != nil {
		return 0, nil, err
	}
	return p, func() {}, nil
}

func getPortsDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	portsDir := filepath.Join(configDir, "tea", "ports")
	if err := os.MkdirAll(portsDir, 0755); err != nil {
		return "", err
	}
	return portsDir, nil
}

// claimPort tries to claim the port via a lock file (O_CREATE|O_EXCL). Returns true if claimed.
// Removes stale lock files (process no longer running).
func claimPort(port int) bool {
	dir, err := getPortsDir()
	if err != nil {
		return false
	}
	path := filepath.Join(dir, strconv.Itoa(port))
	// Remove stale: if file exists, check if PID is still running
	if b, err := os.ReadFile(path); err == nil {
		if pid, err := strconv.Atoi(string(b)); err == nil && !processExists(pid) {
			os.Remove(path)
		} else {
			return false
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return false
	}
	_, _ = f.WriteString(strconv.Itoa(os.Getpid()))
	f.Close()
	return true
}

func releasePort(port int) {
	dir, _ := getPortsDir()
	if dir != "" {
		os.Remove(filepath.Join(dir, strconv.Itoa(port)))
	}
}

func processExists(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = proc.Signal(syscall.Signal(0))
	return err == nil
}

func findOSPort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	addr := l.Addr().(*net.TCPAddr)
	return addr.Port, nil
}

package run

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/pikachu/tea/internal/config"
	"github.com/pikachu/tea/internal/port"
)

// killChildGroup sends SIGKILL to the child's process group (only safe when child was started with Setpgid: true).
func killChildGroup(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	pgid, err := syscall.Getpgid(cmd.Process.Pid)
	if err != nil || pgid <= 0 {
		return
	}
	syscall.Kill(-pgid, syscall.SIGKILL)
}

// RunApp runs the registered app with port env and process-group signal handling.
func RunApp(app config.App, portOverride int) {
	preferred := app.Port
	if portOverride != 0 {
		preferred = portOverride
	}
	p, release, err := port.FindAvailablePort(preferred)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not find an available port: %v\n", err)
		os.Exit(1)
	}
	defer release()
	portStr := strconv.Itoa(p)
	fmt.Printf("Running '%s' in %s (PORT=%s)...\n", app.Name, app.Path, portStr)

	// Split command string into command and args
	// This is a naive split. For complex commands, the user should wrap in a script.
	parts := strings.Fields(app.Command)
	if len(parts) == 0 {
		fmt.Fprintf(os.Stderr, "Invalid command for app '%s'\n", app.Name)
		os.Exit(1)
	}

	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Dir = app.Path
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	// Child in its own process group so we can forward SIGINT and kill the whole subtree (no "process still running").
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// Inject port so dev servers use it; many tools read PORT, Vite uses VITE_PORT, etc.
	cmd.Env = append(os.Environ(),
		"PORT="+portStr,
		"VITE_PORT="+portStr,
		"DEV_PORT="+portStr,
	)

	if err = cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting app: %v\n", err)
		os.Exit(1)
	}
	// Forward SIGINT to child's process group so pnpm/node all exit; then Wait returns.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		if cmd.Process != nil {
			syscall.Kill(-cmd.Process.Pid, syscall.SIGINT)
		}
	}()
	err = cmd.Wait()
	signal.Stop(sigCh)
	if err != nil {
		errStr := err.Error()
		// Child exited due to signal (e.g. Ctrl+C): exit 0 without printing so the prompt stays on one line.
		// Check error string so we don't depend on Sys() type (e.g. darwin).
		if strings.Contains(errStr, "signal:") {
			killChildGroup(cmd)
			os.Exit(0)
		}
		// Also try WaitStatus.Signaled() for *exec.ExitError
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr != nil {
			if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				killChildGroup(cmd)
				os.Exit(0)
			}
		}
		fmt.Fprintf(os.Stderr, "Error running app: %v\n", err)
		os.Exit(1)
	}
}

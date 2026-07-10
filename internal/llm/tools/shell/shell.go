package shell

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/JePhyllisCyber/AutoAgent/internal/config"
)

type PersistentShell struct {
	cmd          *exec.Cmd
	stdin        *os.File
	isAlive      bool
	cwd          string
	mu           sync.Mutex
	commandQueue chan *commandExecution
	closeOnce    sync.Once
}

// markDead flips isAlive to false and closes the command queue exactly once.
// Both the command-processor goroutine (on panic) and the cmd.Wait goroutine
// (on process exit) route through here, so the channel can never be closed
// twice (which would panic) and producers can observe death under the lock.
func (s *PersistentShell) markDead() {
	s.closeOnce.Do(func() {
		s.mu.Lock()
		s.isAlive = false
		s.mu.Unlock()
		close(s.commandQueue)
	})
}

type commandExecution struct {
	command    string
	timeout    time.Duration
	resultChan chan commandResult
	ctx        context.Context
}

type commandResult struct {
	stdout      string
	stderr      string
	exitCode    int
	interrupted bool
	err         error
}

var (
	shellInstance     *PersistentShell
	shellInstanceOnce sync.Once
	shellMu           sync.Mutex
)

func GetPersistentShell(workingDir string) *PersistentShell {
	shellMu.Lock()
	defer shellMu.Unlock()
	shellInstanceOnce.Do(func() {
		shellInstance = newPersistentShell(workingDir)
	})

	if shellInstance == nil {
		shellInstance = newPersistentShell(workingDir)
	} else {
		shellInstance.mu.Lock()
		alive := shellInstance.isAlive
		cwd := shellInstance.cwd
		shellInstance.mu.Unlock()
		if !alive {
			shellInstance = newPersistentShell(cwd)
		}
	}

	return shellInstance
}

// resolveShellPath picks a shell binary that actually exists on the host and
// returns sensible default args for it. Resolution order:
//  1. the configured/explicit path, if it resolves via LookPath or exists on disk;
//  2. a PATH lookup for "bash" (finds Git Bash on Windows when Git is installed);
//  3. well-known Git Bash install locations (Windows only);
//  4. powershell.exe / cmd.exe as a last-resort Windows fallback;
//  5. the original path (or "/bin/bash" if empty) on Unix.
//
// This exists because the MSYS-style SHELL env ("/bin/bash.exe") inherited under
// Git Bash is not a valid Win32 path and would otherwise make cmd.Start() fail.
func resolveShellPath(shellPath string) (string, []string) {
	bashArgs := []string{"-l"}
	if shellPath != "" {
		if _, err := exec.LookPath(shellPath); err == nil {
			return shellPath, bashArgs
		}
		if fi, err := os.Stat(shellPath); err == nil && !fi.IsDir() {
			return shellPath, bashArgs
		}
	}
	if p, err := exec.LookPath("bash"); err == nil {
		return p, bashArgs
	}
	if runtime.GOOS == "windows" {
		for _, candidate := range []string{
			`C:\Program Files\Git\bin\bash.exe`,
			`C:\Program Files\Git\usr\bin\bash.exe`,
			`C:\Program Files (x86)\Git\bin\bash.exe`,
			`C:\Program Files (x86)\Git\usr\bin\bash.exe`,
		} {
			if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
				return candidate, bashArgs
			}
		}
		if p, err := exec.LookPath("powershell.exe"); err == nil {
			return p, []string{"-NoLogo"}
		}
		return "cmd.exe", nil
	}
	if shellPath == "" {
		return "/bin/bash", bashArgs
	}
	return shellPath, bashArgs
}

func newPersistentShell(cwd string) *PersistentShell {
	// Get shell configuration from config
	cfg := config.Get()
	
	// Source order: explicit config > SHELL env > "/bin/bash".
	var shellPath string
	var shellArgs []string
	if cfg != nil {
		shellPath = cfg.Shell.Path
		shellArgs = cfg.Shell.Args
	}
	if shellPath == "" {
		shellPath = os.Getenv("SHELL")
	}

	// Resolve to a binary that actually exists on this host. On Windows the
	// inherited SHELL env (e.g. "/bin/bash.exe") is an MSYS path a native
	// process cannot exec — without this, cmd.Start() fails, newPersistentShell
	// returns nil, and the bash tool panics dereferencing the nil receiver.
	resolvedPath, defaultArgs := resolveShellPath(shellPath)
	shellPath = resolvedPath
	if len(shellArgs) == 0 {
		shellArgs = defaultArgs
	}

	cmd := exec.Command(shellPath, shellArgs...)
	cmd.Dir = cwd

	stdinPipe, err := cmd.StdinPipe()
	if err != nil {
		return nil
	}

	cmd.Env = append(os.Environ(), "GIT_EDITOR=true")

	err = cmd.Start()
	if err != nil {
		return nil
	}

	shell := &PersistentShell{
		cmd:          cmd,
		stdin:        stdinPipe.(*os.File),
		isAlive:      true,
		cwd:          cwd,
		commandQueue: make(chan *commandExecution, 10),
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Fprintf(os.Stderr, "Panic in shell command processor: %v\n", r)
				shell.markDead()
			}
		}()
		shell.processCommands()
	}()

	go func() {
		_ = cmd.Wait()
		shell.markDead()
	}()

	return shell
}

func (s *PersistentShell) processCommands() {
	for cmd := range s.commandQueue {
		result := s.execCommand(cmd.command, cmd.timeout, cmd.ctx)
		cmd.resultChan <- result
	}
}

func (s *PersistentShell) execCommand(command string, timeout time.Duration, ctx context.Context) commandResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.isAlive {
		return commandResult{
			stderr:   "Shell is not alive",
			exitCode: 1,
			err:      errors.New("shell is not alive"),
		}
	}

	tempDir := os.TempDir()
	stdoutFile := filepath.Join(tempDir, fmt.Sprintf("autoagent-stdout-%d", time.Now().UnixNano()))
	stderrFile := filepath.Join(tempDir, fmt.Sprintf("autoagent-stderr-%d", time.Now().UnixNano()))
	statusFile := filepath.Join(tempDir, fmt.Sprintf("autoagent-status-%d", time.Now().UnixNano()))
	cwdFile := filepath.Join(tempDir, fmt.Sprintf("autoagent-cwd-%d", time.Now().UnixNano()))

	defer func() {
		os.Remove(stdoutFile)
		os.Remove(stderrFile)
		os.Remove(statusFile)
		os.Remove(cwdFile)
	}()

	fullCommand := fmt.Sprintf(`
eval %s < /dev/null > %s 2> %s
EXEC_EXIT_CODE=$?
pwd > %s
echo $EXEC_EXIT_CODE > %s
`,
		shellQuote(command),
		shellQuote(stdoutFile),
		shellQuote(stderrFile),
		shellQuote(cwdFile),
		shellQuote(statusFile),
	)

	_, err := s.stdin.Write([]byte(fullCommand + "\n"))
	if err != nil {
		return commandResult{
			stderr:   fmt.Sprintf("Failed to write command to shell: %v", err),
			exitCode: 1,
			err:      err,
		}
	}

	interrupted := false

	startTime := time.Now()

	done := make(chan bool)
	go func() {
		for {
			select {
			case <-ctx.Done():
				s.killChildren()
				interrupted = true
				done <- true
				return

			case <-time.After(10 * time.Millisecond):
				if fileExists(statusFile) && fileSize(statusFile) > 0 {
					done <- true
					return
				}

				if timeout > 0 {
					elapsed := time.Since(startTime)
					if elapsed > timeout {
						s.killChildren()
						interrupted = true
						done <- true
						return
					}
				}
			}
		}
	}()

	<-done

	stdout := readFileOrEmpty(stdoutFile)
	stderr := readFileOrEmpty(stderrFile)
	exitCodeStr := readFileOrEmpty(statusFile)
	newCwd := readFileOrEmpty(cwdFile)

	exitCode := 0
	if exitCodeStr != "" {
		fmt.Sscanf(exitCodeStr, "%d", &exitCode)
	} else if interrupted {
		exitCode = 143
		stderr += "\nCommand execution timed out or was interrupted"
	}

	if newCwd != "" {
		s.cwd = strings.TrimSpace(newCwd)
	}

	return commandResult{
		stdout:      stdout,
		stderr:      stderr,
		exitCode:    exitCode,
		interrupted: interrupted,
	}
}

// killChildren terminates the command the shell is currently executing, so
// that a cancelled/timed-out call actually stops instead of running orphaned.
//
// On Unix we enumerate the shell's direct children (pgrep -P) and signal them.
// On Windows pgrep does not exist, so the old code was a silent no-op: a
// timed-out command kept running in the background. We instead query the
// shell's direct children via PowerShell's CIM provider (wmic is gone on
// Windows 11 24H2+) and taskkill /T each one. We deliberately do NOT kill the
// shell process itself, so its cwd/env survive for subsequent commands.
func (s *PersistentShell) killChildren() {
	if s.cmd == nil || s.cmd.Process == nil {
		return
	}
	pid := fmt.Sprintf("%d", s.cmd.Process.Pid)

	if runtime.GOOS == "windows" {
		for _, child := range windowsChildPIDs(pid) {
			// /T takes the child's whole subtree (pipes spawn subshells); /F
			// force-kills (equivalent to SIGKILL) so a stuck process can't
			// ignore it.
			_ = exec.Command("taskkill", "/F", "/T", "/PID", child).Run()
		}
		return
	}

	pgrepCmd := exec.Command("pgrep", "-P", pid)
	output, err := pgrepCmd.Output()
	if err != nil {
		return
	}

	for pidStr := range strings.SplitSeq(string(output), "\n") {
		if pidStr = strings.TrimSpace(pidStr); pidStr != "" {
			var child int
			fmt.Sscanf(pidStr, "%d", &child)
			if child > 0 {
				proc, err := os.FindProcess(child)
				if err == nil {
					proc.Signal(syscall.SIGKILL)
				}
			}
		}
	}
}

// windowsChildPIDs returns the PIDs whose parent process is the given PID,
// queried via PowerShell's CIM provider. Returns nil on any error (the caller
// treats a nil result as "nothing to kill").
func windowsChildPIDs(pid string) []string {
	// pid is our own Process.Pid (an integer), so interpolating it into the
	// filter string is safe — no injection surface.
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		fmt.Sprintf("Get-CimInstance Win32_Process -Filter \"ParentProcessId=%s\" | ForEach-Object { $_.ProcessId }", pid))
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	return strings.Fields(string(out))
}

func (s *PersistentShell) Exec(ctx context.Context, command string, timeoutMs int) (string, string, int, bool, error) {
	s.mu.Lock()
	alive := s.isAlive
	s.mu.Unlock()
	if !alive {
		return "", "Shell is not alive", 1, false, errors.New("shell is not alive")
	}

	timeout := time.Duration(timeoutMs) * time.Millisecond

	// Buffered so the recover path below can always write the result even if
	// nobody is currently reading.
	resultChan := make(chan commandResult, 1)
	ce := &commandExecution{
		command:    command,
		timeout:    timeout,
		resultChan: resultChan,
		ctx:        ctx,
	}
	// Guard against the race where the shell dies and commandQueue is closed
	// between the isAlive check above and this send (send-on-closed panics).
	func() {
		defer func() {
			if r := recover(); r != nil {
				resultChan <- commandResult{
					stderr:   "Shell is not alive",
					exitCode: 1,
					err:      errors.New("shell is not alive"),
				}
			}
		}()
		s.commandQueue <- ce
	}()

	result := <-resultChan
	return result.stdout, result.stderr, result.exitCode, result.interrupted, result.err
}

func (s *PersistentShell) Close() {
	s.mu.Lock()
	alive := s.isAlive
	s.mu.Unlock()
	if !alive {
		return
	}

	if s.stdin != nil {
		s.stdin.Write([]byte("exit\n"))
	}
	if s.cmd != nil && s.cmd.Process != nil {
		s.cmd.Process.Kill()
	}

	s.markDead()
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func readFileOrEmpty(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(content)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func fileSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}

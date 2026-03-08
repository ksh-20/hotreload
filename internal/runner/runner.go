package runner

import (
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/yourusername/hotreload/internal/logger"
)

const (
	gracefulShutdownTimeout = 3 * time.Second
	crashLoopThreshold      = 2 * time.Second
	maxCrashRetries         = 3
)

type Runner struct {
	cmdStr string
	log    *slog.Logger

	mu           sync.Mutex
	cmd          *exec.Cmd
	crashCount   int
	lastStart    time.Time
}

func New(cmdStr string, log *slog.Logger) *Runner {
	return &Runner{
		cmdStr: cmdStr,
		log:    log,
	}
}

func (r *Runner) Start() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.stopLocked()
	r.startLocked()
}

func (r *Runner) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopLocked()
}

func (r *Runner) startLocked() {
	if r.crashCount >= maxCrashRetries {
		elapsed := time.Since(r.lastStart)
		if elapsed < crashLoopThreshold {
			r.log.Warn("crash loop detected, waiting before restart",
				"crash_count", r.crashCount,
				"elapsed_ms", elapsed.Milliseconds(),
			)
			r.crashCount = 0
			return
		}
		r.crashCount = 0
	}

	parts := splitCommand(r.cmdStr)
	if len(parts) == 0 {
		r.log.Error("empty exec command")
		return
	}

	cmd := exec.Command(parts[0], parts[1:]...)

	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	// Stream output in real time, no buffering
	serverOut := logger.NewServerWriter(os.Stdout)
	cmd.Stdout = serverOut
	cmd.Stderr = serverOut

	if err := cmd.Start(); err != nil {
		r.log.Error("failed to start server", "error", err)
		return
	}

	r.cmd = cmd
	r.lastStart = time.Now()
	r.log.Info("server started", "pid", cmd.Process.Pid, "cmd", r.cmdStr)

	go r.watchProcess(cmd)
}

func (r *Runner) watchProcess(cmd *exec.Cmd) {
	err := cmd.Wait()

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.cmd != cmd {
		return
	}

	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if ok {
			status := exitErr.ProcessState
			if status.ExitCode() == -1 {
				r.log.Debug("server process terminated by signal")
				return
			}
		}
		elapsed := time.Since(r.lastStart)
		if elapsed < crashLoopThreshold {
			r.crashCount++
			r.log.Warn("server crashed quickly",
				"error", err,
				"uptime_ms", elapsed.Milliseconds(),
				"crash_count", r.crashCount,
			)
		} else {
			r.crashCount = 0
			r.log.Warn("server exited with error", "error", err)
		}
	} else {
		r.log.Info("server exited cleanly")
		r.crashCount = 0
	}
	r.cmd = nil
}

func (r *Runner) stopLocked() {
	if r.cmd == nil || r.cmd.Process == nil {
		return
	}

	pid := r.cmd.Process.Pid
	pgid := -pid

	r.log.Info("stopping server", "pid", pid)

	if err := syscall.Kill(pgid, syscall.SIGTERM); err != nil {
		r.log.Debug("SIGTERM failed, process may already be gone", "error", err)
		r.cmd = nil
		return
	}

	done := make(chan struct{})
	go func() {
		r.cmd.Wait()
		close(done)
	}()

	select {
	case <-done:
		r.log.Debug("server exited gracefully")
	case <-time.After(gracefulShutdownTimeout):
		r.log.Warn("server did not exit after SIGTERM, sending SIGKILL",
			"timeout_s", gracefulShutdownTimeout.Seconds(),
		)
		if err := syscall.Kill(pgid, syscall.SIGKILL); err != nil {
			r.log.Warn("SIGKILL failed", "error", err)
		}
		r.cmd.Wait()
	}

	r.cmd = nil
	r.log.Debug("server stopped, resources freed")
}

func splitCommand(cmd string) []string {
	var parts []string
	var current strings.Builder
	inQuote := false
	quoteChar := byte(0)

	for i := 0; i < len(cmd); i++ {
		c := cmd[i]
		switch {
		case inQuote && c == quoteChar:
			inQuote = false
		case !inQuote && (c == '"' || c == '\''):
			inQuote = true
			quoteChar = c
		case !inQuote && c == ' ':
			if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
		default:
			current.WriteByte(c)
		}
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	return parts
}
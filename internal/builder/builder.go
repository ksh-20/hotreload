package builder

import (
	"context"
	"log/slog"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/yourusername/hotreload/internal/runner"
)


type Builder struct {
	buildCmd string
	proc     *runner.Runner
	log      *slog.Logger

	mu        sync.Mutex
	cancelBld context.CancelFunc
	buildSeq  uint64             
	triggerCh chan struct{}
}

func New(buildCmd string, proc *runner.Runner, log *slog.Logger) *Builder {
	b := &Builder{
		buildCmd:  buildCmd,
		proc:      proc,
		log:       log,
		triggerCh: make(chan struct{}, 1),
	}
	go b.loop()
	return b
}

func (b *Builder) Trigger() {
	select {
	case b.triggerCh <- struct{}{}:
	default:
	}
}

func (b *Builder) loop() {
	for range b.triggerCh {
		b.runBuild()
	}
}

func (b *Builder) runBuild() {
	b.mu.Lock()
	if b.cancelBld != nil {
		b.cancelBld()
	}
	ctx, cancel := context.WithCancel(context.Background())
	b.cancelBld = cancel
	b.buildSeq++
	seq := b.buildSeq
	b.mu.Unlock()

	b.log.Info("build starting")
	start := time.Now()

	parts := splitCommand(b.buildCmd)
	if len(parts) == 0 {
		b.log.Error("empty build command")
		return
	}

	cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)

	cmd.Stdout = &prefixWriter{prefix: "  BUILD | ", log: b.log}
	cmd.Stderr = &prefixWriter{prefix: "  BUILD | ", log: b.log}

	if err := cmd.Run(); err != nil {
		b.mu.Lock()
		current := b.buildSeq
		b.mu.Unlock()

		if ctx.Err() != nil {
			b.log.Info("build superseded by new change", "seq", seq)
			return
		}
		if current != seq {
			b.log.Info("build discarded (newer build queued)", "seq", seq)
			return
		}

		b.log.Error("build failed",
			"duration_ms", time.Since(start).Milliseconds(),
			"error", err,
		)
		return
	}

	b.mu.Lock()
	current := b.buildSeq
	b.mu.Unlock()

	if current != seq {
		b.log.Info("build completed but superseded, not restarting server", "seq", seq)
		return
	}

	b.log.Info("build succeeded",
		"duration_ms", time.Since(start).Milliseconds(),
	)

	b.proc.Start()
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

type prefixWriter struct {
	prefix string
	log    *slog.Logger
	buf    strings.Builder
}

func (pw *prefixWriter) Write(p []byte) (int, error) {
	pw.buf.Write(p)
	for {
		s := pw.buf.String()
		idx := strings.IndexByte(s, '\n')
		if idx < 0 {
			break
		}
		line := strings.TrimRight(s[:idx], "\r")
		if line != "" {
			pw.log.Info(pw.prefix + line)
		}
		pw.buf.Reset()
		if idx+1 < len(s) {
			pw.buf.WriteString(s[idx+1:])
		}
	}
	return len(p), nil
}
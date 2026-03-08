package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
	colorGray   = "\033[90m"
	colorBold   = "\033[1m"
)

type PrettyHandler struct {
	mu     sync.Mutex
	w      io.Writer
	opts   slog.HandlerOptions
	attrs  []slog.Attr
	groups []string
}

func newPrettyHandler(w io.Writer, opts *slog.HandlerOptions) *PrettyHandler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}
	return &PrettyHandler{w: w, opts: *opts}
}

func (h *PrettyHandler) Enabled(_ context.Context, level slog.Level) bool {
	minLevel := slog.LevelInfo
	if h.opts.Level != nil {
		minLevel = h.opts.Level.Level()
	}
	return level >= minLevel
}

func (h *PrettyHandler) Handle(_ context.Context, r slog.Record) error {
	var sb strings.Builder

	sb.WriteString(colorGray)
	sb.WriteString(r.Time.Format(time.TimeOnly))
	sb.WriteString(colorReset)
	sb.WriteString(" ")

	switch r.Level {
	case slog.LevelDebug:
		sb.WriteString(colorGray + "DBG" + colorReset)
	case slog.LevelInfo:
		sb.WriteString(colorGreen + colorBold + "INF" + colorReset)
	case slog.LevelWarn:
		sb.WriteString(colorYellow + colorBold + "WRN" + colorReset)
	case slog.LevelError:
		sb.WriteString(colorRed + colorBold + "ERR" + colorReset)
	default:
		sb.WriteString(r.Level.String())
	}
	sb.WriteString(" ")

	sb.WriteString(colorBold)
	sb.WriteString(r.Message)
	sb.WriteString(colorReset)

	for _, a := range h.attrs {
		sb.WriteString(formatAttr(a))
	}

	r.Attrs(func(a slog.Attr) bool {
		sb.WriteString(formatAttr(a))
		return true
	})

	sb.WriteString("\n")

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := fmt.Fprint(h.w, sb.String())
	return err
}

func formatAttr(a slog.Attr) string {
	return fmt.Sprintf(" %s%s%s=%v", colorCyan, a.Key, colorReset, a.Value)
}

func (h *PrettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newAttrs := make([]slog.Attr, len(h.attrs)+len(attrs))
	copy(newAttrs, h.attrs)
	copy(newAttrs[len(h.attrs):], attrs)
	return &PrettyHandler{
		w:      h.w,
		opts:   h.opts,
		attrs:  newAttrs,
		groups: h.groups,
	}
}

func (h *PrettyHandler) WithGroup(name string) slog.Handler {
	newGroups := make([]string, len(h.groups)+1)
	copy(newGroups, h.groups)
	newGroups[len(h.groups)] = name
	return &PrettyHandler{
		w:      h.w,
		opts:   h.opts,
		attrs:  h.attrs,
		groups: newGroups,
	}
}

func New(w io.Writer) *slog.Logger {
	handler := newPrettyHandler(w, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	return slog.New(handler)
}


type ServerWriter struct {
	w      io.Writer
	prefix string
	mu     sync.Mutex
}

func NewServerWriter(w io.Writer) *ServerWriter {
	return &ServerWriter{
		w:      w,
		prefix: colorBlue + "[server] " + colorReset,
	}
}

func (sw *ServerWriter) Write(p []byte) (n int, err error) {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	lines := strings.Split(string(p), "\n")
	for i, line := range lines {
		if i == len(lines)-1 && line == "" {
			break
		}
		fmt.Fprintf(sw.w, "%s%s\n", sw.prefix, line)
	}
	return len(p), nil
}
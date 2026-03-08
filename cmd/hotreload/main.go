package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/yourusername/hotreload/internal/builder"
	"github.com/yourusername/hotreload/internal/debounce"
	"github.com/yourusername/hotreload/internal/logger"
	"github.com/yourusername/hotreload/internal/runner"
	"github.com/yourusername/hotreload/internal/watcher"
)

const version = "1.0.0"

func main() {
	var (
		rootDir      string
		buildCmd     string
		execCmd      string
		debounceMs   int
		showVersion  bool
		ignoreExtra  string
	)

	flag.StringVar(&rootDir, "root", ".", "Directory to watch for file changes")
	flag.StringVar(&buildCmd, "build", "", "Command to build the project (required)")
	flag.StringVar(&execCmd, "exec", "", "Command to run the built server (required)")
	flag.IntVar(&debounceMs, "debounce", 300, "Debounce delay in milliseconds")
	flag.BoolVar(&showVersion, "version", false, "Print version and exit")
	flag.StringVar(&ignoreExtra, "ignore", "", "Additional comma-separated patterns to ignore")
	flag.Parse()

	if showVersion {
		fmt.Printf("hotreload version %s\n", version)
		os.Exit(0)
	}

	if buildCmd == "" || execCmd == "" {
		fmt.Fprintln(os.Stderr, "error: --build and --exec flags are required")
		flag.Usage()
		os.Exit(1)
	}

	log := logger.New(os.Stdout)
	slog.SetDefault(log)

	log.Info("hotreload starting",
		"version", version,
		"root", rootDir,
		"debounce_ms", debounceMs,
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Info("received signal, shutting down", "signal", sig)
		cancel()
	}()

	proc := runner.New(execCmd, log)
	bld := builder.New(buildCmd, proc, log)
	deb := debounce.New(debounceMs, func() {
		bld.Trigger()
	})

	w, err := watcher.New(rootDir, ignoreExtra, deb.Signal, log)
	if err != nil {
		log.Error("failed to create watcher", "error", err)
		os.Exit(1)
	}
	defer w.Close()

	log.Info("triggering initial build")
	bld.Trigger()

	if err := w.Watch(ctx); err != nil && err != context.Canceled {
		log.Error("watcher error", "error", err)
		os.Exit(1)
	}

	proc.Stop()
	log.Info("hotreload stopped")
}
# hotreload

A zero-dependency hot reload CLI tool for Go projects. Watches your source tree for changes, rebuilds, and restarts your server automatically — all within ~2 seconds of a file save.

```
hotreload --root ./myproject --build "go build -o ./bin/server ./cmd/server" --exec "./bin/server"
```

---

## Table of Contents

- [Features](#features)
- [Quick Start](#quick-start)
- [Architecture](#architecture)
- [Design Decisions](#design-decisions)
- [Usage](#usage)
- [Configuration](#configuration)
- [Bonus Features Implemented](#bonus-features-implemented)
- [Project Structure](#project-structure)
- [Running Tests](#running-tests)
- [How It Works — Step by Step](#how-it-works--step-by-step)

---

## Features

**Core**
- ✅ Watches an entire directory tree (recursive, including nested subdirs)
- ✅ Rebuilds and restarts within ~2 seconds of a file save
- ✅ Triggers first build immediately on startup
- ✅ Streams server logs in real time (no buffering)
- ✅ Debounces rapid file events — no duplicate builds
- ✅ Cancels in-progress builds when newer changes arrive
- ✅ Kills entire process groups, not just the parent process

**Bonus**
- ✅ Dynamically watches newly created subdirectories
- ✅ Handles deleted directories gracefully
- ✅ Crash loop detection and backoff
- ✅ Handles stubborn processes (SIGTERM → SIGKILL escalation with timeout)
- ✅ Accounts for OS file descriptor limits (`EMFILE`)
- ✅ Ignores irrelevant files: `.git/`, `node_modules/`, `vendor/`, editor temp files, build artifacts
- ✅ Extra ignore patterns via `--ignore` flag
- ✅ Colored, structured real-time logging via `log/slog`

---

## Quick Start

### Prerequisites

- Go 1.21+

### Install

```bash
# Clone the repo
git clone https://github.com/ksh-20/hotreload
cd hotreload

# Build the binary
make build

# Or install to GOPATH/bin
make install
```

### Run the Demo

```bash
# Using make
make demo

# Or directly
./run_demo.sh
```

Then in another terminal:
```bash
curl http://localhost:8080/hello
# → Hello from the hot-reloaded server!
```

Edit `testserver/cmd/server/main.go`, change the `greeting` constant, and save. Watch the terminal — the server rebuilds and restarts in under 2 seconds.

---

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         hotreload                           │
│                                                             │
│  ┌──────────┐    events     ┌───────────┐    trigger        │
│  │  Watcher │─────────────▶│ Debouncer │─────────┐          │
│  │(fsnotify)│              │ (300ms)   │          │         │
│  └──────────┘              └───────────┘          ▼         │
│       │                                     ┌───────────┐   │
│       │ watches dirs recursively            │  Builder  │   │
│       │ handles new/deleted dirs            │           │   │
│       │                                     │ cancel in-│   │
│                                             │ flight if │   │
│                                             │ new change│   │
│                                             └─────┬─────┘   │
│                                                   │ success │
│                                                   ▼         │
│                                             ┌───────────┐   │
│                                             │  Runner   │   │
│                                             │           │   │
│                                             │ SIGTERM → │   │
│                                             │ SIGKILL   │   │
│                                             │ pgid kill │   │
│                                             └───────────┘   │
└─────────────────────────────────────────────────────────────┘
```

### Components

| Package | Responsibility |
|---|---|
| `internal/watcher` | Recursively watches the directory tree using `fsnotify`. Handles dynamic subdirectory creation/deletion and OS `EMFILE` limits. |
| `internal/debounce` | Coalesces rapid file events into a single callback using a resettable timer. |
| `internal/builder` | Executes the build command in a cancellable context. Cancels in-flight builds when a newer change arrives. |
| `internal/runner` | Manages the server process lifecycle. Kills by process group, implements SIGTERM→SIGKILL escalation, detects crash loops. |
| `internal/logger` | Custom `slog.Handler` with colored, human-readable output. `ServerWriter` streams server stdout/stderr in real time. |

---

## Design Decisions

### 1. Debounce, don't just throttle

Many editors (VS Code, GoLand) write files in multiple steps: they write to a temp file, then rename it into place. This produces a burst of 3–6 `fsnotify` events per save. A naive approach would trigger 6 builds.

The `Debouncer` uses a resettable timer: every new event restarts the countdown. The build only fires after the file system has been quiet for 300ms. This feels instant to the developer but eliminates duplicate builds.

### 2. Cancel in-flight builds

If a build takes 2 seconds and the developer saves again at 1.9 seconds, a naive tool would:
1. Complete the stale build
2. Start the server with old code
3. Then start another build
4. Restart the server again

`Builder` uses `context.WithCancel`. When a new trigger arrives, it cancels the current build context (`exec.CommandContext` will kill the subprocess), increments a sequence counter, and starts fresh. Only the build that completes with the current sequence number is allowed to start the server.

### 3. Kill by process group, not just PID

`go build` and many servers spawn child processes. Killing just the parent leaves orphans that may hold onto ports. 

`Runner` sets `SysProcAttr{Setpgid: true}` on the child, placing it in its own process group. On stop, it sends `SIGTERM` to `-pgid` (the negative of the PGID kills the entire group). After a 3-second grace period, it escalates to `SIGKILL` on the same group.

### 4. Crash loop detection

If a server crashes within 2 seconds of starting, `Runner` increments a crash counter. After 3 consecutive fast crashes, it stops restarting until the next successful build triggers a restart. This prevents a tight `start → crash → start → crash` loop that would spam the terminal and waste CPU.

### 5. Dynamic directory watching

`fsnotify` requires explicit `Add` calls — it doesn't auto-watch new subdirectories. When the watcher sees a `Create` event for a directory, it calls `addTree` on it, recursively adding new subdirs. Deleted directories are cleaned from the tracking map on `Remove`/`Rename` events.

### 6. OS file descriptor limits

Linux defaults to 8192 inotify watches per process. Large projects can exceed this. Rather than failing hard, the watcher catches `EMFILE`/`no space left` errors, logs a warning, and continues with the watches it could acquire. Critical source files still get watched even if not every vendor subdirectory does.

### 7. Real-time log streaming

`ServerWriter` is an `io.Writer` that splits on newlines and writes each line to stdout immediately, prefixed with `[server]`. There is no buffering or aggregation — log lines appear the instant the server writes them.

---

## Usage

```bash
hotreload --root <dir> --build "<cmd>" --exec "<cmd>" [options]
```

### Required Flags

| Flag | Description |
|---|---|
| `--root <dir>` | Directory to watch for file changes (recursively) |
| `--build "<cmd>"` | Command to build the project |
| `--exec "<cmd>"` | Command to run the built binary |

### Optional Flags

| Flag | Default | Description |
|---|---|---|
| `--debounce <ms>` | `300` | Quiet period in milliseconds before triggering a build |
| `--ignore <patterns>` | `""` | Comma-separated extra patterns to ignore |
| `--version` | | Print version and exit |

### Examples

```bash
# Basic Go project
hotreload \
  --root ./myproject \
  --build "go build -o ./bin/server ./cmd/server" \
  --exec "./bin/server"

# With custom port and extra ignore patterns
hotreload \
  --root . \
  --build "go build -o ./bin/api ./cmd/api" \
  --exec "./bin/api --port 9090" \
  --ignore "*.pb.go,testdata"

# Faster debounce for experienced typists
hotreload \
  --root . \
  --build "go build -o ./bin/server ." \
  --exec "./bin/server" \
  --debounce 150
```

---

## Configuration

### Files Always Ignored

The watcher automatically ignores these — no configuration needed:

**Directories:**
- `.git/`
- `node_modules/`
- `vendor/`
- `.idea/`, `.vscode/`

**File Extensions:**
- `.tmp`, `.swp`, `.swx` (editor swap files)
- `.orig`, `.bak`
- `.DS_Store`

**File Prefixes:**
- `.` (hidden files, emacs lock files like `.#main.go`)
- `#` (emacs temp files)

---

## Bonus Features Implemented

| Feature | Implementation |
|---|---|
| Dynamic subdirectory detection | `handleEvent` calls `addTree` on newly created directories |
| Deleted directory handling | `Remove`/`Rename` events clean the tracking map |
| Crash loop prevention | Crash counter + threshold in `runner.watchProcess` |
| Stubborn process handling | SIGTERM → 3s timeout → SIGKILL on process group |
| Resource cleanup | `cmd.Wait()` called after kill to reclaim kernel resources |
| OS fd limit handling | `EMFILE` caught in `addTree`, warns and continues |
| Extra ignore patterns | `--ignore` flag accepts comma-separated glob patterns |

---

## Project Structure

```
hotreload/
├── cmd/
│   └── hotreload/
│       └── main.go          # CLI entry point, flag parsing, wiring
├── internal/
│   ├── builder/
│   │   ├── builder.go       # Build orchestration with cancellation
│   │   └── builder_test.go
│   ├── debounce/
│   │   ├── debounce.go      # Resettable timer debouncer
│   │   └── debounce_test.go
│   ├── logger/
│   │   └── logger.go        # Colored slog handler + ServerWriter
│   ├── runner/
│   │   ├── runner.go        # Process lifecycle + crash loop detection
│   │   └── runner_test.go
│   └── watcher/
│       ├── watcher.go       # Recursive fsnotify wrapper
│       └── watcher_test.go
├── testserver/
│   ├── go.mod
│   └── cmd/
│       └── server/
│           └── main.go      # Demo HTTP server (edit this to see reload)
├── go.mod
├── go.sum
├── Makefile
├── run_demo.sh
└── README.md
```

---

## Running Tests

```bash
# All tests
make test

# With race detector
make test-race

# Specific package
go test ./internal/debounce/... -v
go test ./internal/runner/... -v
go test ./internal/watcher/... -v
go test ./internal/builder/... -v
```

---

## How It Works — Step by Step

1. **Startup**: `main.go` parses flags and wires together Watcher → Debouncer → Builder → Runner.

2. **Initial build**: Before the watch loop starts, `bld.Trigger()` is called directly, so the server starts immediately without waiting for a file change.

3. **File change**: A developer saves `main.go`. `fsnotify` fires a `Write` event.

4. **Filtering**: The watcher checks the path against ignored dirs/extensions/prefixes. It passes.

5. **Debouncing**: The debouncer's timer is reset. If the editor writes 4 more events in the next 100ms (common with VS Code), they all reset the timer. After 300ms of quiet, the callback fires.

6. **Build triggered**: `Builder.Trigger()` is called. If a previous build was running, its context is cancelled (killing the subprocess). A new build starts.

7. **Build runs**: `go build` runs as a subprocess with `exec.CommandContext`. Its output streams line-by-line to the logger with a `BUILD |` prefix.

8. **Build succeeds**: Builder checks the sequence number — if no newer build has been triggered, it calls `proc.Start()`.

9. **Old server stopped**: Runner sends `SIGTERM` to the old server's process group. It waits up to 3 seconds for a graceful exit. If it doesn't exit, `SIGKILL` is sent to the group.

10. **New server started**: The new binary is launched. Its stdout/stderr pipes to `ServerWriter`, which writes each line to stdout tagged with `[server]` in real time.

11. **Crash loop guard**: If the server exits within 2 seconds, the crash counter increments. After 3 consecutive fast crashes, the runner pauses restarts until a new successful build arrives.

---

## Dependencies

| Dependency | Purpose |
|---|---|
| `github.com/fsnotify/fsnotify` | Cross-platform filesystem event source (allowed per spec) |
| `log/slog` | Structured logging (Go stdlib, required per spec) |

All other logic — debouncing, process management, build cancellation, crash detection — is implemented from scratch.

---

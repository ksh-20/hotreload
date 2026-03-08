package watcher

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"
)

var ignoredDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	".idea":        true,
	".vscode":      true,
	"__pycache__":  true,
}

var ignoredExts = map[string]bool{
	".tmp":   true,
	".swp":   true,
	".swx":   true,
	"~":      true,
	".orig":  true,
	".bak":   true,
	".DS_Store": true,
}

var ignoredPrefixes = []string{".", "#", "~"}

type Watcher struct {
	root          string
	fsw           *fsnotify.Watcher
	onChange      func()
	log           *slog.Logger
	extraIgnore   []string

	mu      sync.Mutex
	watched map[string]bool
}


func New(rootDir, extraIgnore string, onChange func(), log *slog.Logger) (*Watcher, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, err
	}

	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	var extra []string
	if extraIgnore != "" {
		for _, p := range strings.Split(extraIgnore, ",") {
			p = strings.TrimSpace(p)
			if p != "" {
				extra = append(extra, p)
			}
		}
	}

	w := &Watcher{
		root:        absRoot,
		fsw:         fsw,
		onChange:    onChange,
		log:         log,
		extraIgnore: extra,
		watched:     make(map[string]bool),
	}

	if err := w.addTree(absRoot); err != nil {
		fsw.Close()
		return nil, err
	}

	return w, nil
}

func (w *Watcher) Close() error {
	return w.fsw.Close()
}

func (w *Watcher) Watch(ctx context.Context) error {
	w.log.Info("watching for changes", "root", w.root)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case event, ok := <-w.fsw.Events:
			if !ok {
				return nil
			}
			w.handleEvent(event)

		case err, ok := <-w.fsw.Errors:
			if !ok {
				return nil
			}
			w.log.Warn("watcher error", "error", err)
		}
	}
}

func (w *Watcher) handleEvent(event fsnotify.Event) {
	path := event.Name

	if w.shouldIgnore(path) {
		return
	}

	w.log.Debug("file event", "op", event.Op.String(), "path", path)

	if event.Has(fsnotify.Create) {
		info, err := os.Stat(path)
		if err == nil && info.IsDir() {
			w.log.Info("new directory detected, adding to watch", "path", path)
			if err := w.addTree(path); err != nil {
				w.log.Warn("failed to watch new directory", "path", path, "error", err)
			}
			return
		}
	}

	if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
		w.mu.Lock()
		delete(w.watched, path)
		w.mu.Unlock()
	}

	if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) ||
		event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
		w.log.Info("change detected", "path", shortPath(w.root, path), "op", event.Op.String())
		w.onChange()
	}
}


func (w *Watcher) addTree(root string) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			w.log.Warn("skipping unreadable path", "path", path, "error", err)
			return filepath.SkipDir
		}
		if !d.IsDir() {
			return nil
		}
		if w.shouldIgnoreDir(path) {
			return filepath.SkipDir
		}

		w.mu.Lock()
		alreadyWatched := w.watched[path]
		w.mu.Unlock()

		if alreadyWatched {
			return nil
		}

		if err := w.fsw.Add(path); err != nil {
			if strings.Contains(err.Error(), "too many open files") ||
				strings.Contains(err.Error(), "no space left") {
				w.log.Warn("OS file watch limit reached, some dirs may not be watched",
					"path", path, "error", err)
				return nil
			}
			return err
		}

		w.mu.Lock()
		w.watched[path] = true
		w.mu.Unlock()

		w.log.Debug("watching directory", "path", path)
		return nil
	})
}

func (w *Watcher) shouldIgnore(path string) bool {
	base := filepath.Base(path)
	ext := filepath.Ext(path)

	if ignoredExts[ext] || ignoredExts[base] {
		return true
	}

	for _, prefix := range ignoredPrefixes {
		if strings.HasPrefix(base, prefix) {
			return true
		}
	}

	for _, pattern := range w.extraIgnore {
		if matched, _ := filepath.Match(pattern, base); matched {
			return true
		}
		if strings.Contains(path, pattern) {
			return true
		}
	}

	return w.shouldIgnoreDir(path)
}

func (w *Watcher) shouldIgnoreDir(path string) bool {
	parts := strings.Split(path, string(filepath.Separator))
	for _, part := range parts {
		if ignoredDirs[part] {
			return true
		}
	}

	for _, pattern := range w.extraIgnore {
		if strings.Contains(path, pattern) {
			return true
		}
	}

	return false
}

func shortPath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return rel
}
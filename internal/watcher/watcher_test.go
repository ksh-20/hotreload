package watcher

import (
	"testing"
)

func TestShouldIgnore(t *testing.T) {
	w := &Watcher{
		root:    "/project",
		watched: make(map[string]bool),
	}

	cases := []struct {
		path   string
		ignore bool
	}{
		{"/project/.git/config", true},
		{"/project/node_modules/lodash/index.js", true},
		{"/project/main.go", false},
		{"/project/internal/handler.go", false},
		{"/project/main.go.swp", true},
		{"/project/.#main.go", true},
		{"/project/main.go~", false},
		{"/project/vendor/lib/lib.go", true},
		{"/project/cmd/server/main.go", false},
	}

	for _, tc := range cases {
		got := w.shouldIgnore(tc.path)
		if got != tc.ignore {
			t.Errorf("shouldIgnore(%q) = %v, want %v", tc.path, got, tc.ignore)
		}
	}
}

func TestShouldIgnoreDir(t *testing.T) {
	w := &Watcher{
		root:    "/project",
		watched: make(map[string]bool),
	}

	cases := []struct {
		path   string
		ignore bool
	}{
		{"/project/.git", true},
		{"/project/node_modules", true},
		{"/project/internal", false},
		{"/project/cmd/server", false},
		{"/project/vendor", true},
	}

	for _, tc := range cases {
		got := w.shouldIgnoreDir(tc.path)
		if got != tc.ignore {
			t.Errorf("shouldIgnoreDir(%q) = %v, want %v", tc.path, got, tc.ignore)
		}
	}
}

func TestShortPath(t *testing.T) {
	result := shortPath("/project", "/project/internal/main.go")
	if result != "internal/main.go" {
		t.Errorf("expected 'internal/main.go', got %q", result)
	}
}
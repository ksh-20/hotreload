package runner

import (
	"testing"
)

func TestSplitCommand(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			"go build -o ./bin/server ./cmd/server",
			[]string{"go", "build", "-o", "./bin/server", "./cmd/server"},
		},
		{
			"./bin/server",
			[]string{"./bin/server"},
		},
		{
			`./bin/server --addr "0.0.0.0:8080"`,
			[]string{"./bin/server", "--addr", "0.0.0.0:8080"},
		},
		{
			"  multiple   spaces  ",
			[]string{"multiple", "spaces"},
		},
		{
			"",
			nil,
		},
	}

	for _, tc := range cases {
		got := splitCommand(tc.input)
		if len(got) != len(tc.expected) {
			t.Errorf("splitCommand(%q): len=%d, want %d (got %v)", tc.input, len(got), len(tc.expected), got)
			continue
		}
		for i := range got {
			if got[i] != tc.expected[i] {
				t.Errorf("splitCommand(%q)[%d] = %q, want %q", tc.input, i, got[i], tc.expected[i])
			}
		}
	}
}
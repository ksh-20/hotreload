package builder

import (
	"testing"
)

func TestSplitCommand_Builder(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			"go build -o ./bin/server ./cmd/server",
			[]string{"go", "build", "-o", "./bin/server", "./cmd/server"},
		},
		{
			"",
			nil,
		},
		{
			`go build -ldflags "-X main.Version=1.0" ./...`,
			[]string{"go", "build", "-ldflags", "-X main.Version=1.0", "./..."},
		},
	}

	for _, tc := range cases {
		got := splitCommand(tc.input)
		if len(got) != len(tc.expected) {
			t.Errorf("splitCommand(%q): got %v, want %v", tc.input, got, tc.expected)
			continue
		}
		for i := range got {
			if got[i] != tc.expected[i] {
				t.Errorf("splitCommand(%q)[%d] = %q, want %q", tc.input, i, got[i], tc.expected[i])
			}
		}
	}
}

func TestPrefixWriter(t *testing.T) {
	pw := &prefixWriter{prefix: "TEST | "}
	inputs := []string{
		"hello\n",
		"multi\nline\noutput\n",
		"no newline at end",
		"\n\n\n",
	}
	for _, input := range inputs {
		_, err := pw.Write([]byte(input))
		if err != nil {
			t.Errorf("Write(%q) returned error: %v", input, err)
		}
	}
}
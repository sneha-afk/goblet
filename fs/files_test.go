package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("%v", err)
	}
	home = filepath.ToSlash(home)

	tests := []struct {
		name     string
		path     string
		expected string
	}{
		{
			name:     "expands home when ~ is prefixed",
			path:     "~/docs/lol.png",
			expected: home + "/docs/lol.png",
		},
		{
			name:     "does not expand in middle of path",
			path:     "/docs/~/lol.png",
			expected: "/docs/~/lol.png",
		},
		{
			name:     "expands home when just ~",
			path:     "~",
			expected: home,
		},
	}

	for _, tt := range tests {
		actual, err := ExpandHome(tt.path)
		actual = filepath.ToSlash(actual)

		if err != nil {
			t.Fatalf("%v", err)
		}

		if actual != tt.expected {
			t.Fatalf("%v: expected %v, saw %v", tt.path, tt.expected, actual)
		}
	}
}

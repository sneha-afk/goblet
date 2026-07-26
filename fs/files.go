// Package fs contains utilities for file traversal and manipulation.
package fs

import (
	"os"
	"path/filepath"
	"strings"
)

// ExpandHome fully expands a path that may start with ~ so the
// path is fully qualified. No-op if no ~ is present.
// Raises if expanding the home directory fails.
func ExpandHome(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}

		if path == "~" {
			return home, nil
		}

		return filepath.Join(home, path[2:]), nil
	}

	return path, nil
}

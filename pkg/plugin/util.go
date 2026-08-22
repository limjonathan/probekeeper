package plugin

import (
	"path/filepath"
	"strings"
)

func filepathBase(p string) string {
	return filepath.Base(p)
}

func sanitize(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 500 {
		s = s[:497] + "..."
	}
	return s
}

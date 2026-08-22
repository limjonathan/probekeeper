package repo

import (
	"fmt"
	"os"
	"path/filepath"
)

const ConfigFile = "status.yaml"

func FindRoot(start string) (string, error) {
	dir := start
	for {
		if _, err := os.Stat(filepath.Join(dir, ConfigFile)); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no %s found in %s or any parent directory", ConfigFile, start)
		}
		dir = parent
	}
}

func IncidentsPath(root string) string {
	return filepath.Join(root, "incidents")
}

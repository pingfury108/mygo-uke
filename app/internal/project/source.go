package project

import (
	"os"
	"path/filepath"
	"strings"
)

// ResolveSource returns the absolute path of a project's source video. A
// relative source is relative to project.json, so the project folder stays
// self-contained when it moves or is shared; an absolute one is an older
// project that keeps its video elsewhere.
func ResolveSource(projectPath, source string) string {
	source = expandHome(source)
	if source == "" || filepath.IsAbs(source) || projectPath == "" {
		return source
	}
	return filepath.Join(filepath.Dir(projectPath), source)
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	return path
}

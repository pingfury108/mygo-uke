//go:build !ios

package project

import (
	"os"
	"path/filepath"
)

// Root is the local project library, overridable for tests and portable use.
func Root() string {
	if value := os.Getenv("MYGO_UKE_PROJECTS"); value != "" {
		return value
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "mygo-uke", "projects")
}

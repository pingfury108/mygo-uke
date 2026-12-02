//go:build ios

package project

import (
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

// Root is Documents/projects on iOS, where the Files app can reach it too.
func Root() string {
	if value := os.Getenv("MYGO_UKE_PROJECTS"); value != "" {
		return value
	}
	dir, err := mygo.App.Path(mygo.PathDocuments)
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "projects")
}

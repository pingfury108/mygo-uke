//go:build !ios

package app

import "github.com/egoist/mygo"

// previewFile hands the file to the desktop's default app.
func previewFile(path string) error {
	return mygo.Shell.PreviewItem(path)
}

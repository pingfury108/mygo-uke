//go:build ios

package app

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
)

// exportTarget writes into the app's Documents, then shares the finished
// file: iOS has no save panel that hands an app a writable path.
func (a *app) exportTarget(name string) (string, error) {
	if !strings.HasSuffix(strings.ToLower(name), ".mp4") {
		name += ".mp4"
	}
	name = strings.ReplaceAll(name, "/", "-")
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "exports")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	base := strings.TrimSuffix(name, filepath.Ext(name))
	return filepath.Join(dir, base+"-"+time.Now().Format("20060102-150405")+".mp4"), nil
}

// shareExport shows the system share sheet with the video and, when asked
// for, the SRT file.
func shareExport(video, srt string) error {
	files := []string{video}
	if srt != "" {
		files = append(files, srt)
	}
	return mygo.Share(mygo.ShareOptions{Files: files})
}

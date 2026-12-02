//go:build ios

package pipeline

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// archiveSource copies the picked video into the project. iOS pickers hand
// out temporary copies, so a project must keep its own to survive a restart.
func archiveSource(projectDir, source string) (string, error) {
	ext := strings.ToLower(filepath.Ext(source))
	if ext == "" {
		ext = ".mp4"
	}
	mediaDir := filepath.Join(projectDir, "media")
	if err := os.MkdirAll(mediaDir, 0o700); err != nil {
		return "", err
	}
	target := filepath.Join(mediaDir, "source"+ext)
	in, err := os.Open(source)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(target)
		return "", fmt.Errorf("copy source video: %w", err)
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(target)
		return "", err
	}
	return filepath.Join("media", "source"+ext), nil
}

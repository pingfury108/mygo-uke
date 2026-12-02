//go:build ios

// Package media reads media with AVFoundation on iOS.
package media

import (
	"context"
	"os"
	"path/filepath"

	"mygo-uke/internal/avf"
)

// Duration returns a media file's duration in seconds.
func Duration(ctx context.Context, path string) (float64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	return avf.Duration(path)
}

// ExtractPCM writes 16kHz mono signed 16-bit little-endian PCM for ASR.
func ExtractPCM(ctx context.Context, source, destination string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
		return err
	}
	return avf.ExtractPCM(source, destination)
}

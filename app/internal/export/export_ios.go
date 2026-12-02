//go:build ios

package export

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"

	"github.com/egoist/mygo/ui"

	"mygo-uke/internal/avf"
	"mygo-uke/internal/media"
	"mygo-uke/internal/project"
	"mygo-uke/internal/render"
)

// Run exports p from source into output on iOS: a software rasterizer draws
// each frame, the system encoder writes H.264, and a composition muxes the
// source audio back in.
func Run(
	ctx context.Context,
	p *project.Project,
	source, output string,
	orientation int,
	quality Quality,
	progress func(float64),
) error {
	if p == nil {
		return errors.New("export: project is nil")
	}
	if source == "" {
		return errors.New("export: source video is empty")
	}
	if _, err := os.Stat(source); err != nil {
		return fmt.Errorf("export source: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(output), 0o700); err != nil {
		return err
	}
	width, height, videoWidth, videoHeight := layout(orientation)
	seconds := p.Duration
	if value, err := media.Duration(ctx, source); err == nil && value > 0 {
		seconds = value
	}
	frames := int(math.Round(seconds * fps))
	if frames <= 0 {
		return errors.New("export: source video has no frames")
	}

	reader, err := avf.OpenReader(source, videoWidth, videoHeight, fps)
	if err != nil {
		return fmt.Errorf("export reader: %w", err)
	}
	defer reader.Close()

	tmpVideo := output + ".render.mp4"
	_ = os.Remove(tmpVideo)
	writer, err := avf.NewWriter(tmpVideo, width, height, fps, Profile(quality).Bitrate)
	if err != nil {
		return fmt.Errorf("export writer: %w", err)
	}
	finished := false
	defer func() {
		if !finished {
			writer.Abort()
			_ = os.Remove(tmpVideo)
		}
	}()

	renderer := render.NewSoftware(width, height)
	frameBuf := make([]byte, videoWidth*videoHeight*4)
	current := make([]byte, len(frameBuf))
	background := &image.RGBA{
		Pix:    frameBuf,
		Stride: videoWidth * 4,
		Rect:   image.Rect(0, 0, videoWidth, videoHeight),
	}
	bitmap := ui.NewBitmap(background)

	haveFrame := false
	for i := 0; i < frames; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		_, ok, err := reader.Next(frameBuf)
		if err != nil {
			return fmt.Errorf("export reader: %w", err)
		}
		if ok {
			copy(current, frameBuf)
			haveFrame = true
		}
		if haveFrame {
			copy(frameBuf, current)
		} else {
			clear(frameBuf)
		}
		bitmap.Update(background)
		frame := renderer.Frame(render.Spec{
			Width:       width,
			Height:      height,
			VideoWidth:  videoWidth,
			VideoHeight: videoHeight,
			Background:  bitmap,
			Project:     p,
			Time:        float64(i) / fps,
			Orientation: orientation,
		})
		if err := writer.Append(frame.Pix, i); err != nil {
			return fmt.Errorf("export encode: %w", err)
		}
		report(progress, 0.9*float64(i+1)/float64(frames))
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("export encode: %w", err)
	}
	finished = true
	defer os.Remove(tmpVideo)
	report(progress, 0.92)

	if err := avf.Mux(tmpVideo, source, output, Profile(quality).AudioBitrate); err != nil {
		return fmt.Errorf("export mux: %w", err)
	}
	report(progress, 1)
	return nil
}

func report(progress func(float64), value float64) {
	if progress != nil {
		progress(value)
	}
}

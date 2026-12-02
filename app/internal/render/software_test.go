package render

import (
	"bytes"
	"testing"

	"mygo-uke/internal/project"
)

func TestSoftwareRendersFrames(t *testing.T) {
	p := project.New("软件渲染")
	p.Duration = 4
	p.Lines = []project.Line{{Start: 0, End: 4, Text: "第一句"}}
	renderer := NewSoftware(270, 480)

	first := renderer.Frame(Spec{
		Width: 270, Height: 480, VideoWidth: 270, VideoHeight: 480,
		Project: p, Time: 0,
	})
	if first == nil || first.Bounds().Dx() != 270 || first.Bounds().Dy() != 480 {
		t.Fatalf("frame bounds = %v", first.Bounds())
	}
	firstPixels := append([]byte(nil), first.Pix...)
	second := renderer.Frame(Spec{
		Width: 270, Height: 480, VideoWidth: 270, VideoHeight: 480,
		Project: p, Time: 2,
	})
	if bytes.Equal(firstPixels, second.Pix) {
		t.Fatal("frames at different times are identical")
	}
}

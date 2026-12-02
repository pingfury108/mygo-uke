package render

import (
	"image"

	"github.com/egoist/mygo/ui"
)

// Software rasterizes frames without a GPU. iOS uses it for export: the
// system encoder is fast, but there is no ffmpeg process to feed.
type Software struct {
	spec   Spec
	tester *ui.Tester
}

// NewSoftware builds a reusable software renderer at width×height.
func NewSoftware(width, height int) *Software {
	renderer := &Software{}
	renderer.tester = ui.NewTester(func(c *ui.Context) {
		spec := renderer.spec
		ui.Box(c).Size(float32(spec.Width), float32(spec.Height)).
			Background(ui.Hex(canvas)).Children(func() {
			Backdrop(c, spec)
			Overlay(c, spec)
		})
	}, width, height)
	return renderer
}

// Frame draws one frame. The returned pixels stay valid until the next call.
func (s *Software) Frame(spec Spec) *image.RGBA {
	s.spec = normalized(spec)
	s.tester.Frame()
	return s.tester.Image()
}

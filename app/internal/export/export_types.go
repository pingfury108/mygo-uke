package export

import (
	"strings"

	"mygo-uke/internal/render"
)

const fps = 30

// Quality is the export bitrate profile.
type Quality int

const (
	QualitySmall Quality = iota
	QualityStandard
	QualityOriginal
)

type qualityProfile struct {
	Name         string
	Bitrate      int
	AudioBitrate int
}

var qualityProfiles = [...]qualityProfile{
	{Name: "小体积", Bitrate: 4_000_000, AudioBitrate: 96_000},
	{Name: "标准", Bitrate: 9_000_000, AudioBitrate: 160_000},
	{Name: "原画质", Bitrate: 12_441_600, AudioBitrate: 192_000},
}

// Profile returns the bitrate profile for q, defaulting to the original.
func Profile(q Quality) qualityProfile {
	if q < QualitySmall || q > QualityOriginal {
		q = QualityOriginal
	}
	return qualityProfiles[q]
}

// ParseQuality reads a CLI quality name.
func ParseQuality(value string) Quality {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "small", "low":
		return QualitySmall
	case "standard", "mid":
		return QualityStandard
	default:
		return QualityOriginal
	}
}

func layout(orientation int) (width, height, videoWidth, videoHeight int) {
	if orientation == 1 {
		return 1920, 1080, render.HorizontalVideoWidth(1080), 1080
	}
	return 1080, 1920, 1080, 1920
}

package project

import (
	"path/filepath"
	"testing"
)

func TestResolveSourceRelativeToProject(t *testing.T) {
	projectPath := filepath.Join("/tmp", "library", "song-1", "project.json")
	got := ResolveSource(projectPath, filepath.Join("media", "source.mp4"))
	want := filepath.Join("/tmp", "library", "song-1", "media", "source.mp4")
	if got != want {
		t.Errorf("ResolveSource = %q, want %q", got, want)
	}
}

func TestResolveSourceKeepsAbsolutePath(t *testing.T) {
	absolute := filepath.Join("/tmp", "videos", "take.mov")
	if got := ResolveSource("/tmp/library/song/project.json", absolute); got != absolute {
		t.Errorf("ResolveSource = %q, want %q", got, absolute)
	}
}

func TestResolveSourceWithoutProject(t *testing.T) {
	if got := ResolveSource("", "source.mp4"); got != "source.mp4" {
		t.Errorf("ResolveSource = %q", got)
	}
}

package utils

import (
	"testing"

	"github.com/godl/godl/internal/model"
)

func TestRenderTemplate(t *testing.T) {
	info := &model.VideoInfo{
		ID:            "abc123",
		Title:         "Привет/Мир: тест",
		Uploader:      "Go Channel",
		UploadDate:    "20261224",
		Playlist:      "My List",
		PlaylistIndex: 3,
	}
	f := &model.Format{ID: "248", Ext: "webm", Height: 1080, Width: 1920, HasVideo: true}

	got := RenderTemplate("", info, f, "")
	if got != "Привет_Мир_ тест [abc123].webm" {
		t.Errorf("default template = %q", got)
	}

	got2 := RenderTemplate("%(playlist)s/%(playlist_index)02d - %(uploader)s - %(title)s.%(ext)s", info, f, "mp4")
	if got2 != "My List/03 - Go Channel - Привет_Мир_ тест.mp4" {
		t.Errorf("playlist template = %q", got2)
	}

	got3 := RenderTemplate("%(uploader_id|unknown)s_%(id)s.%(ext)s", info, f, "")
	if got3 != "unknown_abc123.webm" {
		t.Errorf("fallback template = %q", got3)
	}
}

package postprocess

import (
	"reflect"
	"testing"

	"github.com/godl/godl/internal/model"
)

func TestMergeArgs(t *testing.T) {
	got := MergeArgs("v.mp4", "a.m4a", "out.mp4")
	want := []string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", "v.mp4", "-i", "a.m4a",
		"-c", "copy",
		"-map", "0:v:0", "-map", "1:a:0",
		"-movflags", "+faststart",
		"out.mp4",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MergeArgs =\n%v\nwant:\n%v", got, want)
	}
}

func TestExtractAudioArgs(t *testing.T) {
	got := ExtractAudioArgs("in.webm", "out.mp3", "mp3", "0")
	want := []string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", "in.webm", "-vn",
		"-c:a", "libmp3lame", "-q:a", "0",
		"out.mp3",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ExtractAudioArgs = %v", got)
	}
}

func TestMetadataArgs(t *testing.T) {
	info := &model.VideoInfo{
		Title:      "Demo",
		Uploader:   "Author",
		UploadDate: "20261224",
		URL:        "https://example.com/v",
	}
	got := MetadataArgs("in.mp4", "tmp.mp4", info)
	if got[len(got)-1] != "tmp.mp4" {
		t.Fatalf("expected output last, got %v", got)
	}
}

package selector

import (
	"testing"

	"github.com/godl/godl/internal/model"
)

func TestSortFormatsResTargetAndCodec(t *testing.T) {
	formats := []model.Format{
		{ID: "2160-av1", Ext: "mp4", Height: 2160, FPS: 60, VCodec: "av01.0.12M.08", Filesize: 400_000_000, HasVideo: true},
		{ID: "1080-vp9", Ext: "webm", Height: 1080, FPS: 60, VCodec: "vp9", Filesize: 150_000_000, HasVideo: true},
		{ID: "1080-h264", Ext: "mp4", Height: 1080, FPS: 30, VCodec: "avc1.640028", Filesize: 120_000_000, HasVideo: true},
		{ID: "720-h264", Ext: "mp4", Height: 720, FPS: 30, VCodec: "avc1.4d401f", Filesize: 60_000_000, HasVideo: true},
	}

	sorted := SortFormats(formats, "res:1080,codec:h264")
	if sorted[0].ID != "1080-h264" {
		t.Fatalf("expected 1080-h264 first for res:1080,codec:h264, got %s", sorted[0].ID)
	}
	if sorted[1].ID != "1080-vp9" {
		t.Fatalf("expected 1080-vp9 second, got %s", sorted[1].ID)
	}
}

func TestSortFormatsAscendingSize(t *testing.T) {
	formats := []model.Format{
		{ID: "big", Ext: "mp4", Height: 1080, Filesize: 200_000_000, HasVideo: true},
		{ID: "small", Ext: "mp4", Height: 720, Filesize: 20_000_000, HasVideo: true},
		{ID: "mid", Ext: "mp4", Height: 1080, Filesize: 90_000_000, HasVideo: true},
	}

	sorted := SortFormats(formats, "+size")
	if sorted[0].ID != "small" || sorted[1].ID != "mid" || sorted[2].ID != "big" {
		t.Fatalf("unexpected +size order: %s, %s, %s", sorted[0].ID, sorted[1].ID, sorted[2].ID)
	}
}

func TestPickSortedRespectsFormatSort(t *testing.T) {
	info := &model.VideoInfo{
		ID: "test",
		Formats: []model.Format{
			{ID: "137", Ext: "mp4", Height: 1080, VCodec: "avc1.640028", HasVideo: true, Quality: 100},
			{ID: "248", Ext: "webm", Height: 1080, VCodec: "vp9", HasVideo: true, Quality: 200},
			{ID: "140", Ext: "m4a", ACodec: "mp4a.40.2", HasAudio: true, ABR: 128, Quality: 50},
		},
	}
	sel, err := PickSorted(info, "bv+ba", "ext:mp4:m4a")
	if err != nil {
		t.Fatalf("PickSorted failed: %v", err)
	}
	if sel.Video == nil || sel.Video.ID != "137" {
		t.Fatalf("expected mp4 video 137 via -S ext:mp4:m4a, got %+v", sel.Video)
	}
}

package youtube

import (
	"testing"

	"github.com/godl/godl/internal/model"
)

func TestPickFormatCompat(t *testing.T) {
	info := &model.VideoInfo{
		Formats: []model.Format{
			{ID: "18", Ext: "mp4", Height: 360, HasVideo: true, HasAudio: true, Quality: 10515},
			{ID: "248", Ext: "webm", Height: 1080, HasVideo: true, IsAdaptive: true, Quality: 11083},
			{ID: "251", Ext: "webm", HasAudio: true, IsAdaptive: true, Quality: -890},
		},
	}
	sel, err := PickFormat(info, "bv+ba")
	if err != nil {
		t.Fatal(err)
	}
	if sel.Video == nil || sel.Video.ID != "248" || sel.Audio == nil || sel.Audio.ID != "251" {
		t.Fatalf("unexpected selection: %+v", sel)
	}
}

package selector

import (
	"testing"

	"github.com/godl/godl/internal/model"
)

func sampleInfo() *model.VideoInfo {
	return &model.VideoInfo{
		ID: "test123",
		Formats: []model.Format{
			{ID: "18", Ext: "mp4", Height: 360, VCodec: "avc1.42001E", ACodec: "aac", HasVideo: true, HasAudio: true, Quality: 10515, Filesize: 12 * 1024 * 1024},
			{ID: "137", Ext: "mp4", Height: 1080, VCodec: "avc1.640028", ACodec: "none", HasVideo: true, IsAdaptive: true, Quality: 11085, Filesize: 90 * 1024 * 1024},
			{ID: "247", Ext: "webm", Height: 720, VCodec: "vp9", ACodec: "none", HasVideo: true, IsAdaptive: true, Quality: 10723, Filesize: 40 * 1024 * 1024},
			{ID: "140", Ext: "m4a", VCodec: "none", ACodec: "aac", HasAudio: true, IsAdaptive: true, TBR: 128, Quality: -895},
			{ID: "251", Ext: "webm", VCodec: "none", ACodec: "opus", HasAudio: true, IsAdaptive: true, TBR: 160, Quality: -890},
		},
	}
}

func TestPickMergeAndFilters(t *testing.T) {
	info := sampleInfo()

	sel, err := Pick(info, "bv[height<=720]+ba[ext=m4a]/b")
	if err != nil {
		t.Fatal(err)
	}
	if sel.Video == nil || sel.Video.ID != "247" {
		t.Fatalf("want video 247, got %+v", sel.Video)
	}
	if sel.Audio == nil || sel.Audio.ID != "140" {
		t.Fatalf("want audio 140, got %+v", sel.Audio)
	}
	if !sel.NeedsMerge() {
		t.Error("expected NeedsMerge() == true")
	}

	sel2, err := Pick(info, "bv[vcodec^=avc][filesize<50M]/18")
	if err != nil {
		t.Fatal(err)
	}
	if sel2.Video == nil || sel2.Video.ID != "18" {
		t.Fatalf("want fallback 18, got %+v", sel2.Video)
	}

	sel3, err := Pick(info, "ba")
	if err != nil {
		t.Fatal(err)
	}
	if sel3.Audio == nil || sel3.Audio.ID != "251" {
		t.Fatalf("want bestaudio 251, got %+v", sel3.Audio)
	}
}

func TestPickNotFound(t *testing.T) {
	if _, err := Pick(sampleInfo(), "bv[height>=4320]"); err == nil {
		t.Fatal("ожидалась ошибка при отсутствии 8K-формата")
	}
}

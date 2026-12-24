package youtube

import (
	"testing"

	"github.com/godl/godl/internal/model"
)

func testFormats() []model.Format {
	return []model.Format{
		{ID: "18", Ext: "mp4", HasVideo: true, HasAudio: true, Height: 360, VCodec: "h264", ACodec: "aac", Quality: 1355},
		{ID: "137", Ext: "mp4", HasVideo: true, HasAudio: false, Height: 1080, VCodec: "h264", ACodec: "none", Quality: 1080, IsAdaptive: true},
		{ID: "248", Ext: "webm", HasVideo: true, HasAudio: false, Height: 1080, VCodec: "vp9", ACodec: "none", Quality: 1078, IsAdaptive: true},
		{ID: "140", Ext: "m4a", HasVideo: false, HasAudio: true, ACodec: "aac", Quality: 100, IsAdaptive: true},
		{ID: "251", Ext: "webm", HasVideo: false, HasAudio: true, ACodec: "opus", Quality: 98, IsAdaptive: true},
	}
}

func infoWith(fs ...model.Format) *model.VideoInfo {
	return &model.VideoInfo{ID: "abc", Formats: fs}
}

func TestPickBest(t *testing.T) {
	sel, err := PickFormat(infoWith(testFormats()...), "best")
	if err != nil {
		t.Fatal(err)
	}
	if sel.Video == nil || sel.Video.ID != "18" {
		t.Fatalf("expected itag 18 (прогрессивный best), got %+v", sel.Video)
	}
}

func TestPickBVBA(t *testing.T) {
	sel, err := PickFormat(infoWith(testFormats()...), "bv+ba/b")
	if err != nil {
		t.Fatal(err)
	}
	if sel.Video == nil || sel.Audio == nil {
		t.Fatalf("expected video+audio pair, got %+v", sel)
	}
	if sel.Video.ID != "137" {
		t.Errorf("video: want 137, got %s", sel.Video.ID)
	}
	if sel.Audio.ID != "140" {
		t.Errorf("audio: want 140, got %s", sel.Audio.ID)
	}
}

func TestPickHeightFilter(t *testing.T) {
	sel, err := PickFormat(infoWith(testFormats()...), "bv[height<=360]+ba")
	if err != nil {
		t.Fatal(err)
	}
	if sel.Video.ID != "18" {
		t.Errorf("want 18 (360p единственный <=360 с видео), got %s", sel.Video.ID)
	}
}

func TestPickExtFilterGlob(t *testing.T) {
	sel, err := PickFormat(infoWith(testFormats()...), "bv[ext=webm]")
	if err != nil {
		t.Fatal(err)
	}
	if sel.Video.ID != "248" {
		t.Errorf("want 248, got %s", sel.Video.ID)
	}
	sel, err = PickFormat(infoWith(testFormats()...), "ba[acodec!=none][ext=m4a]")
	if err != nil {
		t.Fatal(err)
	}
	if sel.Audio.ID != "140" {
		t.Errorf("want 140, got %s", sel.Audio.ID)
	}
}

func TestPickByIDAndWorst(t *testing.T) {
	info := infoWith(testFormats()...)
	sel, err := PickFormat(info, "251")
	if err != nil || sel.Audio.ID != "251" {
		t.Fatalf("by id: %v %+v", err, sel)
	}
	sel, err = PickFormat(info, "worst")
	if err != nil {
		t.Fatal(err)
	}
	if sel.Video.ID != "251" && sel.Audio.ID != "251" {
		t.Errorf("worst should be lowest quality (251 q=98), got %+v", sel)
	}
}

func TestSelectorErrors(t *testing.T) {
	if _, err := PickFormat(infoWith(testFormats()...), "nonexistent-selector!!"); err == nil {
		t.Error("expected error for garbage selector")
	}
	if _, err := PickFormat(&model.VideoInfo{}, "best"); err == nil {
		t.Error("expected error for empty formats")
	}
}

func TestParsePlayerResponseFixture(t *testing.T) {
	fixture := `{
      "playabilityStatus": {"status": "OK"},
      "videoDetails": {"videoId": "dQw4w9WgXcQ", "title": "Test Video", "lengthSeconds": "212", "author": "Chan", "viewCount": "1000"},
      "streamingData": {
        "formats": [{"itag": 18, "url": "https://x/f18", "mimeType": "video/mp4; codecs=\\"avc1.42001E, mp4a.40.2\\"", "width": 640, "height": 360, "contentLength": "12345"}],
        "adaptiveFormats": [
          {"itag": 137, "url": "https://x/f137", "mimeType": "video/mp4; codecs=\\"avc1.640028\\"", "height": 1080, "hasVideo": true, "hasAudio": false},
          {"itag": 140, "url": "https://x/f140", "mimeType": "audio/mp4; codecs=\\"mp4a.40.2\\"", "hasVideo": false, "hasAudio": true}
        ]
      }
    }`
	info, err := ParsePlayerResponse([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	if info.ID != "dQw4w9WgXcQ" || info.Title != "Test Video" || info.Duration != 212 {
		t.Errorf("meta mismatch: %+v", info)
	}
	if len(info.Formats) != 3 {
		t.Fatalf("want 3 formats, got %d", len(info.Formats))
	}
	if !NeedsDecipher(&model.VideoInfo{Formats: []model.Format{{URL: "https://x?s=abc"}}}) {
		t.Error("NeedsDecipher should detect s= param")
	}
	if NeedsDecipher(info) {
		t.Error("fixture URLs are clean")
	}
}

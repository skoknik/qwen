package slideslive

import (
	"net/url"
	"testing"
)

func TestSlidesLiveParsePlayerJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://slideslive.com/39012345/transformers-at-scale")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL slideslive.com/<id>/...")
	}
	raw := []byte(`{"title":"Transformers at Scale","speakers":[{"name":"Dr. Lee"}],"video_service_name":"yoda","video_service_id":"vid39012345"}`)
	info, err := ParsePlayerJSON(raw, "39012345", u.String())
	if err != nil {
		t.Fatalf("ParsePlayerJSON: %v", err)
	}
	if info.Title != "Transformers at Scale" || info.Uploader != "Dr. Lee" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

package floatplane

import (
	"net/url"
	"testing"
)

func TestFloatplaneAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.floatplane.com/post/abc123XYZ")
	if !e.Accept(u) {
		t.Fatal("expected floatplane post URL to be accepted")
	}
	postJSON := []byte(`{"id":"abc123XYZ","title":"WAN Show","text":"Tech news","creator":{"title":"LinusTechTips"},"thumbnail":{"path":"https://pbs.floatplane.com/thumb.jpg"},"videoAttachments":[{"id":"vid999","duration":5400}]}`)
	info, vid, err := ParsePostJSON(postJSON, "abc123XYZ", u.String())
	if err != nil {
		t.Fatalf("ParsePostJSON error: %v", err)
	}
	if vid != "vid999" || info.Uploader != "LinusTechTips" {
		t.Fatalf("unexpected post parse: vid=%s info=%+v", vid, info)
	}
	delJSON := []byte(`{"cdn":"https://edge01.floatplane.com","resource":{"uri":"/Videos/vid999/1080.mp4/chunk.m3u8","data":{"qualityLevels":[{"name":"1080","width":1920,"height":1080,"label":"1080p"}]}}}`)
	if err := AppendDeliveryFormats(info, delJSON); err != nil {
		t.Fatalf("AppendDeliveryFormats error: %v", err)
	}
	if len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("unexpected formats: %+v", info.Formats)
	}
}

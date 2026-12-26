package nowness

import (
	"net/url"
	"testing"
)

func TestNownessAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.nowness.com/story/architectural-minimalism")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"nw-77","title":"Architectural Minimalism","description":"Short film","duration":365,"posterImage":"https://cdn.nowness.com/p.jpg","media":[{"streamUrl":"https://cdn.nowness.com/77.m3u8","height":1080}]}`)
	info, err := ParsePostJSON(raw, "architectural-minimalism", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "nw-77" || info.Duration != 365 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

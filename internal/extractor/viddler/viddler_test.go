package viddler

import (
	"net/url"
	"testing"
)

func TestViddlerAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.viddler.com/v/a1b2c3d4")
	if !e.Accept(u) {
		t.Fatal("expected Viddler URL to be accepted")
	}
	raw := []byte(`{"video":{"id":"a1b2c3d4","title":"Viddler Demo","author":"demo_user","length":180,"files":[{"profile_id":"hd","url":"https://cdn.viddler.com/a1b2c3d4.mp4","ext":"mp4","width":1280,"height":720}]}}`)
	info, err := ParseVideoJSON(raw, "a1b2c3d4", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Viddler Demo" || info.Formats[0].Height != 720 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

package gaia

import (
	"net/url"
	"testing"
)

func TestGaiaAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.gaia.com/video/mindfulness-daily-practice")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Mindfulness Daily Practice","description":"Guided session","duration":1200,"heroImage":"https://cdn.gaia.com/h.jpg","mediaUrls":{"bcHLS":"https://cdn.gaia.com/mindfulness.m3u8"}}`
	info, err := ParseVideoJSON(raw, "mindfulness-daily-practice", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Mindfulness Daily Practice" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

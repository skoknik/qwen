package tvanouvelles

import (
	"net/url"
	"testing"
)

func TestTVANouvellesAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.tvanouvelles.ca/videos/6312345678001")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"6312345678001","title":"Bulletin 18h","duration":195,"poster":"https://img.tvanouvelles.ca/p.jpg","streamUrl":"https://cdn.tvanouvelles.ca/6312345678001.m3u8"}`)
	info, err := ParseVideoJSON(raw, "6312345678001", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Bulletin 18h" || info.Duration != 195 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

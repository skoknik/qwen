package epicon

import (
	"net/url"
	"testing"
)

func TestEpiconAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.epicon.in/documentaries/regiment-diaries")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Regiment Diaries","description":"Documentary series","duration":2700,"thumbnail":"https://cdn.epicon.in/t.jpg","stream_url":"https://cdn.epicon.in/regiment.m3u8"}`
	info, err := ParseContentJSON(raw, "regiment-diaries", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Regiment Diaries" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

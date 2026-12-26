package dangalplay

import (
	"net/url"
	"testing"
)

func TestDangalPlayAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.dangalplay.com/episodes/ep-101-drama")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"data":{"title":"Episode 101","description":"Daily show","duration":1320,"poster":"https://cdn.dangalplay.com/p.jpg","playback_url":"https://cdn.dangalplay.com/101.m3u8"}}`
	info, err := ParseItemJSON(raw, "ep-101-drama", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Episode 101" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

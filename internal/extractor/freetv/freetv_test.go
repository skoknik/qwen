package freetv

import (
	"net/url"
	"testing"
)

func TestFreeTVAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://web.freetv.tv/watch/ep-778899")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Evening Show","description":"VOD episode","duration":2500,"thumbnail":"https://cdn.freetv.tv/t.jpg","streamUrl":"https://cdn.freetv.tv/778899.m3u8"}`
	info, err := ParseItemJSON(raw, "ep-778899", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Evening Show" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

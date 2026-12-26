package ettutv

import (
	"net/url"
	"testing"
)

func TestETTUTVAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.ettu.tv/en-int/playerpage/1402331")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"European Table Tennis Final","description":"Table 1","duration":2400,"thumbnail":"https://cdn.ettu.tv/t.jpg","hls_url":"https://cdn.ettu.tv/1402331.m3u8"}`
	info, err := ParseStreamJSON(raw, "1402331", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "European Table Tennis Final" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

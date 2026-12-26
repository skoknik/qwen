package magentamusik

import (
	"net/url"
	"testing"
)

func TestMagentaMusikAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.magentamusik.de/wacken-2024-vod")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"content":{"title":"Wacken Open Air 2024","description":"Live concert","duration":4800,"image":"https://cdn.magentamusik.de/p.jpg","hlsUrl":"https://cdn.magentamusik.de/wacken2024.m3u8"}}`
	info, err := ParsePlayerJSON(raw, "wacken-2024-vod", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Wacken Open Air 2024" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

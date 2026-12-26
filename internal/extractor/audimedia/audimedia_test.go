package audimedia

import (
	"net/url"
	"testing"
)

func TestAudiMediaAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.audimedia.tv/en/vid/audi-e-tron-gt-premiere")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Audi e-tron GT World Premiere","description":"Press video","duration":320,"thumbnail":"https://cdn.audimedia.tv/t.jpg","streams":[{"url":"https://cdn.audimedia.tv/etron_1080.mp4","quality":"1080p"}]}`
	info, err := ParseVideoJSON(raw, "audi-e-tron-gt-premiere", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Audi e-tron GT World Premiere" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

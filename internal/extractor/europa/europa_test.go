package europa

import (
	"net/url"
	"testing"
)

func TestEuropaAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://audiovisual.ec.europa.eu/en/video/I-248011")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Press Briefing Brussels","summary":"Daily EC briefing","duration":900,"thumbnail":"https://ec.europa.eu/t.jpg","streams":[{"url":"https://ec.europa.eu/I-248011_en.mp4","lang":"en"}]}`
	info, err := ParseMediaJSON(raw, "I-248011", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Press Briefing Brussels" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

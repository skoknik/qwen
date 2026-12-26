package lecture2go

import (
	"net/url"
	"testing"
)

func TestLecture2GoAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://lecture2go.uni-hamburg.de/l2go/-/get/v/17473")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<em class="title">Algorithmen und Datenstrukturen</em><script>var src = "https://fms.rrz.uni-hamburg.de/17473.mp4";</script>`
	info, err := ParsePageHTML(html, "17473", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Algorithmen und Datenstrukturen" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

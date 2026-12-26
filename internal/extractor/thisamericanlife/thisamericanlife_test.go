package thisamericanlife

import (
	"net/url"
	"testing"
)

func TestThisAmericanLifeAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.thisamericanlife.org/487/harper-high-school-part-one")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для This American Life")
	}
	html := []byte(`<meta property="og:title" content="487: Harper High School, Part One"><meta property="og:description" content="Documentary episode">`)
	info, err := ParseEpisodeHTML(html, "487", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "487: Harper High School, Part One" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

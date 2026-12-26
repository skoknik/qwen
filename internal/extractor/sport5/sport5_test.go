package sport5

import (
	"net/url"
	"testing"
)

func TestSport5AcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.sport5.co.il/articles.aspx?FolderID=3075&docID=455012")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"League Highlights","description":"Match summary","duration":310,"poster":"https://cdn.sport5.co.il/p.jpg","hlsUrl":"https://cdn.sport5.co.il/455012.m3u8"}`
	info, err := ParseVideoJSON(raw, "455012", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "League Highlights" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

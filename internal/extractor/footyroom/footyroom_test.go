package footyroom

import (
	"net/url"
	"testing"
)

func TestFootyRoomAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://footyroom.co/matches/79922154/highlights")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Arsenal vs Chelsea Highlights"><meta property="og:image" content="https://cdn.footyroom.co/t.jpg"><video src="https://cdn.footyroom.co/79922154.mp4"></video>`
	info, err := ParsePageHTML(html, "79922154", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Arsenal vs Chelsea Highlights" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

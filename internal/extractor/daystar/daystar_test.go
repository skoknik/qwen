package daystar

import (
	"net/url"
	"testing"
)

func TestDaystarAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://player.daystar.tv/player/A1B2C3D4")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Daystar Broadcast"><meta property="og:image" content="https://cdn.daystar.tv/thumb.jpg"><script>var src = "https://cdn.daystar.tv/A1B2C3D4/master.m3u8";</script>`
	info, err := ParsePageHTML(html, "A1B2C3D4", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Daystar Broadcast" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

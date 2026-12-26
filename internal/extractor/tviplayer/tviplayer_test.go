package tviplayer

import (
	"net/url"
	"testing"
)

func TestTVIPlayerAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://tviplayer.iol.pt/programa/jornal-nacional/53c6b3903004dc006243d0cf/video/64a1b2c3d4e5f60708090a0b")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script>var jsonData = {"title":"Jornal Nacional","description":"Notícias TVI","duration":3200,"cover":"https://cdn.iol.pt/c.jpg","videoUrl":"https://video-auth.iol.pt/live.m3u8"};</script>`
	info, err := ParsePageHTML(html, "64a1b2c3d4e5f60708090a0b", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Jornal Nacional" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

package damtomo

import (
	"net/url"
	"testing"
)

func TestDamtomoAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.clubdam.com/app/damtomo/karaokeMovie/StreamingDkm.do?karaokeMovieId=2414316")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Karaoke Session 2414316"><video src="https://cdn.clubdam.com/2414316/index.m3u8"></video>`
	info, err := ParsePageHTML(html, "2414316", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Karaoke Session 2414316" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

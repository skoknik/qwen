package vidlii

import (
	"net/url"
	"testing"
)

func TestVidLiiAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.vidlii.com/watch?v=AbCdEfGh123")
	if !e.Accept(u) {
		t.Fatal("expected vidlii watch URL to be accepted")
	}
	html := `<meta property="og:title" content="Retro Vlog"><script>vlPlayer({src: "https://cdn.vidlii.com/usfi/v/AbCdEfGh123.mp4", hd: "https://cdn.vidlii.com/usfi/v/AbCdEfGh123_hd.mp4"});</script>`
	info, err := ParseWatchHTML(html, "AbCdEfGh123", u.String())
	if err != nil {
		t.Fatalf("ParseWatchHTML error: %v", err)
	}
	if info.Title != "Retro Vlog" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

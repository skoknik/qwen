package digiteka

import (
	"net/url"
	"testing"
)

func TestDigitekaAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.ultimedia.com/deliver/generic/iframe/mdtk/01637594/src/xf085r")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script>var ytconfig = {"title":"Actualité France","duration":180,"poster":"https://img.ultimedia.com/p.jpg","mp4":"https://cdn.ultimedia.com/xf085r.mp4"};</script>`
	info, err := ParseIframeHTML(html, "xf085r", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Actualité France" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

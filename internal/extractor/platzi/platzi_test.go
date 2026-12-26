package platzi

import (
	"net/url"
	"testing"
)

func TestPlatziAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://platzi.com/clases/2232-golang/35987-introduccion-go/")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script>window.initialProps = {"material":{"id":"35987","title":"Introduccion a Go","duration":640,"poster":"https://static.platzi.com/p.jpg","hls":"https://mdstrm.com/35987.m3u8"}};</script>`
	info, err := ParsePageHTML(html, "35987", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Introduccion a Go" || info.Duration != 640 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

package atscaleconf

import (
	"net/url"
	"testing"
)

func TestAtScaleConfAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://atscaleconference.com/videos/distributed-tracing-at-scale/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для @Scale Conference")
	}
	html := `<meta property="og:title" content="Distributed Tracing at Scale"><meta property="og:image" content="https://atscaleconference.com/i.jpg"><video><source src="https://cdn.atscaleconference.com/tracing.mp4" type="video/mp4"></video>`
	info, err := ParsePageHTML(html, "distributed-tracing-at-scale", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Distributed Tracing at Scale" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

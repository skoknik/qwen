package bpb

import (
	"net/url"
	"testing"
)

func TestBPBAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.bpb.de/mediathek/video/543210/demokratie-erklaert/")
	if !e.Accept(u) {
		t.Fatal("expected bpb.de URL to be accepted")
	}
	html := []byte(`<meta property="og:title" content="Demokratie erklärt"><script>var src = "https://film.bpb.de/543210_high.mp4";</script>`)
	info, err := ParseHTML(html, "543210", u.String())
	if err != nil {
		t.Fatalf("ParseHTML error: %v", err)
	}
	if info.Title != "Demokratie erklärt" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

package vbox7

import (
	"net/url"
	"testing"
)

func TestVbox7AcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.vbox7.com/play:0946fff23c")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"options":{"title":"Българско видео","uploader":"demo","duration":245,"poster":"https://i.vbox7.com/p.jpg","src":"https://media.vbox7.com/s/0946fff23c.mp4"}}`
	info, err := ParseOptionsJSON(raw, "0946fff23c", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Българско видео" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

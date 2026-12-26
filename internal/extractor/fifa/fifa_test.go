package fifa

import (
	"net/url"
	"testing"
)

func TestFIFAParseVideoJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.plus.fifa.com/en/player/watch/6ab12cd34ef")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL plus.fifa.com/.../watch/<id>")
	}
	raw := []byte(`{"title":"World Cup Final Highlights","duration":540,"streamUrl":"https://cdn.plus.fifa.com/6ab12cd34ef/master.m3u8"}`)
	info, err := ParseVideoJSON(raw, "6ab12cd34ef", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON: %v", err)
	}
	if info.Title != "World Cup Final Highlights" || info.Duration != 540 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

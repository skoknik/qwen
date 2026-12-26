package tf1

import (
	"net/url"
	"testing"
)

func TestTF1ParseMediaInfo(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.tf1.fr/tf1/jt-20h/videos/le-20h-du-12-mars-14253678.html")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL tf1.fr/.../videos/...")
	}
	raw := []byte(`{"delivery":{"url":"https://cdn.tf1.fr/14253678/master.m3u8","format":"hls"},"media":{"title":"Le 20h du 12 mars","duration":2400,"program":"JT 20H"}}`)
	info, err := ParseMediaInfo(raw, "14253678", u.String())
	if err != nil {
		t.Fatalf("ParseMediaInfo: %v", err)
	}
	if info.Title != "Le 20h du 12 mars" || info.Series != "JT 20H" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

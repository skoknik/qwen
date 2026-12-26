package jeuxvideo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.jeuxvideo.com/videos/1823456/trailer.htm")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseConfigJSON(t *testing.T) {
	sample := []byte(`{"title":"Trailer Officiel","description":"Gameplay","duration":125,"image":"https://img.jv.com/1.jpg","sources":[{"file":"https://cdn.jv.com/hd.mp4","label":"1080p"}]}`)
	info, err := ParseConfigJSON(sample, "1823456", "https://www.jeuxvideo.com/videos/1823456/trailer.htm")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Trailer Officiel" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

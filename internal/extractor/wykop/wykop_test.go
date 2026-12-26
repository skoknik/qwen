package wykop

import (
	"net/url"
	"testing"
)

func TestWykopAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://wykop.pl/link/7312345/ciekawy-material")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Wykop")
	}
	payload := []byte(`{"data":{"id":7312345,"title":"Ciekawy material","author":{"username":"janek"},"media":{"embed":{"url":"https://cdn.wykop.pl/video.mp4","thumbnail":"https://cdn.wykop.pl/t.jpg"}}}}`)
	info, err := ParseItemJSON(payload, "7312345", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Ciekawy material" || info.Uploader != "janek" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

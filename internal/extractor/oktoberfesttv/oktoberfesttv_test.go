package oktoberfesttv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.oktoberfest-tv.de/de/live/hofbraeuzelt")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.oktoberfest-tv.de/de/impressum")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseLiveHTML(t *testing.T) {
	html := `<title>Hofbräuzelt Live</title><script>src="https://cdn.oktoberfest-tv.de/live/hofbraeu.m3u8"</script>`
	info, err := ParseLiveHTML(html, "hofbraeuzelt", "https://www.oktoberfest-tv.de/de/live/hofbraeuzelt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !info.IsLive || info.Title != "Hofbräuzelt Live" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseLiveHTML(`<html></html>`, "x", "https://www.oktoberfest-tv.de"); err == nil {
		t.Fatal("expected error for missing m3u8")
	}
}

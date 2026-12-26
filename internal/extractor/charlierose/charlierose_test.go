package charlierose

import (
	"net/url"
	"testing"
)

func TestCharlieRoseAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://charlierose.com/videos/28145")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Charlie Rose")
	}
	html := []byte(`<meta property="og:title" content="Charlie Rose Interview"><meta property="og:image" content="https://charlierose.com/t.jpg"><video><source src="https://cdn.charlierose.com/28145.m3u8"></video>`)
	info, err := ParsePageHTML(html, "28145", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Charlie Rose Interview" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

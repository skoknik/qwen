package cracked

import (
	"net/url"
	"testing"
)

func TestCrackedAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.cracked.com/video_19018_after-hours.html")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Cracked")
	}
	html := []byte(`<meta property="og:title" content="After Hours"><meta property="og:image" content="https://cdn.cracked.com/t.jpg"><video src="https://cdn.cracked.com/19018.mp4"></video>`)
	info, err := ParsePageHTML(html, "19018", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "After Hours" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

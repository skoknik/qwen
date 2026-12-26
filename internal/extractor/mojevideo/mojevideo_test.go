package mojevideo

import (
	"net/url"
	"testing"
)

func TestMojevideoAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.mojevideo.sk/video/3c12a/test_klip.html")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Test Klip"><meta property="og:image" content="https://fs5.mojevideo.sk/t.jpg"><script>var v="https://fs5.mojevideo.sk/videos/3c12a.mp4";</script>`
	info, err := ParsePageHTML(html, "3c12a", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Test Klip" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

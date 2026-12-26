package ctsnews

import (
	"net/url"
	"testing"
)

func TestCTSNewsAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://news.cts.com.tw/cts/general/202405/202405011234567.html")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для CTS News")
	}
	html := []byte(`<meta property="og:title" content="CTS News Report"><meta property="og:image" content="https://img.cts.com.tw/p.jpg"><script>var videoUrl = "https://cdn.cts.com.tw/2024/clip.mp4";</script>`)
	info, err := ParsePageHTML(html, "202405011234567", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "CTS News Report" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

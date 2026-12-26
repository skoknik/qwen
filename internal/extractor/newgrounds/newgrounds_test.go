package newgrounds

import (
	"net/url"
	"testing"
)

func TestNewgroundsParseHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.newgrounds.com/audio/listen/123456")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL newgrounds")
	}
	body := `<meta property="og:title" content="Chiptune Track"><script>new embedController([{"url":"https:\/\/audio.ngfiles.com\/123456_track.mp3"}]);</script>`
	info, err := ParseHTML(body, "123456", u.String())
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if info.Title != "Chiptune Track" || info.Formats[0].Ext != "mp3" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

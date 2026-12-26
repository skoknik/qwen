package imgur

import (
	"net/url"
	"testing"
)

func TestImgurParseHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://i.imgur.com/AbCdEf1.gifv")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL i.imgur.com/...gifv")
	}
	info := ParseHTML(`<meta property="og:title" content="Cute Cat"><meta property="og:video:secure_url" content="https://i.imgur.com/AbCdEf1.mp4">`, "AbCdEf1", u.String())
	if info.Title != "Cute Cat" || info.Formats[0].URL != "https://i.imgur.com/AbCdEf1.mp4" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

package rtlnl

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.rtlnieuws.nl/video/12345678-1234-1234-1234-123456789abc")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVFDJSON(t *testing.T) {
	sample := []byte(`{"meta":{"videohost":"https://cdn.rtl.nl"},"material":[{"title":"RTL Nieuws","synopsis":"Avondjournaal","duration":1200,"videopath":"/hls/master.m3u8"}]}`)
	info, err := ParseVFDJSON(sample, "12345678-1234-1234-1234-123456789abc", "https://www.rtlnieuws.nl/video/12345678-1234-1234-1234-123456789abc")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "RTL Nieuws" || info.Formats[0].URL != "https://cdn.rtl.nl/hls/master.m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

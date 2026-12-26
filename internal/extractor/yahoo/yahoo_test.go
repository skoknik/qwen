package yahoo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://finance.yahoo.com/video/market-close-123456.html")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseStreamJSON(t *testing.T) {
	sample := []byte(`{"query":{"results":{"mediaObj":[{"meta":{"id":"y-123","title":"Market Close","description":"Daily wrap","duration":240},"streaming_url":"https://s.yimg.com/master.m3u8","streams":[{"host":"https://s.yimg.com","path":"/720.mp4","height":720}]}]}}}`)
	info, err := ParseStreamJSON(sample, "market-close-123456", "https://finance.yahoo.com/video/market-close-123456.html")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Market Close" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

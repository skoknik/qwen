package aparat

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.aparat.com/v/aBc123")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoJSON(t *testing.T) {
	sample := []byte(`{"data":{"attributes":{"title":"Tutorial Video","description":"Guide","duration":320,"sender_name":"TechCh","file_link_hls":"https://cdn.aparat.com/master.m3u8","file_link_all":[{"profile":"720p","urls":["https://cdn.aparat.com/720.mp4"]}]}}}`)
	info, err := ParseVideoJSON(sample, "aBc123", "https://www.aparat.com/v/aBc123")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Tutorial Video" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

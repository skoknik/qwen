package redbulltv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.redbull.com/int-en/episode/AP-1V2ABC345")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseProductJSON(t *testing.T) {
	sample := []byte(`{"id":"AP-1V2ABC345","title":"Rampage Finals","long_description":"MTB finals","duration":3600000,"image_url":"https://img.redbull.com/t.jpg","video_url":"https://dms.redbull.tv/v5/master.m3u8"}`)
	info, err := ParseProductJSON(sample, "AP-1V2ABC345", "https://www.redbull.com/int-en/episode/AP-1V2ABC345")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Rampage Finals" || info.Duration != 3600 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

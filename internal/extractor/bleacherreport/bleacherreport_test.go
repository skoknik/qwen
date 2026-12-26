package bleacherreport

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://bleacherreport.com/videos/a1b2c3d4-1234-5678")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoJSON(t *testing.T) {
	sample := []byte(`{"title":"Gridiron Heights","description":"Animated recap","duration":195,"hlsUrl":"https://cdn.bleacherreport.com/master.m3u8","mp4Url":"https://cdn.bleacherreport.com/720.mp4"}`)
	info, err := ParseVideoJSON(sample, "a1b2c3d4-1234-5678", "https://bleacherreport.com/videos/a1b2c3d4-1234-5678")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Gridiron Heights" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

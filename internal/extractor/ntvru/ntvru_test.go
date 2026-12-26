package ntvru

import (
	"net/url"
	"testing"
)

func TestNTVRuParseXML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.ntv.ru/video/2200001/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL ntv.ru/video/...")
	}
	raw := []byte(`<root><data><title>Сегодня</title><video><id>2200001</id><totaltime>600</totaltime><media_host>media2.ntv.ru</media_host><hi_file>vod/2200001_hi.mp4</hi_file><hls>https://cdn.ntv.ru/2200001.m3u8</hls></video></data></root>`)
	info, err := ParseVideoXML(raw, "2200001", u.String())
	if err != nil {
		t.Fatalf("ParseVideoXML: %v", err)
	}
	if info.Title != "Сегодня" || len(info.Formats) != 2 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

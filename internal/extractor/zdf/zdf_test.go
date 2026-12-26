package zdf

import (
	"net/url"
	"testing"
)

func TestZDFParsePTMD(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.zdf.de/nachrichten/heute-journal/sendung-100.html")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL zdf.de/...html")
	}
	raw := []byte(`{"basename":"heute-100","title":"heute journal","priorityList":[{"formitaeten":[{"type":"h264_aac_ts_http_m3u8_http","qualities":[{"quality":"hd","audio":{"tracks":[{"uri":"https://cdn.zdf.de/heute.m3u8","language":"deu"}]}}]}]}]}`)
	info, err := ParsePTMD(raw, u.String())
	if err != nil {
		t.Fatalf("ParsePTMD: %v", err)
	}
	if info.ID != "heute-100" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

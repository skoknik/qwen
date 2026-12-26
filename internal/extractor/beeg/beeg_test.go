package beeg

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://beeg.com/1234567890")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseFactJSON(t *testing.T) {
	sample := []byte(`{"file":{"id":1234567890,"data":[{"cd_value":"Sample Clip"}],"stuff":{"sf_duration":300},"hls_resources":{"fl_cdn_multi":"media=hls/multi=256x144:144p,1280x720:720p/1234567890.m3u8"}}}`)
	info, err := ParseFactJSON(sample, "1234567890", "https://beeg.com/1234567890")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.AgeLimit != 18 || info.Title != "Sample Clip" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

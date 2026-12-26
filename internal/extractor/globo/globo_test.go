package globo

import (
	"net/url"
	"testing"
)

func TestGloboParseSessionJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://globoplay.globo.com/v/12345678/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL globoplay.globo.com/v/12345678/")
	}
	raw := []byte(`{"resource":{"title":"Jornal Nacional","duration":2940000,"url":"https://vod-hls.globo.com/12345678/master.m3u8"}}`)
	info, err := ParseSessionJSON(raw, "12345678", u.String())
	if err != nil {
		t.Fatalf("ParseSessionJSON: %v", err)
	}
	if info.Title != "Jornal Nacional" || info.Duration != 2940 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

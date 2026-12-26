package arte

import (
	"net/url"
	"testing"
)

func TestArteParsePlayerConfig(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.arte.tv/en/videos/104832-000-A/documentary/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL arte.tv/<lang>/videos/...")
	}
	raw := []byte(`{"data":{"id":"104832-000-A","attributes":{"metadata":{"title":"ARTE Doc","duration":{"seconds":3120}},"streams":[{"url":"https://arte.akamaized.net/master.m3u8","protocol":"HLS","mainQuality":{"code":"XQ","label":"1080p"}}]}}}`)
	info, err := ParsePlayerConfig(raw, "104832-000-A", u.String())
	if err != nil {
		t.Fatalf("ParsePlayerConfig: %v", err)
	}
	if info.Title != "ARTE Doc" || info.Duration != 3120 || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

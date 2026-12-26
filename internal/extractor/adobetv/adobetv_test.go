package adobetv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.tv.adobe.com/v/341234/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseBridgeJSON(t *testing.T) {
	sample := []byte(`{"title":"Photoshop Masking","description":"Tutorial","duration":360,"sources":[{"src":"https://cdn.tv.adobe.com/1080.mp4","height":1080,"label":"1080p"}]}`)
	info, err := ParseBridgeJSON(sample, "341234", "https://video.tv.adobe.com/v/341234/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Photoshop Masking" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

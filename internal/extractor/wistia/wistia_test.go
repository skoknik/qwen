package wistia

import (
	"net/url"
	"testing"
)

func TestWistiaParseMediaJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://fast.wistia.net/embed/iframe/abcde12345")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL wistia")
	}
	raw := []byte(`{"media":{"hashedId":"abcde12345","name":"Onboarding","duration":120,"assets":[{"type":"hd_mp4_video","slug":"hd","url":"https://embed.wistia.com/deliveries/v.bin","width":1920,"height":1080,"ext":"mp4","display_name":"1080p"}]}}`)
	info, err := ParseMediaJSON(raw, "abcde12345", u.String())
	if err != nil {
		t.Fatalf("ParseMediaJSON: %v", err)
	}
	if info.Title != "Onboarding" || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

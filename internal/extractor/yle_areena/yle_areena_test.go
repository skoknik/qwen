package yle_areena

import (
	"net/url"
	"testing"
)

func TestYleAreenaParsePreviewJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://areena.yle.fi/1-65432100")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL areena.yle.fi/1-65432100")
	}
	raw := []byte(`{"data":{"ongoing_ondemand":{"title":{"fin":"Yle Uutiset"},"duration_in_seconds":900,"media":{"manifest_url":"https://yle-vod.akamaized.net/1-65432100/master.m3u8","type":"video"}}}}`)
	info, err := ParsePreviewJSON(raw, "1-65432100", u.String())
	if err != nil {
		t.Fatalf("ParsePreviewJSON: %v", err)
	}
	if info.Title != "Yle Uutiset" || info.Duration != 900 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

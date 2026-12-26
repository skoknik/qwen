package nrk

import (
	"net/url"
	"testing"
)

func TestNRKParseManifest(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://tv.nrk.no/program/KMTE50001319")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL tv.nrk.no/program/KMTE50001319")
	}
	raw := []byte(`{"id":"KMTE50001319","preplay":{"titles":{"title":"Nordlys","subtitle":"Episode 1"},"description":"Arctic sky"},"playable":{"assets":[{"url":"https://nrk-od.akamaized.net/KMTE50001319/master.m3u8","format":"HLS"}]}}`)
	info, err := ParseManifest(raw, "KMTE50001319", u.String())
	if err != nil {
		t.Fatalf("ParseManifest: %v", err)
	}
	if info.Title != "Nordlys - Episode 1" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

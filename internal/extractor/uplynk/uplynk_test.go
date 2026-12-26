package uplynk

import (
	"net/url"
	"testing"
)

func TestUplynkAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://content.uplynk.com/0123456789abcdef0123456789abcdef.m3u8")
	if !e.Accept(u) {
		t.Fatal("expected Uplynk URL to be accepted")
	}
	raw := []byte(`{"asset":"0123456789abcdef0123456789abcdef","desc":"Uplynk Broadcast","duration":540,"owner":"VerizonMedia"}`)
	info, err := ParseAssetInfoJSON(raw, "0123456789abcdef0123456789abcdef", u.String())
	if err != nil {
		t.Fatalf("ParseAssetInfoJSON error: %v", err)
	}
	if info.Title != "Uplynk Broadcast" || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}

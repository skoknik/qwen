package ximalaya

import (
	"net/url"
	"testing"
)

func TestXimalayaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ximalaya.com/sound/512345678")
	if !e.Accept(u) {
		t.Fatal("expected Ximalaya URL to be accepted")
	}
	raw := []byte(`{"data":{"trackId":512345678,"trackName":"History Episode 1","albumName":"World History","duration":1420,"src":"https://aod.cos.tx.xmcdn.com/512345678.m4a"}}`)
	info, err := ParseAudioJSON(raw, "512345678", u.String())
	if err != nil {
		t.Fatalf("ParseAudioJSON error: %v", err)
	}
	if info.Title != "History Episode 1" || info.Formats[0].Ext != "m4a" {
		t.Fatalf("unexpected info: %+v", info)
	}
}

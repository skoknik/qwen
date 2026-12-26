package rtvslo

import (
	"net/url"
	"testing"
)

func TestRTVSloAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://365.rtvslo.si/arhiv/dnevnik/174999999")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для RTV Slovenija")
	}
	payload := []byte(`{"response":{"id":"174999999","title":"Dnevnik","duration":1920,"mediaFiles":[{"height":720,"streams":{"hlssec":"https://cdn.rtvslo.si/174999999.m3u8"}}]}}`)
	info, err := ParseRecordingJSON(payload, "174999999", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Dnevnik" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

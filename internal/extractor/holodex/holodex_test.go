package holodex

import (
	"net/url"
	"testing"
)

func TestHolodexAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://holodex.net/watch/dQw4w9WgXcQ")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Holodex")
	}
	payload := []byte(`{"id":"dQw4w9WgXcQ","title":"Karaoke Stream","duration":3600,"channel":{"name":"VTuber Ch."}}`)
	info, err := ParseVideoJSON(payload, "dQw4w9WgXcQ", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Karaoke Stream" || info.Uploader != "VTuber Ch." || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

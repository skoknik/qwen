package srmediathek

import (
	"net/url"
	"testing"
)

func TestSRMediathekAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.sr-mediathek.de/index.php?seite=7&id=135790")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"_title":"Aktueller Bericht","_description":"SR News","_duration":1800,"_previewImage":"https://www.sr-mediathek.de/i.jpg","_mediaArray":[{"_mediaStreamArray":[{"_stream":"https://cdn.sr.de/135790.mp4","_quality":3}]}]}`)
	info, err := ParseMediaJSON(raw, "135790", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Aktueller Bericht" || info.Duration != 1800 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

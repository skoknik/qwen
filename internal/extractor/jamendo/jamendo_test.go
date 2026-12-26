package jamendo

import (
	"net/url"
	"testing"
)

func TestJamendoParseTrackJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.jamendo.com/track/1987654/ambient-sky")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL jamendo.com/track/1987654/...")
	}
	raw := []byte(`[{"id":1987654,"name":"Ambient Sky","artistName":"CloudNine","albumName":"Horizon","duration":265,"stream":{"mp3":"https://mp3d.jamendo.com/download/track/1987654/mp32/","flac":"https://mp3d.jamendo.com/download/track/1987654/flac/"}}]`)
	info, err := ParseTrackJSON(raw, "1987654", u.String())
	if err != nil {
		t.Fatalf("ParseTrackJSON: %v", err)
	}
	if info.Title != "Ambient Sky" || info.Artist != "CloudNine" || len(info.Formats) != 2 || info.Formats[0].Ext != "flac" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

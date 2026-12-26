package amadeustv

import (
	"net/url"
	"testing"
)

func TestAmadeusTVAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.amadeus.tv/library/65f1a2b3c4d5e6f708192a3b")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"65f1a2b3c4d5e6f708192a3b","title":"Mozart Requiem","duration":3420,"thumbnail":"https://cdn.amadeus.tv/t.jpg","streamUrl":"https://cdn.amadeus.tv/requiem.m3u8"}`)
	info, err := ParseConcertJSON(raw, "65f1a2b3c4d5e6f708192a3b", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Mozart Requiem" || info.Duration != 3420 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

package err

import (
	"net/url"
	"testing"
)

func TestERRAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://jupiter.err.ee/1608912345/aktuaalne-kaamera")
	if !e.Accept(u) {
		t.Fatal("expected ERR jupiter URL to be accepted")
	}
	raw := []byte(`{"data":{"mainContent":{"id":1608912345,"heading":"Aktuaalne kaamera","lead":"Uudised","duration":1800,"medias":[{"src":{"hls":"https://vod.err.ee/1608912345/master.m3u8"},"subtitles":[{"srclang":"et","src":"https://vod.err.ee/1608912345/et.vtt"}]}]}}}`)
	info, parseErr := ParseContentJSON(raw, "1608912345", u.String())
	if parseErr != nil {
		t.Fatalf("ParseContentJSON error: %v", parseErr)
	}
	if info.Title != "Aktuaalne kaamera" || len(info.Formats) != 1 || len(info.Subtitles) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

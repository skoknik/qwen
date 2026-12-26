package skynewsarabia

import (
	"net/url"
	"testing"
)

func TestSkyNewsArabiaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.skynewsarabia.com/video/1723456-global-summit")
	if !e.Accept(u) {
		t.Fatal("expected Sky News Arabia URL to be accepted")
	}
	raw := []byte(`{"id":"1723456","headline":"Global Summit Coverage","duration":260,"mediaAsset":{"hlsUrl":"https://cdn.skynewsarabia.com/1723456/master.m3u8"}}`)
	info, err := ParseVideoJSON(raw, "1723456", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Global Summit Coverage" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

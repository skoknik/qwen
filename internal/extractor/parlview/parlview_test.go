package parlview

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://parlview.aph.gov.au/mediaPlayer.php?videoID=621094")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://parlview.aph.gov.au/browse.php")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Question Time","chamber":"House of Representatives","duration":3900,"hlsUrl":"https://cdn.aph.gov.au/621094.m3u8"}`
	info, err := ParseVideoJSON(raw, "621094", "https://parlview.aph.gov.au/mediaPlayer.php?videoID=621094")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "House of Representatives" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://parlview.aph.gov.au"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}

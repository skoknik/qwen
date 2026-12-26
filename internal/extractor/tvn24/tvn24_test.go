package tvn24

import (
	"net/url"
	"testing"
)

func TestTVN24AcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://tvn24.pl/polska/wiadomosci-z-kraju-7812345")
	if !e.Accept(u) {
		t.Fatal("expected TVN24 URL to be accepted")
	}
	raw := []byte(`{"id":"7812345","title":"Wiadomości TVN24","duration":312,"formats":{"hd":"https://cdn.tvn24.pl/7812345_hd.mp4","hls":"https://cdn.tvn24.pl/7812345.m3u8"}}`)
	info, err := ParseVideoJSON(raw, "7812345", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Wiadomości TVN24" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

package servus

import (
	"net/url"
	"testing"
)

func TestServusAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.servustv.com/aktuelles/v/aa-28abc123def/")
	if !e.Accept(u) {
		t.Fatal("expected servustv URL to be accepted")
	}
	raw := []byte(`{"title":"Bergwelten","duration":2800,"poster":"https://img.servustv.com/p.jpg","videoUrl":"https://dms.redbull.tv/v5/destination/stv/aa-28abc123def/playlist.m3u8"}`)
	info, err := ParsePlayerJSON(raw, "aa-28abc123def", u.String())
	if err != nil {
		t.Fatalf("ParsePlayerJSON error: %v", err)
	}
	if info.Title != "Bergwelten" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

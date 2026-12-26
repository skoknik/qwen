package sapo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://videos.sapo.pt/AbCdEfGhIjKlMnOpQrSt")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://videos.sapo.pt/destaques")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMetaJSON(t *testing.T) {
	raw := `{"title":"Lisboa Timelapse","author":"sapouser","duration":95,"mp4_hd":"https://rd3.videos.sapo.pt/AbCdEfGhIjKlMnOpQrSt/mov/1"}`
	info, err := ParseMetaJSON(raw, "AbCdEfGhIjKlMnOpQrSt", "https://videos.sapo.pt/AbCdEfGhIjKlMnOpQrSt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Lisboa Timelapse" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMetaJSON(`{}`, "x", "https://videos.sapo.pt"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}

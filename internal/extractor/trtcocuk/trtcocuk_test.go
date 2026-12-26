package trtcocuk

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.trtcocuk.net.tr/video/rafadan-tayfa-bolum-12")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.trtcocuk.net.tr/oyunlar")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"id":"tc12","title":"Rafadan Tayfa 12","duration":780,"hls":"https://cdn.trtcocuk.net.tr/tc12.m3u8"}`
	info, err := ParseVideoJSON(raw, "rafadan-tayfa-bolum-12", "https://www.trtcocuk.net.tr/video/rafadan-tayfa-bolum-12")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "tc12" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.trtcocuk.net.tr"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}

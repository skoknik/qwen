package novaplay

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://play.nova.bg/video/novinite-na-nova/781234")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://play.nova.bg/tv-programa")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Новините на NOVA","duration":2700,"hls":"https://cdn.nova.bg/781234.m3u8"}`
	info, err := ParseVideoJSON(raw, "781234", "https://play.nova.bg/video/novinite-na-nova/781234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Новините на NOVA" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://play.nova.bg"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}

package sztvhu

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.sztv.hu/hirek/varosi-hirado-20250312")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.sztv.hu/kapcsolat")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Városi Híradó","duration":910,"mp4":"https://cdn.sztv.hu/20250312.mp4"}`
	info, err := ParseVideoJSON(raw, "20250312", "https://www.sztv.hu/hirek/varosi-hirado-20250312")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Városi Híradó" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.sztv.hu"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}

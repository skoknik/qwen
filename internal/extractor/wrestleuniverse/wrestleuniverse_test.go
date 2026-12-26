package wrestleuniverse

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.wrestle-universe.com/en/videos/6x9AbCdEf123")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.wrestle-universe.com/en/schedule")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"displayName":"NOAH Korakuen Hall","duration":7200,"hlsUrl":"https://cdn.wrestle-universe.com/6x9AbCdEf123.m3u8"}`
	info, err := ParseVideoJSON(raw, "6x9AbCdEf123", "https://www.wrestle-universe.com/en/videos/6x9AbCdEf123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "NOAH Korakuen Hall" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.wrestle-universe.com"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}

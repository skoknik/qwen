package playtvak

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://tv.idnes.cz/domaci/reportaz.V260315_120000_idnestv_abc")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://tv.idnes.cz/porady")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Reportáž dne","length":312,"video":[{"file":"https://cdn.idnes.cz/v.m3u8","format":"apple"},{"file":"https://cdn.idnes.cz/v.mp4","format":"mp4"}]}`
	info, err := ParseVideoJSON(raw, "V260315_120000_idnestv_abc", "https://tv.idnes.cz/domaci/reportaz.V260315_120000_idnestv_abc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Reportáž dne" || len(info.Formats) != 2 || info.Duration != 312 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://tv.idnes.cz"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}

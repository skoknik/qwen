package nowcanal

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.nowcanal.pt/ultimas/detalhe/jornal-das-20-destaques")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.nowcanal.pt/programas")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"id":"now11","title":"Jornal das 20","duration":640,"hls":"https://cdn.nowcanal.pt/now11.m3u8"}`
	info, err := ParseVideoJSON(raw, "jornal-das-20-destaques", "https://www.nowcanal.pt/ultimas/detalhe/jornal-das-20-destaques")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "now11" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.nowcanal.pt"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}

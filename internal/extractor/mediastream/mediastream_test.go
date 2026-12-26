package mediastream

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://mdstrm.com/embed/6048f6e5c946e20829d21234")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://mdstrm.com/status")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMediaJSON(t *testing.T) {
	raw := `{"title":"LatAm Live","is_live":true,"hls_url":"https://mdstrm.com/live-stream-playlist/6048f6e5c946e20829d21234.m3u8"}`
	info, err := ParseMediaJSON(raw, "6048f6e5c946e20829d21234", "https://mdstrm.com/embed/6048f6e5c946e20829d21234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "LatAm Live" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMediaJSON(`{}`, "x", "https://mdstrm.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}

package matchitv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.matchi.tv/video/778899")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.matchi.tv/courts")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Padel Court 3","duration":3600,"hls_url":"https://cdn.matchi.tv/778899.m3u8"}`
	info, err := ParseVideoJSON(raw, "778899", "https://www.matchi.tv/video/778899")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Padel Court 3" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.matchi.tv"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}

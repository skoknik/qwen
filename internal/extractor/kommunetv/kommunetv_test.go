package kommunetv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://kommune-tv.no/archive/14829")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://kommune-tv.no/om")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Kommunestyremøte","municipality":"Trondheim","duration":7200,"hls":"https://stream.kommune-tv.no/14829.m3u8"}`
	info, err := ParseVideoJSON(raw, "14829", "https://kommune-tv.no/archive/14829")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "Trondheim" || len(info.Formats) != 1 || info.Duration != 7200 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://kommune-tv.no"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}

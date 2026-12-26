package netapp

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://tv.netapp.com/detail/videos/cloud/video/6312345678")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://tv.netapp.com/channels")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"ONTAP Deep Dive","duration":1850,"hls_url":"https://cdn.netapp.com/ontap.m3u8"}`
	info, err := ParseVideoJSON(raw, "6312345678", "https://tv.netapp.com/detail/videos/cloud/video/6312345678")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "ONTAP Deep Dive" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://tv.netapp.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}

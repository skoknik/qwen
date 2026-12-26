package cammodels

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.cammodels.com/cam/sample_room")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.cammodels.com/support")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseRoomJSON(t *testing.T) {
	raw := `{"displayName":"Sample Stream","status":"online","hlsUrl":"https://cdn.example.invalid/live/sample.m3u8"}`
	info, err := ParseRoomJSON(raw, "sample_room", "https://www.cammodels.com/cam/sample_room")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Stream" || !info.IsLive || info.AgeLimit != 18 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseRoomJSON(`{}`, "x", "https://www.cammodels.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}

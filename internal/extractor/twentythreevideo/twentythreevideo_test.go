package twentythreevideo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.twentythree.net/v.ihtml/player.html?photo_id=20448876")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://twentythree.com/pricing")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePhotoJSON(t *testing.T) {
	raw := `{"photo":{"title":"Webinar Recording","video_length":1500,"video_hd_download":"https://video.twentythree.net/hd.mp4"}}`
	info, err := ParsePhotoJSON(raw, "20448876", "https://video.twentythree.net/v.ihtml/player.html?photo_id=20448876")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Webinar Recording" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePhotoJSON(`{}`, "x", "https://twentythree.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}

package photobucket

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://media.photobucket.com/user/demo/media/clip01.mp4.html")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://photobucket.com/plans")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMediaJSON(t *testing.T) {
	raw := `{"title":"Holiday Clip","username":"demo","fullsizeUrl":"https://cdn.example.invalid/clip01.mp4","thumbUrl":"https://cdn.example.invalid/thumb.jpg"}`
	info, err := ParseMediaJSON(raw, "clip01", "https://media.photobucket.com/user/demo/media/clip01.mp4.html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Holiday Clip" || info.Uploader != "demo" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMediaJSON(`{}`, "x", "https://photobucket.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}

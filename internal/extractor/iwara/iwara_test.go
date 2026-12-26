package iwara

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.iwara.tv/video/ab12CD34ef56/sample-clip")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.iwara.tv/profile/demo")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"id":"ab12CD34ef56","title":"3D Animation Reel","body":"Demo render","duration":92.5,"user":{"name":"CreatorA"},"files":[{"name":"Source","src":{"view":"//cdn.example.invalid/source.mp4"}},{"name":"540","src":{"view":"//cdn.example.invalid/540.mp4"}}]}`
	info, err := ParseVideoJSON(raw, "ab12CD34ef56", "https://www.iwara.tv/video/ab12CD34ef56")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "3D Animation Reel" || info.Uploader != "CreatorA" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.iwara.tv"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}

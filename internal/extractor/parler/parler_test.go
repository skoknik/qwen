package parler

import (
	"net/url"
	"testing"
)

func TestParlerAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://parler.com/post/abc12345-6789")
	if !e.Accept(u) {
		t.Fatal("expected parler post URL to be accepted")
	}
	raw := []byte(`{"id":"abc12345-6789","body":"Short video","author":{"username":"user3","name":"User Three"},"video_url":"https://video.parler.com/clip.mp4"}`)
	info, err := ParsePostJSON(raw, "abc12345-6789", u.String())
	if err != nil {
		t.Fatalf("ParsePostJSON error: %v", err)
	}
	if info.Title != "Short video" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

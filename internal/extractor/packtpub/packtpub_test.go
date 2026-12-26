package packtpub

import (
	"net/url"
	"testing"
)

func TestPacktPubAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://subscription.packtpub.com/video/programming/9781800561234/101/1001/go-concurrency")
	if !e.Accept(u) {
		t.Fatal("expected PacktPub URL to be accepted")
	}
	raw := []byte(`{"data":{"id":"1001","title":"Go Concurrency","duration":420,"data":"https://cdn.packtpub.com/videos/1001.mp4"}}`)
	info, err := ParseLessonJSON(raw, "1001", u.String())
	if err != nil {
		t.Fatalf("ParseLessonJSON error: %v", err)
	}
	if info.Title != "Go Concurrency" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

package slideshare

import (
	"net/url"
	"testing"
)

func TestSlideShareAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.slideshare.net/techconf/go-concurrency-talk")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для SlideShare")
	}
	payload := []byte(`{"slideshow_id":"987654","title":"Go Concurrency Talk","author":"techconf","thumbnail":"https://ss.net/t.jpg","video_url":"https://cdn.slidesharecdn.com/987654.mp4"}`)
	info, err := ParseSlideShareJSON(payload, "987654", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Go Concurrency Talk" || info.Uploader != "techconf" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

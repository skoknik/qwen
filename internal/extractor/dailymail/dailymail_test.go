package dailymail

import (
	"net/url"
	"testing"
)

func TestDailyMailAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.dailymail.co.uk/video/news/video-3124567/Breaking-story.html")
	if !e.Accept(u) {
		t.Fatal("expected Daily Mail URL to be accepted")
	}
	raw := []byte(`{"title":"Breaking Story","duration":92,"renditions":[{"url":"https://videos.dailymail.co.uk/3124567.mp4","frameWidth":1280,"frameHeight":720,"encodingRate":2200000,"videoContainer":"MP4"}]}`)
	info, err := ParseSourcesJSON(raw, "3124567", u.String())
	if err != nil {
		t.Fatalf("ParseSourcesJSON error: %v", err)
	}
	if info.Title != "Breaking Story" || len(info.Formats) != 1 || info.Formats[0].Height != 720 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

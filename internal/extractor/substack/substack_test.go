package substack

import (
	"net/url"
	"testing"
)

func TestSubstackAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://newsletter.substack.com/p/weekly-tech-brief")
	if !e.Accept(u) {
		t.Fatal("expected substack post URL to be accepted")
	}
	raw := []byte(`{"pub":{"name":"Tech Brief"},"post":{"id":445566,"title":"Weekly Tech Brief","podcast_url":"https://substackcdn.com/audio/ep1.mp3","podcast_duration":1500,"videoUpload":{"mux_playback_id":"mux12345","duration":1500}}}`)
	info, err := ParsePreloadsJSON(raw, "weekly-tech-brief", u.String())
	if err != nil {
		t.Fatalf("ParsePreloadsJSON error: %v", err)
	}
	if info.Title != "Weekly Tech Brief" || info.Uploader != "Tech Brief" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

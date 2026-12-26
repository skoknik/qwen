package audioboom

import (
	"net/url"
	"testing"
)

func TestAudioBoomAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://audioboom.com/posts/8123456-podcast-episode")
	if !e.Accept(u) {
		t.Fatal("expected audioboom post URL to be accepted")
	}
	raw := []byte(`{"body":{"audio_clip":{"id":8123456,"title":"Podcast Episode","description":"Notes","duration":1845.5,"urls":{"high_mp3":"https://audioboom.com/posts/8123456.mp3","post_image":"https://images.audioboom.com/8123456.jpg"},"user":{"username":"HistoryPod"}}}}`)
	info, err := ParseClipJSON(raw, "8123456", u.String())
	if err != nil {
		t.Fatalf("ParseClipJSON error: %v", err)
	}
	if info.Title != "Podcast Episode" || info.Uploader != "HistoryPod" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

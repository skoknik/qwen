package simplecast

import (
	"net/url"
	"testing"
)

func TestSimplecastAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://player.simplecast.com/2b4f6e80-1234-4abc-9def-0123456789ab")
	if !e.Accept(u) {
		t.Fatal("expected simplecast UUID URL to be accepted")
	}
	raw := []byte(`{"id":"2b4f6e80-1234-4abc-9def-0123456789ab","title":"Distributed Systems 101","description":"Deep dive","duration":3120,"enclosure_url":"https://cdn.simplecast.com/audio/ep1.mp3","image_url":"https://cdn.simplecast.com/images/ep1.jpg","podcast":{"title":"Infra Weekly"}}`)
	info, err := ParseEpisodeJSON(raw, "2b4f6e80-1234-4abc-9def-0123456789ab", u.String())
	if err != nil {
		t.Fatalf("ParseEpisodeJSON error: %v", err)
	}
	if info.Title != "Distributed Systems 101" || info.Uploader != "Infra Weekly" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

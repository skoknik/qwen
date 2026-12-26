package buzzfeed

import (
	"net/url"
	"testing"
)

func TestBuzzFeedAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.buzzfeed.com/tasty/quick-pasta-recipe")
	if !e.Accept(u) {
		t.Fatal("expected BuzzFeed URL to be accepted")
	}
	raw := []byte(`{"id":"bf-88","title":"Quick Pasta Recipe","duration":65,"mp4_url":"https://vid.buzzfeed.com/bf-88.mp4"}`)
	info, err := ParseVideoJSON(raw, "bf-88", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Quick Pasta Recipe" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

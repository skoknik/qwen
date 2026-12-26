package minds

import (
	"net/url"
	"testing"
)

func TestMindsAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.minds.com/newsfeed/1500123456789")
	if !e.Accept(u) {
		t.Fatal("expected minds newsfeed URL to be accepted")
	}
	raw := []byte(`{"entity":{"guid":"1500123456789","title":"Open Discussion","ownerObj":{"username":"alice","name":"Alice"},"src":{"720":"https://cdn.minds.com/v/720.mp4"}}}`)
	info, err := ParseEntityJSON(raw, "1500123456789", u.String())
	if err != nil {
		t.Fatalf("ParseEntityJSON error: %v", err)
	}
	if info.Title != "Open Discussion" || info.Uploader != "Alice" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

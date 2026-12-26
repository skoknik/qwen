package hotnewhiphop

import (
	"net/url"
	"testing"
)

func TestHotNewHipHopAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.hotnewhiphop.com/789123-new-track-song")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для HotNewHipHop")
	}
	payload := []byte(`{"id":"789123","title":"City Lights","artist":"MC Flow","duration":214,"cover":"https://hnhh.com/c.jpg","mediaUrl":"https://cdn.hnhh.com/789123.mp3"}`)
	info, err := ParseTrackJSON(payload, "789123", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "City Lights" || info.Uploader != "MC Flow" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

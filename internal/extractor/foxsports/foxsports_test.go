package foxsports

import (
	"net/url"
	"testing"
)

func TestFoxSportsAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.foxsports.com/watch/fmc-123456")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для FOX Sports")
	}
	payload := []byte(`{"id":"fmc-123456","title":"NFL Highlights","duration":315,"imageUrl":"https://cdn.foxsports.com/i.jpg","playbackUrl":"https://cdn.foxsports.com/v/master.m3u8"}`)
	info, err := ParseVideoJSON(payload, "fmc-123456", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "NFL Highlights" || info.Duration != 315 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

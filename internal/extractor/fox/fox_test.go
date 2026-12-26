package fox

import (
	"net/url"
	"testing"
)

func TestFoxParseVODPlayer(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.fox.com/watch/1234567890abcdef/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL fox.com/watch/...")
	}
	raw := []byte(`{"id":"1234567890abcdef","name":"MasterChef","durationInSeconds":2600,"playURL":"https://cdn.fox.com/master.m3u8"}`)
	info, err := ParseVODPlayer(raw, "1234567890abcdef", u.String())
	if err != nil {
		t.Fatalf("ParseVODPlayer: %v", err)
	}
	if info.Title != "MasterChef" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}

package byutv

import (
	"net/url"
	"testing"
)

func TestBYUtvAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.byutv.org/player/6587b9a3-897c-42e6-a7c5-672a0f258a99/studio-c")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для BYUtv")
	}
	payload := []byte(`{
		"contentId":"6587b9a3-897c-42e6-a7c5-672a0f258a99",
		"title":"Studio C Episode 1",
		"description":"Sketch comedy",
		"length":"00:24:30",
		"imageThumbnail":"https://cdn.byutv.org/thumb.jpg",
		"hlsUrl":"https://cdn.byutv.org/master.m3u8",
		"captions":[{"language":"en","url":"https://cdn.byutv.org/en.vtt"}]
	}`)
	info, err := ParseContentJSON(payload, "fallback", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Duration != 1470 || len(info.Formats) != 1 || len(info.Subtitles) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

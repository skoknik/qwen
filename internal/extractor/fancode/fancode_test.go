package fancode

import (
	"net/url"
	"testing"
)

func TestFanCodeAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.fancode.com/video/cricket-highlights-98765")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для FanCode")
	}
	payload := []byte(`{"data":{"media":{"id":"98765","title":"Cricket Highlights","duration":640,"thumbnail":"https://fancode.com/t.jpg","streams":[{"id":"hls","url":"https://cdn.fancode.com/98765.m3u8","type":"hls"}]}}}`)
	info, err := ParseMediaJSON(payload, "98765", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Cricket Highlights" || info.Duration != 640 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

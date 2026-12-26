package digitalconcerthall

import (
	"net/url"
	"testing"
)

func TestDigitalConcertHallAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.digitalconcerthall.com/en/concert/53201")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Digital Concert Hall")
	}
	payload := []byte(`{"title":"Mahler Symphony No. 5","duration_total":4200,"channel":[{"stream":[{"url":"https://cdn.digitalconcerthall.com/53201.m3u8","format":"hls","bitrate":8000}]}]}`)
	info, err := ParseStreamsJSON(payload, "53201", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Mahler Symphony No. 5" || info.Duration != 4200 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

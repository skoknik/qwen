package formula1

import (
	"net/url"
	"testing"
)

func TestFormula1AcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.formula1.com/en/video/race-highlights-monaco-gp.1799999999.html")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Formula 1")
	}
	payload := []byte(`{"id":"1799999999","name":"Monaco GP Highlights","duration":482000,"poster":"https://media.formula1.com/p.jpg","sources":[{"src":"https://cdn.formula1.com/monaco.m3u8","type":"application/x-mpegURL"}]}`)
	info, err := ParsePlaybackJSON(payload, "1799999999", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Monaco GP Highlights" || info.Duration != 482 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

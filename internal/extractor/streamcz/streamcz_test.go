package streamcz

import (
	"net/url"
	"testing"
)

func TestStreamCZAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.stream.cz/kancelar-blanik/epizoda-101-64123456")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Stream.cz")
	}
	payload := []byte(`{"id":64123456,"name":"Epizoda 101","duration":510,"image":"https://stream.cz/i.jpg","video_qualities":[{"quality_label":"720p","formats":[{"source":"https://cdn.stream.cz/720.mp4","type":"video/mp4","quality":"720p"}]}]}`)
	info, err := ParseEpisodeJSON(payload, "64123456", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Epizoda 101" || info.Duration != 510 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

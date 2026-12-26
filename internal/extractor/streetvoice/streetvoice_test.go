package streetvoice

import (
	"net/url"
	"testing"
)

func TestStreetVoiceAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://streetvoice.com/indieband/songs/712345/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для StreetVoice")
	}
	payload := []byte(`{"id":712345,"name":"Taipei Night","length":238,"image":"https://sv.com/i.jpg","file":"https://cdn.streetvoice.com/712345.mp3","user":{"nickname":"IndieBand"}}`)
	info, err := ParseSongJSON(payload, "712345", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Taipei Night" || info.Uploader != "IndieBand" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

package whyp

import (
	"net/url"
	"testing"
)

func TestWhypAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://whyp.it/tracks/142857/ambient-pad")
	if !e.Accept(u) {
		t.Fatal("expected whyp track URL to be accepted")
	}
	raw := []byte(`{"track":{"id":142857,"title":"Ambient Pad","duration":184.5,"lossy_url":"https://cdn.whyp.it/142857.mp3","lossless_url":"https://cdn.whyp.it/142857.flac","user":{"username":"synthlab"}}}`)
	info, err := ParseTrackJSON(raw, "142857", u.String())
	if err != nil {
		t.Fatalf("ParseTrackJSON error: %v", err)
	}
	if info.Title != "Ambient Pad" || len(info.Formats) != 2 || info.Formats[1].Ext != "flac" {
		t.Fatalf("unexpected info: %+v", info)
	}
}

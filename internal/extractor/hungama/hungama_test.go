package hungama

import (
	"net/url"
	"testing"
)

func TestHungamaAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.hungama.com/song/bollywood-track/2931167")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"song_name":"Bollywood Track","singer_name":"Artist X","duration":240,"img_src":"https://images.hungama.com/t.jpg","file":"https://cdn.hungama.com/2931167.mp3","type":"audio"}`
	info, err := ParseMediaJSON(raw, "2931167", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Bollywood Track" || info.Uploader != "Artist X" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

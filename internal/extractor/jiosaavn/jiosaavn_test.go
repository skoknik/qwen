package jiosaavn

import (
	"net/url"
	"testing"
)

func TestJioSaavnAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.jiosaavn.com/song/kesariya/NQ08dT50fGc")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для JioSaavn")
	}
	payload := []byte(`{"songs":[{"id":"NQ08dT50fGc","song":"Kesariya","primary_artists":"Arijit Singh","duration":"268","image":"https://c.saavncdn.com/k.jpg","media_preview_url":"https://aac.saavncdn.com/k.mp4"}]}`)
	info, err := ParseSongJSON(payload, "NQ08dT50fGc", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Kesariya" || info.Duration != 268 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

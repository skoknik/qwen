package gronkh

import (
	"net/url"
	"testing"
)

func TestGronkhAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://gronkh.tv/streams/742")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Gronkh.tv")
	}
	payload := []byte(`{"episode":742,"title":"Freitagsstream #742","video_length":18400,"preview_url":"https://gronkh.tv/p.jpg","playlist_url":"https://cdn.gronkh.tv/742/master.m3u8"}`)
	info, err := ParseVideoInfoJSON(payload, "742", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Freitagsstream #742" || info.Duration != 18400 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

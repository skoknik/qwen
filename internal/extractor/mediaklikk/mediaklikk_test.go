package mediaklikk

import (
	"net/url"
	"testing"
)

func TestMediaKlikkAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://mediaklikk.hu/video/2024/05/01/hirado-19-30/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для MédiaKlikk")
	}
	payload := []byte(`{"title":"Híradó 19:30","duration":2100,"playlist":[{"file":"https://cdn.mediaklikk.hu/hirado.m3u8","type":"hls"}]}`)
	info, err := ParsePlayerJSON(payload, "hirado-19-30", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Híradó 19:30" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

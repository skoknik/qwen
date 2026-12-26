package radiojavan

import (
	"net/url"
	"testing"
)

func TestRadioJavanAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.radiojavan.com/videos/video/persian-melody")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Radio Javan")
	}
	payload := []byte(`{"id":"persian-melody","title":"Persian Melody","artist":"Navid","duration":248,"photo":"https://rj.com/p.jpg","link":"https://cdn.rj.com/melody.mp4"}`)
	info, err := ParseMediaJSON(payload, "persian-melody", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Persian Melody" || info.Uploader != "Navid" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

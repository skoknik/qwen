package zingmp3

import (
	"net/url"
	"testing"
)

func TestZingMP3AcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://zingmp3.vn/bai-hat/Lac-Troi-Son-Tung-M-TP/ZW78F9D0.html")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Zing MP3")
	}
	payload := []byte(`{"data":{"title":"Lạc Trôi","artistsNames":"Sơn Tùng M-TP","duration":233,"streaming":{"128":"https://cdn.zingmp3.vn/128.mp3","320":"https://cdn.zingmp3.vn/320.mp3"}}}`)
	info, err := ParseStreamingJSON(payload, "ZW78F9D0", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Lạc Trôi" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

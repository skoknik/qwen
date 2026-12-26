package piksel

import (
	"net/url"
	"testing"
)

func TestPikselAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://player.piksel.com/v/pk12345678")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Piksel")
	}
	payload := []byte(`{"response":{"WsProgramResponse":{"program":{"uuid":"pk12345678","title":"Broadcast Stream","duration":1250,"thumbnailUrl":"https://piksel.com/t.jpg","asset":{"m3u8AndroidURL":"https://cdn.piksel.com/pk12345678.m3u8"}}}}}`)
	info, err := ParseProgramJSON(payload, "pk12345678", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Broadcast Stream" || info.Duration != 1250 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

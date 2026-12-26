package shahid

import (
	"net/url"
	"testing"
)

func TestShahidAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://shahid.mbc.net/en/episodes/sample-show-episode-1-901234")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Shahid")
	}
	payload := []byte(`{"playout":{"url":"https://cdn.shahid.net/901234/master.m3u8","title":"Sample Show Ep 1","duration":2640}}`)
	info, err := ParsePlayoutJSON(payload, "901234", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Sample Show Ep 1" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

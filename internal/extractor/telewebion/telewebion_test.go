package telewebion

import (
	"net/url"
	"testing"
)

func TestTelewebionAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://telewebion.com/episode/0x1b2c3d4")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Telewebion")
	}
	payload := []byte(`{"data":{"id":"1b2c3d4","title":"News Hour","duration":1800,"picture_path":"https://cdn.telewebion.com/p.jpg","channel_title":"IRIB TV1","hls_url":"https://cdn.telewebion.com/1b2c3d4.m3u8"}}`)
	info, err := ParseEpisodeJSON(payload, "1b2c3d4", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "News Hour" || info.Duration != 1800 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

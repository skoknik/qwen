package subsplash

import (
	"net/url"
	"testing"
)

func TestSubsplashAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://subsplash.com/org/media/mi/+abc1234")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Subsplash")
	}
	payload := []byte(`{"id":"abc1234","title":"Weekly Talk","duration":2250,"thumbnail_url":"https://subsplash.com/t.jpg","hls_url":"https://cdn.subsplash.com/abc1234.m3u8"}`)
	info, err := ParseMediaItemJSON(payload, "abc1234", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Weekly Talk" || info.Duration != 2250 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

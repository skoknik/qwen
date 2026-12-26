package wimbledon

import (
	"net/url"
	"testing"
)

func TestWimbledonAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.wimbledon.com/en_GB/video/media/6350012345.html")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Wimbledon")
	}
	payload := []byte(`{"id":"6350012345","title":"Centre Court Match Point","duration":142,"hlsUrl":"https://cdn.wimbledon.com/mp.m3u8"}`)
	info, err := ParseMediaJSON(payload, "6350012345", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Centre Court Match Point" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

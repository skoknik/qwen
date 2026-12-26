package dfb

import (
	"net/url"
	"testing"
)

func TestDFBAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://tv.dfb.de/video/highlights-pokal/41234/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для DFB-TV")
	}
	payload := []byte(`<root><video><id>41234</id><title>DFB-Pokal Highlights</title><duration>320</duration><image>https://tv.dfb.de/i.jpg</image><url>https://cdn.dfb.de/41234.m3u8</url></video></root>`)
	info, err := ParseVideoXML(payload, "41234", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "DFB-Pokal Highlights" || info.Duration != 320 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
